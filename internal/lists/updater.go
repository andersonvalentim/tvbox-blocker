package lists

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"net/netip"
	"sync"
	"time"

	"github.com/andersonvalentim/tvbox-blocker/internal/config"
	"github.com/andersonvalentim/tvbox-blocker/internal/filter"
	"github.com/andersonvalentim/tvbox-blocker/internal/firewall"
	"github.com/andersonvalentim/tvbox-blocker/internal/store"
)

type Updater struct {
	Cfg      *config.Config
	Store    *store.Store
	Engine   *filter.Engine
	Firewall *firewall.Syncer
	Client   *http.Client

	// cache em memória do último download de feeds bem-sucedido. Permite
	// reconstruir o índice após uma edição de regra local sem ir à rede.
	mu          sync.Mutex
	feedDomains []string
	feedCIDRs   []netip.Prefix
}

type Result struct {
	Domains     int
	CIDRs       int
	SkippedHTML int
	Aborted     bool
	Reason      string
}

func (u *Updater) client() *http.Client {
	if u.Client != nil {
		return u.Client
	}
	return &http.Client{Timeout: 60 * time.Second}
}

// buildBase monta um índice a partir do que não depende de rede: regras
// customizadas do store, allowlist e arquivos locais.
func (u *Updater) buildBase() (*filter.DomainIndex, *filter.IPIndex, error) {
	domains := filter.NewDomainIndex()
	ips := filter.NewIPIndex()

	customDomains, err := u.Store.Domains()
	if err != nil {
		return nil, nil, err
	}
	customCIDRs, err := u.Store.CIDRs()
	if err != nil {
		return nil, nil, err
	}
	for _, d := range customDomains {
		if d.Kind == store.KindAllow {
			domains.AddAllow(d.Name)
		} else {
			domains.AddBlock(d.Name)
		}
	}
	for _, c := range customCIDRs {
		p, err := filter.ParsePrefix(c.CIDR)
		if err != nil {
			continue
		}
		if c.Kind == store.KindAllow {
			ips.AddAllow(p)
			continue
		}
		if filter.IsUnsafeBlockPrefix(p) {
			continue
		}
		ips.AddBlock(p)
	}

	if allow, err := LoadAllowFile(u.Cfg.DataDir); err == nil {
		for _, d := range allow {
			domains.AddAllow(d)
		}
	}
	if local, err := LoadLocalFiles(u.Cfg.DataDir); err == nil {
		for _, d := range local.Domains {
			domains.AddBlock(d)
		}
		for _, c := range local.CIDRs {
			if p, err := filter.ParsePrefix(c); err == nil && !filter.IsUnsafeBlockPrefix(p) {
				ips.AddBlock(p)
			}
		}
	}
	return domains, ips, nil
}

// applyCachedFeeds aplica as feeds já baixadas (cache em memória). Os prefixos
// já vêm mascarados e filtrados por IsUnsafeBlockPrefix.
func (u *Updater) applyCachedFeeds(domains *filter.DomainIndex, ips *filter.IPIndex) {
	u.mu.Lock()
	fd := u.feedDomains
	fc := u.feedCIDRs
	u.mu.Unlock()
	for _, d := range fd {
		domains.AddBlock(d)
	}
	for _, p := range fc {
		ips.AddBlock(p)
	}
}

func (u *Updater) swap(domains *filter.DomainIndex, ips *filter.IPIndex) {
	u.Engine.Swap(domains, ips)
	if u.Firewall != nil {
		if err := u.Firewall.ApplyIndex(ips); err != nil {
			log.Printf("nftables: %v", err)
		}
	}
}

// RebuildLocal reconstrói o índice sem tocar na rede: store + arquivos locais +
// feeds em cache. É o caminho das edições de regra pela UI — barato e sem o
// shrink-guard (que só faz sentido quando feeds são rebaixadas).
func (u *Updater) RebuildLocal() error {
	domains, ips, err := u.buildBase()
	if err != nil {
		return err
	}
	u.applyCachedFeeds(domains, ips)
	u.swap(domains, ips)
	return nil
}

// Reload faz a recarga completa: rebaixa todas as feeds habilitadas, aplica o
// shrink-guard e troca o índice. Usado no boot, no timer diário e em /api/reload.
func (u *Updater) Reload() (*Result, error) {
	domains, ips, err := u.buildBase()
	if err != nil {
		return nil, err
	}

	res := &Result{}
	feedDomains := make([]string, 0)
	feedCIDRs := make([]netip.Prefix, 0)

	for _, tracked := range u.feeds() {
		feed := tracked.feed
		if feed.URL == "" {
			continue
		}
		p, err := u.fetch(feed)
		if err != nil {
			log.Printf("feed %s: %v", feed.Name, err)
			if looksLikeHTMLErr(err) {
				res.SkippedHTML++
			}
			if tracked.id != 0 {
				_ = u.Store.MarkFeedSync(tracked.id, 0, err.Error())
			}
			continue
		}
		added := 0
		for _, d := range p.Domains {
			domains.AddBlock(d)
			feedDomains = append(feedDomains, d)
			added++
		}
		for _, c := range p.CIDRs {
			pref, err := filter.ParsePrefix(c)
			if err != nil || filter.IsUnsafeBlockPrefix(pref) {
				continue
			}
			ips.AddBlock(pref)
			feedCIDRs = append(feedCIDRs, pref)
			added++
		}
		if tracked.id != 0 {
			_ = u.Store.MarkFeedSync(tracked.id, added, "")
		}
	}

	total := domains.Len() + ips.Len()
	last, err := u.Store.LastFeedCount()
	if err != nil {
		return nil, err
	}
	if last > 0 {
		minKeep := last * u.Cfg.Lists.ShrinkGuardPct / 100
		if total < minKeep {
			res.Aborted = true
			res.Reason = fmt.Sprintf("shrink guard: new %d < %d%% of last %d", total, u.Cfg.Lists.ShrinkGuardPct, last)
			log.Print(res.Reason)
			return res, nil
		}
	}

	// Atualiza o cache de feeds só após passar pelo guard (não trocamos no abort).
	u.mu.Lock()
	u.feedDomains = feedDomains
	u.feedCIDRs = feedCIDRs
	u.mu.Unlock()

	u.swap(domains, ips)
	if err := u.Store.SetLastFeedCount(total); err != nil {
		return nil, err
	}
	res.Domains = domains.Len()
	res.CIDRs = ips.Len()
	return res, nil
}

type trackedFeed struct {
	id   int64
	feed config.Feed
}

func (u *Updater) feeds() []trackedFeed {
	if rows, err := u.Store.Feeds(); err == nil && len(rows) > 0 {
		out := make([]trackedFeed, 0, len(rows))
		for _, r := range rows {
			if !r.Enabled {
				continue
			}
			out = append(out, trackedFeed{id: r.ID, feed: config.Feed{Name: r.Name, URL: r.URL, Format: r.Format}})
		}
		return out
	}
	yaml := append([]config.Feed{}, u.Cfg.Lists.DomainFeeds...)
	yaml = append(yaml, u.Cfg.Lists.CIDRFeeds...)
	out := make([]trackedFeed, 0, len(yaml))
	for _, f := range yaml {
		out = append(out, trackedFeed{feed: f})
	}
	return out
}

func looksLikeHTMLErr(err error) bool {
	return err != nil && (fmt.Sprint(err) == "feed looks like HTML, refusing to parse")
}

func (u *Updater) fetch(feed config.Feed) (*Parsed, error) {
	req, err := http.NewRequest(http.MethodGet, feed.URL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "tvbox-blocker/1.0")
	resp, err := u.client().Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	body := io.LimitReader(resp.Body, 32<<20)
	format := feed.Format
	if format == "" {
		format = "hosts"
	}
	return Parse(body, format)
}

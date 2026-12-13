package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/andersonvalentim/tvbox-blocker/internal/api"
	"github.com/andersonvalentim/tvbox-blocker/internal/config"
	dnspkg "github.com/andersonvalentim/tvbox-blocker/internal/dns"
	"github.com/andersonvalentim/tvbox-blocker/internal/filter"
	"github.com/andersonvalentim/tvbox-blocker/internal/firewall"
	"github.com/andersonvalentim/tvbox-blocker/internal/lists"
	"github.com/andersonvalentim/tvbox-blocker/internal/store"
	"github.com/andersonvalentim/tvbox-blocker/web"
)

// version is set via -ldflags "-X main.version=..." pelo deploy/release.sh.
var version = "dev"

func main() {
	cfgPath := flag.String("config", "/etc/tvbox-blocker/config.yaml", "path to yaml config")
	showVersion := flag.Bool("version", false, "print version and exit")
	flag.Parse()

	if *showVersion {
		fmt.Println("tvbox-blocker", version)
		return
	}

	// Registrado antes da carga inicial: sem handler, um SIGHUP encerra o processo,
	// e o systemd trata essa saída como limpa (Restart=on-failure não religa).
	hup := make(chan os.Signal, 1)
	signal.Notify(hup, syscall.SIGHUP)

	cfg, err := config.Load(*cfgPath)
	if err != nil {
		log.Fatal(err)
	}
	if err := os.MkdirAll(cfg.DataDir, 0o755); err != nil {
		log.Fatal(err)
	}

	st, err := store.Open(cfg.DataDir)
	if err != nil {
		log.Fatal(err)
	}
	defer st.Close()
	if err := seedYAMLFeeds(st, cfg); err != nil {
		log.Fatal(err)
	}

	eng := filter.NewEngine(cfg.SinkMode)
	fw := firewall.New(cfg.Firewall.Enabled, cfg.Firewall.Table)
	upd := &lists.Updater{Cfg: cfg, Store: st, Engine: eng, Firewall: fw}
	if _, err := upd.Reload(); err != nil {
		log.Fatalf("initial list load: %v", err)
	}

	qlog := dnspkg.NewRingLog(cfg.Log.MaxEntries)
	dnsSrv := &dnspkg.Server{
		Listen:    cfg.Listen.DNS,
		Upstreams: cfg.Upstreams,
		Engine:    eng,
		Cache:     dnspkg.NewCache(cfg.Cache.MaxEntries, cfg.Cache.MinTTL.Duration(), cfg.Cache.MaxTTL.Duration()),
		Logger:    qlog,
		RecordAll: cfg.Log.Record == "all",
	}

	apiSrv := &api.Server{
		Cfg:     cfg,
		Engine:  eng,
		Store:   st,
		Updater: upd,
		Log:     qlog,
		Started: time.Now(),
		Web:     web.FS,
	}
	httpSrv := &http.Server{
		Addr:              cfg.Listen.API,
		Handler:           apiSrv.Handler(),
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		log.Printf("dns listening on %s", cfg.Listen.DNS)
		if err := dnsSrv.ListenAndServe(); err != nil {
			log.Fatalf("dns: %v", err)
		}
	}()
	go func() {
		log.Printf("api listening on %s", cfg.Listen.API)
		if err := httpSrv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("api: %v", err)
		}
	}()

	refresh := cfg.Lists.Refresh.Duration()
	if refresh <= 0 {
		refresh = 24 * time.Hour
	}
	ticker := time.NewTicker(refresh)
	defer ticker.Stop()
	go func() {
		for {
			reason := "scheduled"
			select {
			case <-ticker.C:
			case <-hup:
				reason = "sighup"
			}
			if _, err := upd.Reload(); err != nil {
				log.Printf("%s reload: %v", reason, err)
			}
		}
	}()

	sigc := make(chan os.Signal, 1)
	signal.Notify(sigc, syscall.SIGINT, syscall.SIGTERM)
	<-sigc

	shctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = httpSrv.Shutdown(shctx)
	_ = dnsSrv.Shutdown(shctx)
	log.Print("stopped")
}

func seedYAMLFeeds(st *store.Store, cfg *config.Config) error {
	var rows []store.FeedRow
	for _, f := range cfg.Lists.DomainFeeds {
		rows = append(rows, store.FeedRow{Name: f.Name, URL: f.URL, Format: f.Format, Category: "anúncios"})
	}
	for _, f := range cfg.Lists.CIDRFeeds {
		format := f.Format
		if format == "" {
			format = "cidr"
		}
		rows = append(rows, store.FeedRow{Name: f.Name, URL: f.URL, Format: format, Category: "malware"})
	}
	return st.SeedFeedsIfEmpty(rows)
}

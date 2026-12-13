package dns

import (
	"context"
	"fmt"
	"log"
	"net"
	"net/netip"
	"sort"
	"strings"
	"sync"
	"time"

	mdns "github.com/miekg/dns"

	"github.com/andersonvalentim/tvbox-blocker/internal/filter"
)

type QueryAction string

const (
	ActionBlockedDomain QueryAction = "blocked_domain"
	ActionBlockedIP     QueryAction = "blocked_ip"
	ActionForwarded     QueryAction = "forwarded"
	ActionCache         QueryAction = "cache"
)

type QueryEvent struct {
	ID     uint64      `json:"id"`
	Time   time.Time   `json:"ts"`
	Client string      `json:"client"`
	QName  string      `json:"qname"`
	QType  string      `json:"qtype"`
	Action QueryAction `json:"action"`
	Rcode  int         `json:"rcode"`
	Detail string      `json:"detail,omitempty"`
}

func (a QueryAction) Blocked() bool {
	return a == ActionBlockedDomain || a == ActionBlockedIP
}

type Logger interface {
	Record(QueryEvent)
}

type Server struct {
	Listen    string
	Upstreams []string
	Engine    *filter.Engine
	Cache     *Cache
	Logger    Logger
	Timeout   time.Duration
	RecordAll bool

	udp *mdns.Server
	tcp *mdns.Server
}

func (s *Server) ListenAndServe() error {
	if s.Timeout <= 0 {
		s.Timeout = 3 * time.Second
	}
	mux := mdns.NewServeMux()
	mux.HandleFunc(".", s.handle)

	s.udp = &mdns.Server{Addr: s.Listen, Net: "udp", Handler: mux}
	s.tcp = &mdns.Server{Addr: s.Listen, Net: "tcp", Handler: mux}

	errCh := make(chan error, 2)
	go func() { errCh <- s.udp.ListenAndServe() }()
	go func() { errCh <- s.tcp.ListenAndServe() }()
	return <-errCh
}

func (s *Server) Shutdown(ctx context.Context) error {
	var first error
	if s.udp != nil {
		if err := s.udp.ShutdownContext(ctx); err != nil && first == nil {
			first = err
		}
	}
	if s.tcp != nil {
		if err := s.tcp.ShutdownContext(ctx); err != nil && first == nil {
			first = err
		}
	}
	return first
}

func (s *Server) handle(w mdns.ResponseWriter, req *mdns.Msg) {
	if req == nil || len(req.Question) == 0 {
		return
	}
	s.Engine.Stats.Queries.Add(1)
	q := req.Question[0]
	qname := q.Name
	client := ""
	if addr := w.RemoteAddr(); addr != nil {
		host, _, _ := net.SplitHostPort(addr.String())
		client = host
	}

	if s.Engine.ShouldBlockName(qname) {
		s.Engine.Stats.BlockedDomain.Add(1)
		resp := s.sinkhole(req, q)
		_ = w.WriteMsg(resp)
		s.log(client, q, ActionBlockedDomain, resp.Rcode, "")
		return
	}

	if cached := s.Cache.Get(qname, q.Qtype); cached != nil {
		// As regras podem ter mudado depois que a resposta entrou no cache (um
		// CIDR ou o domínio de um CNAME): checa de novo antes de entregar. A
		// entrada fica no cache e volta a valer se a regra for removida.
		if s.writeIfResponseBlocked(w, req, q, client, cached) {
			return
		}
		cached.Id = req.Id
		s.Engine.Stats.CacheHits.Add(1)
		_ = w.WriteMsg(cached)
		s.log(client, q, ActionCache, cached.Rcode, "")
		return
	}

	upstream, err := s.forward(req)
	if err != nil {
		log.Printf("upstream: %v", err)
		resp := new(mdns.Msg)
		resp.SetRcode(req, mdns.RcodeServerFailure)
		_ = w.WriteMsg(resp)
		s.log(client, q, ActionForwarded, mdns.RcodeServerFailure, "")
		return
	}

	if s.writeIfResponseBlocked(w, req, q, client, upstream) {
		return
	}

	s.Engine.Stats.Forwarded.Add(1)
	s.Cache.Put(qname, q.Qtype, upstream)
	_ = w.WriteMsg(upstream)
	s.log(client, q, ActionForwarded, upstream.Rcode, "")
}

// writeIfResponseBlocked responde com o sinkhole quando a resposta (vinda do
// upstream ou do cache) cai numa regra de IP/CIDR ou num CNAME bloqueado.
func (s *Server) writeIfResponseBlocked(w mdns.ResponseWriter, req *mdns.Msg, q mdns.Question, client string, msg *mdns.Msg) bool {
	blocked, why, detail := s.responseBlocked(msg)
	if !blocked {
		return false
	}
	if why == ActionBlockedIP {
		s.Engine.Stats.BlockedIP.Add(1)
	} else {
		s.Engine.Stats.BlockedDomain.Add(1)
	}
	resp := s.sinkhole(req, q)
	_ = w.WriteMsg(resp)
	s.log(client, q, why, resp.Rcode, detail)
	return true
}

func (s *Server) responseBlocked(msg *mdns.Msg) (bool, QueryAction, string) {
	for _, rr := range msg.Answer {
		switch v := rr.(type) {
		case *mdns.CNAME:
			if s.Engine.ShouldBlockName(v.Target) {
				return true, ActionBlockedDomain, strings.TrimSuffix(v.Target, ".")
			}
		case *mdns.A:
			addr, ok := netip.AddrFromSlice(v.A)
			if ok && s.Engine.ShouldBlockIP(addr) {
				return true, ActionBlockedIP, addr.Unmap().String()
			}
		case *mdns.AAAA:
			addr, ok := netip.AddrFromSlice(v.AAAA)
			if ok && s.Engine.ShouldBlockIP(addr) {
				return true, ActionBlockedIP, addr.Unmap().String()
			}
		}
	}
	return false, "", ""
}

func (s *Server) sinkhole(req *mdns.Msg, q mdns.Question) *mdns.Msg {
	m := new(mdns.Msg)
	m.Authoritative = true
	m.RecursionAvailable = true
	if s.Engine.SinkMode() == filter.SinkZero && (q.Qtype == mdns.TypeA || q.Qtype == mdns.TypeAAAA) {
		m.SetReply(req)
		ttl := uint32(300)
		switch q.Qtype {
		case mdns.TypeA:
			m.Answer = []mdns.RR{&mdns.A{
				Hdr: mdns.RR_Header{Name: q.Name, Rrtype: mdns.TypeA, Class: mdns.ClassINET, Ttl: ttl},
				A:   net.IPv4zero,
			}}
		case mdns.TypeAAAA:
			m.Answer = []mdns.RR{&mdns.AAAA{
				Hdr:  mdns.RR_Header{Name: q.Name, Rrtype: mdns.TypeAAAA, Class: mdns.ClassINET, Ttl: ttl},
				AAAA: net.IPv6zero,
			}}
		}
		return m
	}
	m.SetRcode(req, mdns.RcodeNameError)
	return m
}

func (s *Server) forward(req *mdns.Msg) (*mdns.Msg, error) {
	client := &mdns.Client{Net: "udp", Timeout: s.Timeout}
	var last error
	for _, up := range s.Upstreams {
		resp, _, err := client.Exchange(req, up)
		if err != nil {
			last = err
			continue
		}
		if resp != nil && resp.Truncated {
			tcp := &mdns.Client{Net: "tcp", Timeout: s.Timeout}
			resp, _, err = tcp.Exchange(req, up)
			if err != nil {
				last = err
				continue
			}
		}
		return resp, nil
	}
	if last == nil {
		last = fmt.Errorf("no upstreams")
	}
	return nil, last
}

func (s *Server) log(client string, q mdns.Question, action QueryAction, rcode int, detail string) {
	if s.Logger == nil {
		return
	}
	if !s.RecordAll && !action.Blocked() {
		return
	}
	s.Logger.Record(QueryEvent{
		Time:   time.Now(),
		Client: client,
		QName:  strings.TrimSuffix(q.Name, "."),
		QType:  mdns.TypeToString[q.Qtype],
		Action: action,
		Rcode:  rcode,
		Detail: detail,
	})
}

// RingLog is an in-memory query log for the API.
type RingLog struct {
	mu   sync.Mutex
	cap  int
	buf  []QueryEvent
	next int
	full bool
	seq  uint64
	top  map[string]uint64
}

type TopRow struct {
	Name  string `json:"name"`
	Count uint64 `json:"count"`
}

func NewRingLog(n int) *RingLog {
	if n <= 0 {
		n = 1000
	}
	return &RingLog{cap: n, buf: make([]QueryEvent, n), top: make(map[string]uint64, 64)}
}

func (r *RingLog) Record(ev QueryEvent) {
	r.mu.Lock()
	r.seq++
	ev.ID = r.seq
	r.buf[r.next] = ev
	r.next = (r.next + 1) % r.cap
	if r.next == 0 {
		r.full = true
	}
	if ev.Action.Blocked() && ev.QName != "" {
		if len(r.top) < 256 || r.top[ev.QName] > 0 {
			r.top[ev.QName]++
		}
	}
	r.mu.Unlock()
}

func (r *RingLog) LastID() uint64 {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.seq
}

func (r *RingLog) snapshot(limit int) []QueryEvent {
	var n int
	if r.full {
		n = r.cap
	} else {
		n = r.next
	}
	if limit <= 0 || limit > n {
		limit = n
	}
	start := r.next - n
	if start < 0 {
		start += r.cap
	}
	all := make([]QueryEvent, 0, n)
	for i := 0; i < n; i++ {
		all = append(all, r.buf[(start+i)%r.cap])
	}
	return all[len(all)-limit:]
}

func (r *RingLog) Recent(limit int) []QueryEvent {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.snapshot(limit)
}

func (r *RingLog) After(id uint64, limit int, blockedOnly bool) []QueryEvent {
	r.mu.Lock()
	defer r.mu.Unlock()
	all := r.snapshot(r.cap)
	out := make([]QueryEvent, 0, 32)
	for _, ev := range all {
		if ev.ID <= id {
			continue
		}
		if blockedOnly && !ev.Action.Blocked() {
			continue
		}
		out = append(out, ev)
	}
	if limit > 0 && len(out) > limit {
		out = out[len(out)-limit:]
	}
	return out
}

func (r *RingLog) Top(n int) []TopRow {
	r.mu.Lock()
	defer r.mu.Unlock()
	rows := make([]TopRow, 0, len(r.top))
	for name, c := range r.top {
		rows = append(rows, TopRow{Name: name, Count: c})
	}
	sort.Slice(rows, func(i, j int) bool { return rows[i].Count > rows[j].Count })
	if n > 0 && len(rows) > n {
		rows = rows[:n]
	}
	return rows
}

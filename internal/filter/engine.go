package filter

import (
	"net/netip"
	"sync"
	"sync/atomic"
)

const (
	SinkNXDomain = "nxdomain"
	SinkZero     = "zero"
)

type Stats struct {
	Queries       atomic.Uint64
	BlockedDomain atomic.Uint64
	BlockedIP     atomic.Uint64
	Forwarded     atomic.Uint64
	CacheHits     atomic.Uint64
}

type Snapshot struct {
	Queries       uint64 `json:"queries"`
	BlockedDomain uint64 `json:"blocked_domain"`
	BlockedIP     uint64 `json:"blocked_ip"`
	Forwarded     uint64 `json:"forwarded"`
	CacheHits     uint64 `json:"cache_hits"`
	DomainRules   int    `json:"domain_rules"`
	IPRules       int    `json:"ip_rules"`
	AllowRules    int    `json:"allow_rules"`
}

type Engine struct {
	mu       sync.RWMutex
	domains  *DomainIndex
	ips      *IPIndex
	sinkMode string
	Stats    Stats
}

func NewEngine(sinkMode string) *Engine {
	if sinkMode != SinkZero {
		sinkMode = SinkNXDomain
	}
	return &Engine{
		domains:  NewDomainIndex(),
		ips:      NewIPIndex(),
		sinkMode: sinkMode,
	}
}

func (e *Engine) Swap(domains *DomainIndex, ips *IPIndex) {
	if domains == nil {
		domains = NewDomainIndex()
	}
	if ips == nil {
		ips = NewIPIndex()
	}
	e.mu.Lock()
	e.domains = domains
	e.ips = ips
	e.mu.Unlock()
}

func (e *Engine) SinkMode() string {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.sinkMode
}

func (e *Engine) SetSinkMode(mode string) {
	if mode != SinkZero {
		mode = SinkNXDomain
	}
	e.mu.Lock()
	e.sinkMode = mode
	e.mu.Unlock()
}

func (e *Engine) ShouldBlockName(name string) bool {
	e.mu.RLock()
	d := e.domains
	e.mu.RUnlock()
	return d.Blocked(name)
}

func (e *Engine) ShouldBlockIP(addr netip.Addr) bool {
	e.mu.RLock()
	idx := e.ips
	e.mu.RUnlock()
	return idx.Contains(addr)
}

func (e *Engine) Domains() *DomainIndex {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.domains
}

func (e *Engine) IPs() *IPIndex {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.ips
}

func (e *Engine) Snapshot() Snapshot {
	e.mu.RLock()
	d, ip := e.domains, e.ips
	e.mu.RUnlock()
	return Snapshot{
		Queries:       e.Stats.Queries.Load(),
		BlockedDomain: e.Stats.BlockedDomain.Load(),
		BlockedIP:     e.Stats.BlockedIP.Load(),
		Forwarded:     e.Stats.Forwarded.Load(),
		CacheHits:     e.Stats.CacheHits.Load(),
		DomainRules:   d.Len(),
		IPRules:       ip.Len(),
		AllowRules:    d.AllowLen(),
	}
}

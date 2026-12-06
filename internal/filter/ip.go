package filter

import (
	"net/netip"
	"sync"
)

// IPIndex holds CIDR block and allow prefixes. Allow wins.
type IPIndex struct {
	mu      sync.RWMutex
	blocked []netip.Prefix
	allowed []netip.Prefix
}

func NewIPIndex() *IPIndex {
	return &IPIndex{}
}

func (i *IPIndex) AddBlock(p netip.Prefix) {
	if !p.IsValid() {
		return
	}
	p = p.Masked()
	i.mu.Lock()
	i.blocked = append(i.blocked, p)
	i.mu.Unlock()
}

func (i *IPIndex) AddAllow(p netip.Prefix) {
	if !p.IsValid() {
		return
	}
	p = p.Masked()
	i.mu.Lock()
	i.allowed = append(i.allowed, p)
	i.mu.Unlock()
}

func (i *IPIndex) Len() int {
	i.mu.RLock()
	defer i.mu.RUnlock()
	return len(i.blocked)
}

func (i *IPIndex) Contains(addr netip.Addr) bool {
	if !addr.IsValid() {
		return false
	}
	addr = addr.Unmap()
	i.mu.RLock()
	defer i.mu.RUnlock()
	for _, p := range i.allowed {
		if p.Contains(addr) {
			return false
		}
	}
	for _, p := range i.blocked {
		if p.Contains(addr) {
			return true
		}
	}
	return false
}

func (i *IPIndex) BlockedPrefixes() []netip.Prefix {
	i.mu.RLock()
	defer i.mu.RUnlock()
	out := make([]netip.Prefix, len(i.blocked))
	copy(out, i.blocked)
	return out
}

func (i *IPIndex) AllowedPrefixes() []netip.Prefix {
	i.mu.RLock()
	defer i.mu.RUnlock()
	out := make([]netip.Prefix, len(i.allowed))
	copy(out, i.allowed)
	return out
}

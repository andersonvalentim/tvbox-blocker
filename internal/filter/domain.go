package filter

import (
	"strings"
	"sync"
)

// DomainIndex matches exact names and parent suffixes.
// Query ads.example.com hits block entries for ads.example.com and example.com.
type DomainIndex struct {
	mu      sync.RWMutex
	blocked map[string]struct{}
	allowed map[string]struct{}
}

func NewDomainIndex() *DomainIndex {
	return &DomainIndex{
		blocked: make(map[string]struct{}),
		allowed: make(map[string]struct{}),
	}
}

func NormalizeDomain(name string) string {
	name = strings.ToLower(strings.TrimSpace(name))
	if i := strings.Index(name, "://"); i >= 0 {
		name = name[i+3:]
	}
	if i := strings.IndexAny(name, "/:?#"); i >= 0 {
		name = name[:i]
	}
	return strings.Trim(name, ".")
}

func (d *DomainIndex) AddBlock(name string) {
	name = NormalizeDomain(name)
	if name == "" || !ValidDomain(name) {
		return
	}
	d.mu.Lock()
	d.blocked[name] = struct{}{}
	d.mu.Unlock()
}

func (d *DomainIndex) AddAllow(name string) {
	name = NormalizeDomain(name)
	if name == "" || !ValidDomain(name) {
		return
	}
	d.mu.Lock()
	d.allowed[name] = struct{}{}
	d.mu.Unlock()
}

func (d *DomainIndex) Len() int {
	d.mu.RLock()
	defer d.mu.RUnlock()
	return len(d.blocked)
}

func (d *DomainIndex) AllowLen() int {
	d.mu.RLock()
	defer d.mu.RUnlock()
	return len(d.allowed)
}

// Allowed reports whether name or a parent is on the allowlist.
func (d *DomainIndex) Allowed(name string) bool {
	name = NormalizeDomain(name)
	d.mu.RLock()
	defer d.mu.RUnlock()
	return walkSuffix(name, d.allowed)
}

// Blocked reports a suffix hit that is not allowlisted.
func (d *DomainIndex) Blocked(name string) bool {
	name = NormalizeDomain(name)
	d.mu.RLock()
	defer d.mu.RUnlock()
	if walkSuffix(name, d.allowed) {
		return false
	}
	return walkSuffix(name, d.blocked)
}

func walkSuffix(name string, set map[string]struct{}) bool {
	for name != "" {
		if _, ok := set[name]; ok {
			return true
		}
		dot := strings.IndexByte(name, '.')
		if dot < 0 {
			return false
		}
		name = name[dot+1:]
	}
	return false
}

func ValidDomain(name string) bool {
	if name == "" || strings.ContainsAny(name, " \t") {
		return false
	}
	if strings.HasPrefix(name, ".") || strings.HasSuffix(name, ".") {
		return false
	}
	switch name {
	case "localhost", "localhost.localdomain", "local", "broadcasthost",
		"ip6-localhost", "ip6-loopback", "ip6-localnet", "ip6-mcastprefix",
		"ip6-allnodes", "ip6-allrouters", "ip6-allhosts":
		return false
	}
	return strings.Contains(name, ".")
}

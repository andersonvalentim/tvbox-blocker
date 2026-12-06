package dns

import (
	"sync"
	"time"

	mdns "github.com/miekg/dns"
)

type cacheEntry struct {
	msg     *mdns.Msg
	expires time.Time
}

type Cache struct {
	mu     sync.Mutex
	items  map[string]cacheEntry
	max    int
	minTTL time.Duration
	maxTTL time.Duration
}

func NewCache(max int, minTTL, maxTTL time.Duration) *Cache {
	if max <= 0 {
		max = 8192
	}
	if minTTL <= 0 {
		minTTL = time.Minute
	}
	if maxTTL <= 0 {
		maxTTL = 6 * time.Hour
	}
	return &Cache{
		items:  make(map[string]cacheEntry, max),
		max:    max,
		minTTL: minTTL,
		maxTTL: maxTTL,
	}
}

func cacheKey(qname string, qtype uint16) string {
	return qname + "\x00" + mdns.TypeToString[qtype]
}

func (c *Cache) Get(qname string, qtype uint16) *mdns.Msg {
	key := cacheKey(qname, qtype)
	c.mu.Lock()
	defer c.mu.Unlock()
	ent, ok := c.items[key]
	if !ok {
		return nil
	}
	if time.Now().After(ent.expires) {
		delete(c.items, key)
		return nil
	}
	return ent.msg.Copy()
}

func (c *Cache) Put(qname string, qtype uint16, msg *mdns.Msg) {
	if msg == nil {
		return
	}
	ttl := c.clampTTL(msg)
	key := cacheKey(qname, qtype)
	c.mu.Lock()
	defer c.mu.Unlock()
	if len(c.items) >= c.max {
		c.items = make(map[string]cacheEntry, c.max)
	}
	c.items[key] = cacheEntry{
		msg:     msg.Copy(),
		expires: time.Now().Add(ttl),
	}
}

func (c *Cache) clampTTL(msg *mdns.Msg) time.Duration {
	var min uint32
	first := true
	for _, rr := range msg.Answer {
		t := rr.Header().Ttl
		if first || t < min {
			min = t
			first = false
		}
	}
	if first {
		return c.minTTL
	}
	d := time.Duration(min) * time.Second
	if d < c.minTTL {
		return c.minTTL
	}
	if d > c.maxTTL {
		return c.maxTTL
	}
	return d
}

func (c *Cache) Len() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return len(c.items)
}

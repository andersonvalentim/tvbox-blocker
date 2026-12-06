package filter

import (
	"net/netip"
	"testing"
)

func TestIPContainsAndAllow(t *testing.T) {
	idx := NewIPIndex()
	p, _ := ParsePrefix("203.0.113.0/24")
	idx.AddBlock(p)
	allow, _ := ParsePrefix("203.0.113.10/32")
	idx.AddAllow(allow)

	if !idx.Contains(netip.MustParseAddr("203.0.113.5")) {
		t.Fatal("cidr miss")
	}
	if idx.Contains(netip.MustParseAddr("203.0.113.10")) {
		t.Fatal("allow must win")
	}
	if idx.Contains(netip.MustParseAddr("198.51.100.1")) {
		t.Fatal("outside")
	}
}

func TestUnsafePrefix(t *testing.T) {
	cases := []string{"0.0.0.0/0", "10.0.0.0/8", "192.168.0.0/16", "127.0.0.1", "::/0", "fc00::/7"}
	for _, c := range cases {
		p, err := ParsePrefix(c)
		if err != nil {
			t.Fatalf("%s: %v", c, err)
		}
		if !IsUnsafeBlockPrefix(p) {
			t.Fatalf("%s should be unsafe", c)
		}
	}
	ok, _ := ParsePrefix("203.0.113.0/24")
	if IsUnsafeBlockPrefix(ok) {
		t.Fatal("TEST-NET-3 is a valid block target")
	}
}

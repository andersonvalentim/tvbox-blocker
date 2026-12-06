package lists

import (
	"strings"
	"testing"
)

func TestParseHosts(t *testing.T) {
	src := `
# comment
0.0.0.0 ads.example.com
127.0.0.1 tracker.test
localhost
0.0.0.0 localhost
||abp.example.com^
example.org
`
	p, err := Parse(strings.NewReader(src), "hosts")
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]bool{}
	for _, d := range p.Domains {
		got[d] = true
	}
	if !got["ads.example.com"] || !got["tracker.test"] || !got["example.org"] {
		t.Fatalf("missing domains: %v", p.Domains)
	}
	if got["localhost"] {
		t.Fatal("localhost leaked")
	}
}

func TestParseHTMLRejected(t *testing.T) {
	_, err := Parse(strings.NewReader("<!DOCTYPE html><html>"), "hosts")
	if err == nil {
		t.Fatal("expected html rejection")
	}
}

func TestParseCIDR(t *testing.T) {
	p, err := Parse(strings.NewReader("203.0.113.0/24\n2001:db8::/32\n"), "cidr")
	if err != nil {
		t.Fatal(err)
	}
	if len(p.CIDRs) != 2 {
		t.Fatalf("got %v", p.CIDRs)
	}
}

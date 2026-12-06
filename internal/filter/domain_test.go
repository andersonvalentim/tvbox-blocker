package filter

import "testing"

func TestDomainSuffixAndAllow(t *testing.T) {
	d := NewDomainIndex()
	d.AddBlock("ads.example.com")
	d.AddBlock("tracker.test")
	d.AddAllow("ok.ads.example.com")

	if !d.Blocked("ads.example.com") {
		t.Fatal("exact block")
	}
	if !d.Blocked("cdn.ads.example.com") {
		t.Fatal("suffix block")
	}
	if d.Blocked("example.com") {
		t.Fatal("parent should not inherit child block")
	}
	if d.Blocked("ok.ads.example.com") {
		t.Fatal("allowlist must win")
	}
	if d.Blocked("example.org") {
		t.Fatal("unrelated")
	}
	if d.Blocked("localhost") {
		t.Fatal("localhost is not a valid block target")
	}
}

func TestNormalizeDomain(t *testing.T) {
	got := NormalizeDomain("HTTPS://Ads.Example.COM./path")
	if got != "ads.example.com" {
		t.Fatalf("got %q", got)
	}
}

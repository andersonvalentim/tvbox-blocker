package firewall

import (
	"strings"
	"testing"

	"github.com/andersonvalentim/tvbox-blocker/internal/filter"
)

func TestRenderAtomicTable(t *testing.T) {
	idx := filter.NewIPIndex()
	p, _ := filter.ParsePrefix("203.0.113.8/32")
	idx.AddBlock(p)
	script := Render("tvboxblocker", idx)
	for _, want := range []string{
		"table inet tvboxblocker",
		"delete table inet tvboxblocker",
		"203.0.113.8",
		"hook output",
		"ip daddr @block4 drop",
	} {
		if !strings.Contains(script, want) {
			t.Fatalf("missing %q in\n%s", want, script)
		}
	}
	if strings.Contains(script, "flush ruleset") {
		t.Fatal("must not flush the whole ruleset")
	}
}

func TestDisabledSyncerNoop(t *testing.T) {
	s := New(false, "tvboxblocker")
	called := false
	s.ApplyFn = func(string) error { called = true; return nil }
	if err := s.ApplyIndex(filter.NewIPIndex()); err != nil {
		t.Fatal(err)
	}
	if called {
		t.Fatal("disabled syncer should not apply")
	}
}

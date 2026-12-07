package lists

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/andersonvalentim/tvbox-blocker/internal/config"
	"github.com/andersonvalentim/tvbox-blocker/internal/filter"
	"github.com/andersonvalentim/tvbox-blocker/internal/store"
)

func TestShrinkGuardAborts(t *testing.T) {
	dir := t.TempDir()
	st, err := store.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	if err := st.SetLastFeedCount(1000); err != nil {
		t.Fatal(err)
	}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("0.0.0.0 only.one.test\n"))
	}))
	t.Cleanup(srv.Close)

	cfg := config.Defaults()
	cfg.DataDir = dir
	cfg.Lists.ShrinkGuardPct = 50
	cfg.Lists.DomainFeeds = []config.Feed{{Name: "t", URL: srv.URL, Format: "hosts"}}
	eng := filter.NewEngine(filter.SinkNXDomain)
	u := &Updater{Cfg: cfg, Store: st, Engine: eng, Client: srv.Client()}
	res, err := u.Reload()
	if err != nil {
		t.Fatal(err)
	}
	if !res.Aborted {
		t.Fatalf("expected abort, got %+v", res)
	}
	if eng.ShouldBlockName("only.one.test") {
		t.Fatal("engine should keep previous (empty) index on abort")
	}
}

func TestReloadAppliesFeedsAndCustom(t *testing.T) {
	dir := t.TempDir()
	st, err := store.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	if err := st.UpsertDomain("keep.example.com", "allow"); err != nil {
		t.Fatal(err)
	}
	if err := st.UpsertDomain("manual.block.test", "block"); err != nil {
		t.Fatal(err)
	}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("0.0.0.0 ads.example.com\n0.0.0.0 keep.example.com\n"))
	}))
	t.Cleanup(srv.Close)

	cfg := config.Defaults()
	cfg.DataDir = dir
	cfg.Lists.DomainFeeds = []config.Feed{{Name: "t", URL: srv.URL, Format: "hosts"}}
	eng := filter.NewEngine(filter.SinkNXDomain)
	u := &Updater{Cfg: cfg, Store: st, Engine: eng, Client: srv.Client()}
	res, err := u.Reload()
	if err != nil {
		t.Fatal(err)
	}
	if res.Aborted {
		t.Fatal(res.Reason)
	}
	if !eng.ShouldBlockName("ads.example.com") {
		t.Fatal("feed not applied")
	}
	if eng.ShouldBlockName("keep.example.com") {
		t.Fatal("allow must win over feed")
	}
	if !eng.ShouldBlockName("manual.block.test") {
		t.Fatal("custom block missing")
	}
}

func TestReloadUsesSQLiteFeeds(t *testing.T) {
	dir := t.TempDir()
	st, err := store.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("0.0.0.0 sqlite.feed.test\n"))
	}))
	t.Cleanup(srv.Close)

	if _, err := st.InsertFeed("sql", srv.URL, "hosts", "malware"); err != nil {
		t.Fatal(err)
	}
	cfg := config.Defaults()
	cfg.DataDir = dir
	cfg.Lists.DomainFeeds = []config.Feed{{Name: "yaml-ignored", URL: "http://127.0.0.1:1/missing", Format: "hosts"}}
	eng := filter.NewEngine(filter.SinkNXDomain)
	u := &Updater{Cfg: cfg, Store: st, Engine: eng, Client: srv.Client()}
	res, err := u.Reload()
	if err != nil {
		t.Fatal(err)
	}
	if res.Aborted {
		t.Fatal(res.Reason)
	}
	if !eng.ShouldBlockName("sqlite.feed.test") {
		t.Fatal("sqlite feed not applied")
	}
}

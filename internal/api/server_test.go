package api

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/andersonvalentim/tvbox-blocker/internal/config"
	dnspkg "github.com/andersonvalentim/tvbox-blocker/internal/dns"
	"github.com/andersonvalentim/tvbox-blocker/internal/filter"
	"github.com/andersonvalentim/tvbox-blocker/internal/lists"
	"github.com/andersonvalentim/tvbox-blocker/internal/store"
	"github.com/andersonvalentim/tvbox-blocker/web"
)

func testServer(t *testing.T) (*httptest.Server, *filter.Engine, *dnspkg.RingLog, *store.Store) {
	t.Helper()
	dir := t.TempDir()
	st, err := store.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	cfg := config.Defaults()
	cfg.DataDir = dir
	cfg.Lists.DomainFeeds = nil
	eng := filter.NewEngine(filter.SinkNXDomain)
	upd := &lists.Updater{Cfg: cfg, Store: st, Engine: eng}
	if _, err := upd.Reload(); err != nil {
		t.Fatal(err)
	}
	qlog := dnspkg.NewRingLog(10)
	h := (&Server{
		Cfg:     cfg,
		Engine:  eng,
		Store:   st,
		Updater: upd,
		Log:     qlog,
		Started: time.Now(),
		Web:     web.FS,
	}).Handler()
	ts := httptest.NewServer(h)
	t.Cleanup(ts.Close)
	return ts, eng, qlog, st
}

func loggedClient(t *testing.T, ts *httptest.Server, user, pass string) *http.Client {
	t.Helper()
	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatal(err)
	}
	c := &http.Client{Jar: jar}
	resp, err := c.Post(ts.URL+"/api/login", "application/json", strings.NewReader(`{"username":"`+user+`","password":"`+pass+`"}`))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		body, _ := io.ReadAll(resp.Body)
		t.Fatalf("login %s: %s", resp.Status, body)
	}
	return c
}

func TestStatusAndCustomRule(t *testing.T) {
	ts, eng, qlog, _ := testServer(t)
	c := loggedClient(t, ts, "admin", "admin")

	resp, err := c.Get(ts.URL + "/api/status")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		t.Fatal(resp.Status)
	}

	resp, err = c.Post(ts.URL+"/api/lists/block", "application/json", strings.NewReader(`{"name":"ads.test"}`))
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != 200 {
		t.Fatalf("%s %s", resp.Status, body)
	}
	if !eng.ShouldBlockName("ads.test") {
		t.Fatal("rule not loaded")
	}

	resp, err = http.Get(ts.URL + "/")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	html, _ := io.ReadAll(resp.Body)
	if !strings.Contains(string(html), "Consultas bloqueadas") {
		t.Fatal("ui not served")
	}

	qlog.Record(dnspkg.QueryEvent{QName: "ads.test", Action: dnspkg.ActionBlockedDomain, Client: "127.0.0.1"})
	ov, err := c.Get(ts.URL + "/api/overview")
	if err != nil {
		t.Fatal(err)
	}
	defer ov.Body.Close()
	var overview map[string]any
	if err := json.NewDecoder(ov.Body).Decode(&overview); err != nil {
		t.Fatal(err)
	}
	blocked, ok := overview["blocked"].([]any)
	if !ok || len(blocked) == 0 {
		t.Fatalf("overview blocked: %#v", overview["blocked"])
	}

	resp, err = c.Get(ts.URL + "/api/lists")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		t.Fatal(resp.Status)
	}
}

func TestAPIRequiresLogin(t *testing.T) {
	ts, _, _, _ := testServer(t)
	resp, err := http.Get(ts.URL + "/api/status")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("got %s", resp.Status)
	}
}

func TestLoginRejectsBadPassword(t *testing.T) {
	ts, _, _, _ := testServer(t)
	resp, err := http.Post(ts.URL+"/api/login", "application/json", strings.NewReader(`{"username":"admin","password":"nope"}`))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("got %s", resp.Status)
	}
}

func TestPasswordChange(t *testing.T) {
	ts, _, _, _ := testServer(t)
	c := loggedClient(t, ts, "admin", "admin")
	resp, err := c.Post(ts.URL+"/api/password", "application/json", strings.NewReader(`{"current":"admin","next":"caixa"}`))
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != 200 {
		t.Fatalf("%s %s", resp.Status, body)
	}
	loggedClient(t, ts, "admin", "caixa")
}

func TestFeedsCRUDAndReload(t *testing.T) {
	ts, eng, _, _ := testServer(t)
	c := loggedClient(t, ts, "admin", "admin")

	feedSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("0.0.0.0 ads.from.feed.test\n"))
	}))
	t.Cleanup(feedSrv.Close)

	body := `{"name":"lab","url":"` + feedSrv.URL + `","format":"hosts","category":"malware"}`
	resp, err := c.Post(ts.URL+"/api/feeds", "application/json", strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != 200 {
		t.Fatalf("%s %s", resp.Status, raw)
	}

	resp, err = c.Get(ts.URL + "/api/feeds")
	if err != nil {
		t.Fatal(err)
	}
	var list map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&list); err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	feeds, _ := list["feeds"].([]any)
	if len(feeds) != 1 {
		t.Fatalf("feeds: %#v", list["feeds"])
	}

	resp, err = c.Post(ts.URL+"/api/reload", "application/json", strings.NewReader("{}"))
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if !eng.ShouldBlockName("ads.from.feed.test") {
		t.Fatal("sqlite feed not applied")
	}

	id := int64(1)
	if m, ok := feeds[0].(map[string]any); ok {
		id = int64(m["id"].(float64))
	}
	del, err := http.NewRequest(http.MethodDelete, ts.URL+"/api/feeds?id="+strconv.FormatInt(id, 10), nil)
	if err != nil {
		t.Fatal(err)
	}
	resp, err = c.Do(del)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != 200 {
		t.Fatal(resp.Status)
	}
}

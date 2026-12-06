package config

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestLoadAndValidate(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "c.yaml")
	src := `
listen:
  dns: "127.0.0.1:53553"
  api: "127.0.0.1:8080"
upstreams:
  - "1.1.1.1"
sink_mode: nxdomain
data_dir: /tmp/x
lists:
  refresh: 12h
cache:
  min_ttl: 30s
  max_ttl: 2h
`
	if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Upstreams[0] != "1.1.1.1:53" {
		t.Fatalf("upstream port: %v", cfg.Upstreams)
	}
	if cfg.Lists.Refresh.Duration() != 12*time.Hour {
		t.Fatalf("refresh: %v", cfg.Lists.Refresh.Duration())
	}
}

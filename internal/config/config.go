package config

import (
	"fmt"
	"os"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Listen    Listen    `yaml:"listen"`
	Upstreams []string  `yaml:"upstreams"`
	SinkMode  string    `yaml:"sink_mode"`
	DataDir   string    `yaml:"data_dir"`
	Lists     Lists     `yaml:"lists"`
	Firewall  Firewall  `yaml:"firewall"`
	Cache     Cache     `yaml:"cache"`
	Log       Log       `yaml:"log"`
}

type Listen struct {
	DNS string `yaml:"dns" json:"dns"`
	API string `yaml:"api" json:"api"`
}

type Duration time.Duration

func (d Duration) Duration() time.Duration { return time.Duration(d) }

func (d *Duration) UnmarshalYAML(value *yaml.Node) error {
	var s string
	if err := value.Decode(&s); err == nil && s != "" {
		parsed, err := time.ParseDuration(s)
		if err != nil {
			return err
		}
		*d = Duration(parsed)
		return nil
	}
	var n int64
	if err := value.Decode(&n); err != nil {
		return err
	}
	*d = Duration(n)
	return nil
}

type Lists struct {
	DomainFeeds    []Feed   `yaml:"domain_feeds"`
	CIDRFeeds      []Feed   `yaml:"cidr_feeds"`
	ShrinkGuardPct int      `yaml:"shrink_guard_pct"`
	Refresh        Duration `yaml:"refresh"`
}

type Feed struct {
	Name   string `yaml:"name"`
	URL    string `yaml:"url"`
	Format string `yaml:"format"` // hosts | domains | cidr
}

type Firewall struct {
	Enabled bool   `yaml:"enabled"`
	Table   string `yaml:"table"`
}

type Cache struct {
	MaxEntries int      `yaml:"max_entries"`
	MinTTL     Duration `yaml:"min_ttl"`
	MaxTTL     Duration `yaml:"max_ttl"`
}

type Log struct {
	MaxEntries int    `yaml:"max_entries"`
	Record     string `yaml:"record"` // blocked | all
}

func Load(path string) (*Config, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read config: %w", err)
	}
	cfg := Defaults()
	if err := yaml.Unmarshal(raw, cfg); err != nil {
		return nil, fmt.Errorf("parse config: %w", err)
	}
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	return cfg, nil
}

func Defaults() *Config {
	return &Config{
		Listen: Listen{
			DNS: "0.0.0.0:53",
			API: "0.0.0.0:8080",
		},
		Upstreams: []string{"1.1.1.1:53", "9.9.9.9:53"},
		SinkMode:  "nxdomain",
		DataDir:   "/var/lib/tvbox-blocker",
		Lists: Lists{
			ShrinkGuardPct: 50,
			Refresh:        Duration(24 * time.Hour),
		},
		Firewall: Firewall{
			Enabled: false,
			Table:   "tvboxblocker",
		},
		Cache: Cache{
			MaxEntries: 8192,
			MinTTL:     Duration(time.Minute),
			MaxTTL:     Duration(6 * time.Hour),
		},
		Log: Log{MaxEntries: 1000, Record: "blocked"},
	}
}

func (c *Config) Validate() error {
	if c.Listen.DNS == "" {
		return fmt.Errorf("listen.dns is required")
	}
	if c.Listen.API == "" {
		return fmt.Errorf("listen.api is required")
	}
	if len(c.Upstreams) == 0 {
		return fmt.Errorf("at least one upstream is required")
	}
	for i, u := range c.Upstreams {
		if !strings.Contains(u, ":") {
			c.Upstreams[i] = u + ":53"
		}
	}
	switch c.SinkMode {
	case "nxdomain", "zero":
	default:
		return fmt.Errorf("sink_mode must be nxdomain or zero")
	}
	if c.Lists.ShrinkGuardPct <= 0 || c.Lists.ShrinkGuardPct > 100 {
		c.Lists.ShrinkGuardPct = 50
	}
	if c.Firewall.Table == "" {
		c.Firewall.Table = "tvboxblocker"
	}
	if c.Cache.MaxEntries <= 0 {
		c.Cache.MaxEntries = 8192
	}
	if c.Log.MaxEntries <= 0 {
		c.Log.MaxEntries = 1000
	}
	switch c.Log.Record {
	case "blocked", "all":
	default:
		c.Log.Record = "blocked"
	}
	if c.DataDir == "" {
		c.DataDir = "/var/lib/tvbox-blocker"
	}
	return nil
}

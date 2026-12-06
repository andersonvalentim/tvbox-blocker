package store

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"time"

	_ "modernc.org/sqlite"
)

type Kind string

const (
	KindAllow Kind = "allow"
	KindBlock Kind = "block"
)

type DomainRow struct {
	Name      string `json:"name"`
	Kind      Kind   `json:"kind"`
	CreatedAt int64  `json:"created_at"`
}

type CIDRRow struct {
	CIDR      string `json:"cidr"`
	Kind      Kind   `json:"kind"`
	CreatedAt int64  `json:"created_at"`
}

type Store struct {
	db *sql.DB
}

func Open(dataDir string) (*Store, error) {
	if err := os.MkdirAll(dataDir, 0o755); err != nil {
		return nil, err
	}
	path := filepath.Join(dataDir, "tvbox-blocker.db")
	db, err := sql.Open("sqlite", path+"?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)")
	if err != nil {
		return nil, err
	}
	s := &Store{db: db}
	if err := s.migrate(); err != nil {
		_ = db.Close()
		return nil, err
	}
	if err := s.EnsureAdmin(); err != nil {
		_ = db.Close()
		return nil, err
	}
	return s, nil
}

func (s *Store) Close() error {
	return s.db.Close()
}

func (s *Store) migrate() error {
	_, err := s.db.Exec(`
CREATE TABLE IF NOT EXISTS custom_domains (
  name TEXT PRIMARY KEY,
  kind TEXT NOT NULL,
  created_at INTEGER NOT NULL
);
CREATE TABLE IF NOT EXISTS custom_cidrs (
  cidr TEXT PRIMARY KEY,
  kind TEXT NOT NULL,
  created_at INTEGER NOT NULL
);
CREATE TABLE IF NOT EXISTS meta (
  key TEXT PRIMARY KEY,
  value TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS users (
  username TEXT PRIMARY KEY,
  password_hash TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS sessions (
  token TEXT PRIMARY KEY,
  username TEXT NOT NULL,
  expires_at INTEGER NOT NULL
);
CREATE TABLE IF NOT EXISTS feeds (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  name TEXT NOT NULL,
  url TEXT NOT NULL UNIQUE,
  format TEXT NOT NULL,
  category TEXT NOT NULL,
  enabled INTEGER NOT NULL DEFAULT 1,
  last_count INTEGER NOT NULL DEFAULT 0,
  last_error TEXT NOT NULL DEFAULT '',
  last_sync INTEGER NOT NULL DEFAULT 0,
  created_at INTEGER NOT NULL
);
`)
	return err
}

func (s *Store) UpsertDomain(name, kind string) error {
	_, err := s.db.Exec(
		`INSERT INTO custom_domains(name, kind, created_at) VALUES(?,?,?)
		 ON CONFLICT(name) DO UPDATE SET kind=excluded.kind`,
		name, kind, time.Now().Unix(),
	)
	return err
}

func (s *Store) DeleteDomain(name string) error {
	_, err := s.db.Exec(`DELETE FROM custom_domains WHERE name=?`, name)
	return err
}

func (s *Store) UpsertCIDR(cidr, kind string) error {
	_, err := s.db.Exec(
		`INSERT INTO custom_cidrs(cidr, kind, created_at) VALUES(?,?,?)
		 ON CONFLICT(cidr) DO UPDATE SET kind=excluded.kind`,
		cidr, kind, time.Now().Unix(),
	)
	return err
}

func (s *Store) DeleteCIDR(cidr string) error {
	_, err := s.db.Exec(`DELETE FROM custom_cidrs WHERE cidr=?`, cidr)
	return err
}

func (s *Store) Domains() ([]DomainRow, error) {
	rows, err := s.db.Query(`SELECT name, kind, created_at FROM custom_domains ORDER BY name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []DomainRow
	for rows.Next() {
		var r DomainRow
		if err := rows.Scan(&r.Name, &r.Kind, &r.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func (s *Store) CIDRs() ([]CIDRRow, error) {
	rows, err := s.db.Query(`SELECT cidr, kind, created_at FROM custom_cidrs ORDER BY cidr`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []CIDRRow
	for rows.Next() {
		var r CIDRRow
		if err := rows.Scan(&r.CIDR, &r.Kind, &r.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func (s *Store) LastFeedCount() (int, error) {
	var v string
	err := s.db.QueryRow(`SELECT value FROM meta WHERE key='last_feed_count'`).Scan(&v)
	if err == sql.ErrNoRows {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	var n int
	_, err = fmt.Sscanf(v, "%d", &n)
	return n, err
}

func (s *Store) SetLastFeedCount(n int) error {
	_, err := s.db.Exec(
		`INSERT INTO meta(key, value) VALUES('last_feed_count', ?)
		 ON CONFLICT(key) DO UPDATE SET value=excluded.value`,
		fmt.Sprintf("%d", n),
	)
	return err
}

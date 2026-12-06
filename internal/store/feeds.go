package store

import (
	"fmt"
	"net/url"
	"strings"
	"time"
)

type FeedRow struct {
	ID        int64  `json:"id"`
	Name      string `json:"name"`
	URL       string `json:"url"`
	Format    string `json:"format"`
	Category  string `json:"category"`
	Enabled   bool   `json:"enabled"`
	LastCount int    `json:"last_count"`
	LastError string `json:"last_error"`
	LastSync  int64  `json:"last_sync"`
	CreatedAt int64  `json:"created_at"`
}

func (s *Store) Feeds() ([]FeedRow, error) {
	rows, err := s.db.Query(`SELECT id, name, url, format, category, enabled, last_count, last_error, last_sync, created_at FROM feeds ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []FeedRow
	for rows.Next() {
		var r FeedRow
		var en int
		if err := rows.Scan(&r.ID, &r.Name, &r.URL, &r.Format, &r.Category, &en, &r.LastCount, &r.LastError, &r.LastSync, &r.CreatedAt); err != nil {
			return nil, err
		}
		r.Enabled = en != 0
		out = append(out, r)
	}
	if out == nil {
		out = []FeedRow{}
	}
	return out, rows.Err()
}

func (s *Store) EnabledFeeds() ([]FeedRow, error) {
	all, err := s.Feeds()
	if err != nil {
		return nil, err
	}
	out := make([]FeedRow, 0, len(all))
	for _, f := range all {
		if f.Enabled {
			out = append(out, f)
		}
	}
	return out, nil
}

func (s *Store) InsertFeed(name, rawURL, format, category string) (int64, error) {
	name = strings.TrimSpace(name)
	rawURL = strings.TrimSpace(rawURL)
	if name == "" || rawURL == "" {
		return 0, fmt.Errorf("nome e URL são obrigatórios")
	}
	u, err := url.Parse(rawURL)
	if err != nil || u.Scheme == "" || u.Host == "" {
		return 0, fmt.Errorf("URL inválida")
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return 0, fmt.Errorf("URL precisa ser http ou https")
	}
	format = normalizeFormat(format)
	category = normalizeCategory(category)
	res, err := s.db.Exec(
		`INSERT INTO feeds(name, url, format, category, enabled, last_count, last_error, last_sync, created_at)
		 VALUES(?,?,?,?,1,0,'',0,?)`,
		name, rawURL, format, category, time.Now().Unix(),
	)
	if err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "unique") {
			return 0, fmt.Errorf("já existe um feed com esta URL")
		}
		return 0, err
	}
	return res.LastInsertId()
}

func (s *Store) DeleteFeed(id int64) error {
	_, err := s.db.Exec(`DELETE FROM feeds WHERE id=?`, id)
	return err
}

func (s *Store) SetFeedEnabled(id int64, enabled bool) error {
	v := 0
	if enabled {
		v = 1
	}
	_, err := s.db.Exec(`UPDATE feeds SET enabled=? WHERE id=?`, v, id)
	return err
}

func (s *Store) MarkFeedSync(id int64, count int, ferr string) error {
	_, err := s.db.Exec(
		`UPDATE feeds SET last_count=?, last_error=?, last_sync=? WHERE id=?`,
		count, ferr, time.Now().Unix(), id,
	)
	return err
}

func (s *Store) SeedFeedsIfEmpty(feeds []FeedRow) error {
	var n int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM feeds`).Scan(&n); err != nil {
		return err
	}
	if n > 0 {
		return nil
	}
	for _, f := range feeds {
		if f.URL == "" {
			continue
		}
		if _, err := s.InsertFeed(f.Name, f.URL, f.Format, f.Category); err != nil {
			return err
		}
	}
	return nil
}

func normalizeFormat(f string) string {
	switch strings.ToLower(strings.TrimSpace(f)) {
	case "domains", "cidr":
		return strings.ToLower(f)
	default:
		return "hosts"
	}
}

func normalizeCategory(c string) string {
	switch strings.ToLower(strings.TrimSpace(c)) {
	case "malware", "phishing":
		return strings.ToLower(c)
	default:
		return "anúncios"
	}
}

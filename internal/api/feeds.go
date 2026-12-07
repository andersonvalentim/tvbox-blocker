package api

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/andersonvalentim/tvbox-blocker/internal/store"
)

type feedBody struct {
	Name     string `json:"name"`
	URL      string `json:"url"`
	Format   string `json:"format"`
	Category string `json:"category"`
	Enabled  *bool  `json:"enabled,omitempty"`
}

func guessFormat(rawURL, format string) string {
	if format != "" {
		return format
	}
	u := strings.ToLower(rawURL)
	if strings.Contains(u, "cidr") || strings.Contains(u, "ipset") {
		return "cidr"
	}
	return "hosts"
}

func (s *Server) feeds(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		rows, err := s.Store.Feeds()
		if err != nil {
			httpError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"feeds": rows})
	case http.MethodPost:
		var body feedBody
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "json inválido"})
			return
		}
		id, err := s.Store.InsertFeed(body.Name, body.URL, guessFormat(body.URL, body.Format), body.Category)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "id": id})
	case http.MethodDelete:
		id, err := strconv.ParseInt(r.URL.Query().Get("id"), 10, 64)
		if err != nil || id <= 0 {
			writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "id inválido"})
			return
		}
		if err := s.Store.DeleteFeed(id); err != nil {
			httpError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": true})
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (s *Server) feedEnable(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var body struct {
		ID      int64 `json:"id"`
		Enabled bool  `json:"enabled"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.ID <= 0 {
		writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "id inválido"})
		return
	}
	if err := s.Store.SetFeedEnabled(body.ID, body.Enabled); err != nil {
		httpError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func feedCount(st *store.Store) int {
	rows, err := st.Feeds()
	if err != nil {
		return 0
	}
	n := 0
	for _, f := range rows {
		if f.Enabled {
			n++
		}
	}
	return n
}

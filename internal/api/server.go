package api

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/andersonvalentim/tvbox-blocker/internal/config"
	dnspkg "github.com/andersonvalentim/tvbox-blocker/internal/dns"
	"github.com/andersonvalentim/tvbox-blocker/internal/filter"
	"github.com/andersonvalentim/tvbox-blocker/internal/lists"
	"github.com/andersonvalentim/tvbox-blocker/internal/store"
)

type Server struct {
	Cfg     *config.Config
	Engine  *filter.Engine
	Store   *store.Store
	Updater *lists.Updater
	Log     *dnspkg.RingLog
	Started time.Time
	Web     fs.FS
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/login", s.login)
	mux.HandleFunc("/api/logout", s.logout)
	mux.HandleFunc("/api/me", s.me)
	mux.HandleFunc("/api/password", s.password)
	mux.HandleFunc("/api/status", s.status)
	mux.HandleFunc("/api/stats", s.stats)
	mux.HandleFunc("/api/overview", s.overview)
	mux.HandleFunc("/api/log", s.queryLog)
	mux.HandleFunc("/api/lists", s.listCustom)
	mux.HandleFunc("/api/lists/allow", s.mutate("allow", false))
	mux.HandleFunc("/api/lists/block", s.mutate("block", false))
	mux.HandleFunc("/api/lists/cidr", s.mutate("block", true))
	mux.HandleFunc("/api/feeds", s.feeds)
	mux.HandleFunc("/api/feeds/enable", s.feedEnable)
	mux.HandleFunc("/api/reload", s.reload)
	if s.Web != nil {
		fileServer := http.FileServer(http.FS(s.Web))
		mux.Handle("/", fileServer)
	}
	return withSecurityHeaders(withBodyLimit(withAuth(s, withJSONHeaders(mux))))
}

// maxBodyBytes limita o corpo de qualquer requisição. /api/login roda antes da
// autenticação e lia o corpo inteiro: um POST grande estourava o MemoryMax=128M
// do systemd e derrubava o serviço, sem credencial nenhuma.
const maxBodyBytes = 64 << 10

func withBodyLimit(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Body != nil {
			r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
		}
		next.ServeHTTP(w, r)
	})
}

// withSecurityHeaders aplica uma CSP estrita (sem inline) como defesa em
// profundidade contra XSS, além do escape feito no cliente.
func withSecurityHeaders(next http.Handler) http.Handler {
	const csp = "default-src 'self'; script-src 'self'; style-src 'self'; " +
		"img-src 'self' data:; object-src 'none'; base-uri 'none'; frame-ancestors 'none'"
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Security-Policy", csp)
		w.Header().Set("X-Content-Type-Options", "nosniff")
		next.ServeHTTP(w, r)
	})
}

func withJSONHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/api/") {
			w.Header().Set("Cache-Control", "no-store")
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) status(w http.ResponseWriter, _ *http.Request) {
	snap := s.Engine.Snapshot()
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":        true,
		"uptime_s":  int(time.Since(s.Started).Seconds()),
		"listen":    s.Cfg.Listen,
		"upstreams": s.Cfg.Upstreams,
		"sink_mode": s.Engine.SinkMode(),
		"firewall":  s.Cfg.Firewall.Enabled,
		"snapshot":  snap,
	})
}

func (s *Server) stats(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, s.Engine.Snapshot())
}

func (s *Server) overview(w http.ResponseWriter, r *http.Request) {
	snap := s.Engine.Snapshot()
	var since uint64
	if v := r.URL.Query().Get("since"); v != "" {
		_, _ = fmt.Sscanf(v, "%d", &since)
	}
	blocked := []dnspkg.QueryEvent{}
	top := []dnspkg.TopRow{}
	var lastID uint64
	if s.Log != nil {
		blocked = s.Log.After(since, 100, true)
		if blocked == nil {
			blocked = []dnspkg.QueryEvent{}
		}
		top = s.Log.Top(8)
		if top == nil {
			top = []dnspkg.TopRow{}
		}
		lastID = s.Log.LastID()
	}
	clients := map[string]struct{}{}
	if s.Log != nil {
		for _, e := range s.Log.After(0, 200, true) {
			if e.Client != "" {
				clients[e.Client] = struct{}{}
			}
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":        true,
		"uptime_s":  int(time.Since(s.Started).Seconds()),
		"listen":    s.Cfg.Listen,
		"upstreams": s.Cfg.Upstreams,
		"sink_mode": s.Engine.SinkMode(),
		"firewall":  s.Cfg.Firewall.Enabled,
		"record":    s.Cfg.Log.Record,
		"snapshot":  snap,
		"blocked":   blocked,
		"top":       top,
		"last_id":   lastID,
		"feeds":     feedCount(s.Store),
		"clients":   len(clients),
	})
}

func (s *Server) queryLog(w http.ResponseWriter, r *http.Request) {
	if s.Log == nil {
		writeJSON(w, http.StatusOK, []any{})
		return
	}
	blockedOnly := r.URL.Query().Get("action") != "all"
	writeJSON(w, http.StatusOK, s.Log.After(0, 200, blockedOnly))
}

func (s *Server) listCustom(w http.ResponseWriter, _ *http.Request) {
	domains, err := s.Store.Domains()
	if err != nil {
		httpError(w, err)
		return
	}
	cidrs, err := s.Store.CIDRs()
	if err != nil {
		httpError(w, err)
		return
	}
	if domains == nil {
		domains = []store.DomainRow{}
	}
	if cidrs == nil {
		cidrs = []store.CIDRRow{}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"domains": domains,
		"cidrs":   cidrs,
	})
}

type mutateBody struct {
	Name string `json:"name"`
	CIDR string `json:"cidr"`
	Kind string `json:"kind"`
}

func (s *Server) mutate(defaultKind string, cidr bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPost:
			var body mutateBody
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				http.Error(w, "invalid json", http.StatusBadRequest)
				return
			}
			kind := body.Kind
			if kind == "" {
				kind = defaultKind
			}
			if cidr || body.CIDR != "" {
				value := body.CIDR
				if value == "" {
					value = body.Name
				}
				p, err := filter.ParsePrefix(value)
				if err != nil {
					http.Error(w, "invalid cidr", http.StatusBadRequest)
					return
				}
				if kind != "allow" && filter.IsUnsafeBlockPrefix(p) {
					http.Error(w, "unsafe prefix rejected", http.StatusBadRequest)
					return
				}
				if err := s.Store.UpsertCIDR(p.String(), kind); err != nil {
					httpError(w, err)
					return
				}
			} else {
				name := filter.NormalizeDomain(body.Name)
				if name == "" {
					http.Error(w, "name required", http.StatusBadRequest)
					return
				}
				if err := s.Store.UpsertDomain(name, kind); err != nil {
					httpError(w, err)
					return
				}
			}
			if err := s.Updater.RebuildLocal(); err != nil {
				httpError(w, err)
				return
			}
			writeJSON(w, http.StatusOK, map[string]any{"ok": true})
		case http.MethodDelete:
			name := r.URL.Query().Get("name")
			c := r.URL.Query().Get("cidr")
			if c != "" || cidr {
				if c == "" {
					c = name
				}
				if err := s.Store.DeleteCIDR(c); err != nil {
					httpError(w, err)
					return
				}
			} else {
				if name == "" {
					http.Error(w, "name required", http.StatusBadRequest)
					return
				}
				if err := s.Store.DeleteDomain(name); err != nil {
					httpError(w, err)
					return
				}
			}
			if err := s.Updater.RebuildLocal(); err != nil {
				httpError(w, err)
				return
			}
			writeJSON(w, http.StatusOK, map[string]any{"ok": true})
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	}
}

func (s *Server) reload(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	res, err := s.Updater.Reload()
	if err != nil {
		httpError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("json encode: %v", err)
	}
}

func httpError(w http.ResponseWriter, err error) {
	log.Printf("api: %v", err)
	http.Error(w, err.Error(), http.StatusInternalServerError)
}

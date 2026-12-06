package api

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"time"
)

const sessionCookie = "tvbox_session"
const sessionTTL = 7 * 24 * time.Hour

type ctxKey int

const ctxUser ctxKey = 1

type loginBody struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type passwordBody struct {
	Current string `json:"current"`
	Next    string `json:"next"`
}

func userFrom(r *http.Request) string {
	v, _ := r.Context().Value(ctxUser).(string)
	return v
}

func cookieToken(r *http.Request) string {
	c, err := r.Cookie(sessionCookie)
	if err != nil || c == nil {
		return ""
	}
	return c.Value
}

func setSessionCookie(w http.ResponseWriter, token string, ttl time.Duration) {
	c := &http.Cookie{
		Name:     sessionCookie,
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   int(ttl.Seconds()),
	}
	if ttl <= 0 {
		c.MaxAge = -1
		c.Value = ""
	}
	http.SetCookie(w, c)
}

func withAuth(s *Server, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.URL.Path, "/api/") || r.URL.Path == "/api/login" {
			next.ServeHTTP(w, r)
			return
		}
		user, ok := s.Store.SessionUser(cookieToken(r))
		if !ok {
			writeJSON(w, http.StatusUnauthorized, map[string]any{"ok": false, "error": "não autenticado"})
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), ctxUser, user)))
	})
}

func (s *Server) login(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var body loginBody
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "json inválido"})
		return
	}
	user := strings.TrimSpace(body.Username)
	if !s.Store.Authenticate(user, body.Password) {
		writeJSON(w, http.StatusUnauthorized, map[string]any{"ok": false, "error": "usuário ou senha inválidos"})
		return
	}
	token, err := s.Store.CreateSession(user, sessionTTL)
	if err != nil {
		httpError(w, err)
		return
	}
	setSessionCookie(w, token, sessionTTL)
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "user": user})
}

func (s *Server) logout(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	s.Store.DeleteSession(cookieToken(r))
	setSessionCookie(w, "", 0)
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) me(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "user": userFrom(r)})
}

func (s *Server) password(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var body passwordBody
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "json inválido"})
		return
	}
	user := userFrom(r)
	if err := s.Store.SetPassword(user, body.Current, body.Next); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	s.Store.DeleteUserSessionsExcept(user, cookieToken(r))
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

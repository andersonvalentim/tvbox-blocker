package store

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"fmt"
	"time"

	"golang.org/x/crypto/bcrypt"
)

const DefaultUser = "admin"
const DefaultPass = "admin"

func (s *Store) EnsureAdmin() error {
	var n int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM users`).Scan(&n); err != nil {
		return err
	}
	if n > 0 {
		return nil
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(DefaultPass), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	_, err = s.db.Exec(`INSERT INTO users(username, password_hash) VALUES(?,?)`, DefaultUser, string(hash))
	return err
}

func (s *Store) Authenticate(user, pass string) bool {
	var hash string
	err := s.db.QueryRow(`SELECT password_hash FROM users WHERE username=?`, user).Scan(&hash)
	if err != nil {
		return false
	}
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(pass)) == nil
}

func (s *Store) SetPassword(user, current, next string) error {
	if len(next) < 4 {
		return fmt.Errorf("senha nova precisa de pelo menos 4 caracteres")
	}
	if !s.Authenticate(user, current) {
		return fmt.Errorf("senha atual incorreta")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(next), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	_, err = s.db.Exec(`UPDATE users SET password_hash=? WHERE username=?`, string(hash), user)
	return err
}

func (s *Store) CreateSession(user string, ttl time.Duration) (string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	token := hex.EncodeToString(buf)
	exp := time.Now().Add(ttl).Unix()
	_, err := s.db.Exec(`INSERT INTO sessions(token, username, expires_at) VALUES(?,?,?)`, token, user, exp)
	return token, err
}

func (s *Store) SessionUser(token string) (string, bool) {
	if token == "" {
		return "", false
	}
	var user string
	var exp int64
	err := s.db.QueryRow(`SELECT username, expires_at FROM sessions WHERE token=?`, token).Scan(&user, &exp)
	if err == sql.ErrNoRows || err != nil {
		return "", false
	}
	if time.Now().Unix() > exp {
		_, _ = s.db.Exec(`DELETE FROM sessions WHERE token=?`, token)
		return "", false
	}
	return user, true
}

func (s *Store) DeleteSession(token string) {
	_, _ = s.db.Exec(`DELETE FROM sessions WHERE token=?`, token)
}

func (s *Store) DeleteUserSessionsExcept(user, keep string) {
	_, _ = s.db.Exec(`DELETE FROM sessions WHERE username=? AND token<>?`, user, keep)
}

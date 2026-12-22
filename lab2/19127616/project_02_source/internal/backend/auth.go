package backend

import (
	"crypto/sha256"
	"crypto/subtle"
	"maps"
	"net/http"
	"strings"
	"time"

	"golang.org/x/crypto/argon2"
	"lab2notes/internal/protocol"
)

const sessionLifetime = 8 * time.Hour

func (s *Server) derivePassword(w http.ResponseWriter, password string, salt []byte) ([]byte, bool) {
	select {
	case s.hashWork <- struct{}{}:
		defer func() { <-s.hashWork }()
		return argon2.IDKey([]byte(password), salt, 2, 19*1024, 1, 32), true
	default:
		http.Error(w, "authentication busy; retry shortly", http.StatusServiceUnavailable)
		return nil, false
	}
}

func (s *Server) register(w http.ResponseWriter, r *http.Request) {
	var input protocol.Credentials
	if !readJSON(w, r, 4096, &input) {
		return
	}
	if !protocol.ValidUser(input.Username) || len(input.Password) < 12 || len(input.Password) > 256 {
		http.Error(w, "username: 3–32 lowercase characters; password: 12–256 bytes", http.StatusBadRequest)
		return
	}
	salt := protocol.RandomBytes(16)
	hash, ok := s.derivePassword(w, input.Password, salt)
	if !ok {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.data.Users[input.Username]; exists {
		http.Error(w, "username already registered", http.StatusConflict)
		return
	}
	if s.update(w, func(next *state) { next.Users[input.Username] = account{salt, hash} }) {
		w.WriteHeader(http.StatusCreated)
	}
}

func (s *Server) login(w http.ResponseWriter, r *http.Request) {
	var input protocol.Credentials
	if !readJSON(w, r, 4096, &input) {
		return
	}
	if len(input.Password) > 256 {
		http.Error(w, "invalid credentials", http.StatusUnauthorized)
		return
	}
	s.mu.Lock()
	user, exists := s.data.Users[input.Username]
	s.mu.Unlock()
	if !exists {
		user = s.dummy
	}
	candidate, ok := s.derivePassword(w, input.Password, user.Salt)
	if !ok {
		return
	}
	defer clear(candidate)
	if subtle.ConstantTimeCompare(candidate, user.Hash) != 1 || !exists {
		http.Error(w, "invalid credentials", http.StatusUnauthorized)
		return
	}
	token := protocol.ID(32)
	s.mu.Lock()
	now := s.now()
	maps.DeleteFunc(s.sessions, func(_ [sha256.Size]byte, entry loginSession) bool {
		return !now.Before(entry.expires)
	})
	s.sessions[sessionDigest(token)] = loginSession{input.Username, now.Add(sessionLifetime)}
	s.mu.Unlock()
	writeJSON(w, http.StatusCreated, protocol.Session{Token: token})
}

func bearer(r *http.Request) string {
	token, _ := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	return token
}

func sessionDigest(token string) [sha256.Size]byte {
	return sha256.Sum256([]byte(token))
}

func (s *Server) auth(next func(http.ResponseWriter, *http.Request, string)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		token := bearer(r)
		s.mu.Lock()
		session, found := s.sessions[sessionDigest(token)]
		valid := found && s.now().Before(session.expires)
		s.mu.Unlock()
		if !valid {
			w.Header().Set("WWW-Authenticate", "Bearer")
			http.Error(w, "valid session required", http.StatusUnauthorized)
			return
		}
		next(w, r, session.user)
	}
}

func (s *Server) logout(w http.ResponseWriter, r *http.Request, _ string) {
	s.mu.Lock()
	delete(s.sessions, sessionDigest(bearer(r)))
	s.mu.Unlock()
	w.WriteHeader(http.StatusNoContent)
}

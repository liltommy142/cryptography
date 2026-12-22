package backend

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"io"
	"log"
	"maps"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/gofrs/flock"
	"lab2notes/internal/protocol"
)

type account struct {
	Salt []byte `json:"salt"`
	Hash []byte `json:"hash"`
}

type state struct {
	Users  map[string]account        `json:"users"`
	Notes  map[string]protocol.Note  `json:"notes"`
	Shares map[string]protocol.Share `json:"shares"`
}

type loginSession struct {
	user    string
	expires time.Time
}

type Server struct {
	mu       sync.Mutex
	path     string
	lock     *flock.Flock
	now      func() time.Time
	data     state
	sessions map[[sha256.Size]byte]loginSession
	hashWork chan struct{}
	dummy    account
}

func Open(path string, now func() time.Time) (*Server, error) {
	path, err := databasePath(path)
	if err != nil {
		return nil, err
	}
	lock := flock.New(path+".lock", flock.SetPermissions(0600))
	acquired, err := lock.TryLock()
	if err != nil {
		_ = lock.Close()
		return nil, err
	}
	if !acquired {
		_ = lock.Close()
		return nil, errors.New("database is already open in another server")
	}
	server, err := load(path, now)
	if err != nil {
		_ = lock.Close()
		return nil, err
	}
	server.lock = lock
	return server, nil
}

func databasePath(path string) (string, error) {
	absolute, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	dir := filepath.Dir(absolute)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return "", err
	}
	dir, err = filepath.EvalSymlinks(dir)
	if err != nil {
		return "", err
	}
	path = filepath.Join(dir, filepath.Base(absolute))
	info, err := os.Lstat(path)
	if errors.Is(err, os.ErrNotExist) {
		return path, nil
	}
	if err != nil {
		return "", err
	}
	if info.Mode()&os.ModeSymlink != 0 {
		path, err = filepath.EvalSymlinks(path)
		if err != nil {
			return "", err
		}
		info, err = os.Stat(path)
		if err != nil {
			return "", err
		}
	}
	if !info.Mode().IsRegular() {
		return "", errors.New("expected a regular database file")
	}
	return path, nil
}

// Close releases the database lock after HTTP handlers have stopped.
func (s *Server) Close() error {
	return s.lock.Close()
}

func load(path string, now func() time.Time) (*Server, error) {
	server := &Server{
		path: path, now: now,
		data:     state{make(map[string]account), make(map[string]protocol.Note), make(map[string]protocol.Share)},
		sessions: make(map[[sha256.Size]byte]loginSession),
		hashWork: make(chan struct{}, 2),
		dummy:    account{protocol.RandomBytes(16), protocol.RandomBytes(32)},
	}
	raw, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return server, nil
	}
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(raw, &server.data); err != nil {
		return nil, err
	}
	if server.data.Users == nil || server.data.Notes == nil || server.data.Shares == nil {
		return nil, errors.New("invalid database structure")
	}
	return server, nil
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /v1/users", s.register)
	mux.HandleFunc("POST /v1/sessions", s.login)
	mux.HandleFunc("DELETE /v1/sessions/current", s.auth(s.logout))
	mux.HandleFunc("GET /v1/notes", s.auth(s.list))
	mux.HandleFunc("POST /v1/notes", s.auth(s.upload))
	mux.HandleFunc("GET /v1/notes/{id}", s.auth(s.download))
	mux.HandleFunc("DELETE /v1/notes/{id}", s.auth(s.deleteNote))
	mux.HandleFunc("POST /v1/shares", s.auth(s.createShare))
	mux.HandleFunc("GET /v1/shares/{id}", s.auth(s.openShare))
	mux.HandleFunc("DELETE /v1/shares/{id}", s.auth(s.revokeShare))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		mux.ServeHTTP(w, r)
	})
}

func readJSON(w http.ResponseWriter, r *http.Request, limit int64, v any) bool {
	contentType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || contentType != "application/json" {
		http.Error(w, "expected application/json", http.StatusUnsupportedMediaType)
		return false
	}
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, limit))
	d.DisallowUnknownFields()
	if err := d.Decode(v); err != nil {
		http.Error(w, "invalid JSON or oversized request", http.StatusBadRequest)
		return false
	}
	if err := d.Decode(new(any)); err != io.EOF {
		http.Error(w, "expected one JSON value", http.StatusBadRequest)
		return false
	}
	return true
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// update runs with mu held. Changes become visible only after the snapshot commits.
func (s *Server) update(w http.ResponseWriter, mutate func(*state)) bool {
	next := state{maps.Clone(s.data.Users), maps.Clone(s.data.Notes), maps.Clone(s.data.Shares)}
	now := s.now().UnixMilli()
	maps.DeleteFunc(next.Shares, func(_ string, share protocol.Share) bool {
		return share.Expires <= now
	})
	mutate(&next)
	if err := protocol.SaveJSON(s.path, next); err != nil {
		log.Printf("save database: %v", err)
		http.Error(w, "could not save data", http.StatusInternalServerError)
		return false
	}
	s.data = next
	return true
}

const maxEnvelope = 2 * protocol.MaxFile

func (s *Server) list(w http.ResponseWriter, _ *http.Request, user string) {
	s.mu.Lock()
	list := protocol.Listing{Notes: []protocol.NoteInfo{}, Shares: []protocol.ShareInfo{}}
	for _, note := range s.data.Notes {
		if note.Owner == user {
			list.Notes = append(list.Notes, note.NoteInfo)
		}
	}
	now := s.now().UnixMilli()
	for _, share := range s.data.Shares {
		if share.Owner == user && share.Expires > now {
			list.Shares = append(list.Shares, share.ShareInfo)
		}
	}
	s.mu.Unlock()
	slices.SortFunc(list.Notes, func(a, b protocol.NoteInfo) int { return strings.Compare(a.ID, b.ID) })
	slices.SortFunc(list.Shares, func(a, b protocol.ShareInfo) int { return strings.Compare(a.ID, b.ID) })
	writeJSON(w, http.StatusOK, list)
}

func (s *Server) upload(w http.ResponseWriter, r *http.Request, user string) {
	var note protocol.Note
	if !readJSON(w, r, maxEnvelope, &note) {
		return
	}
	if !protocol.ValidLabel(note.Label) {
		http.Error(w, "invalid file name: expected 1 to 255 Unicode characters", http.StatusBadRequest)
		return
	}
	if note.Owner != user || !protocol.ValidID(note.ID, 16) || len(note.WrappedKey) != 60 ||
		len(note.Ciphertext) < 28 || len(note.Ciphertext) > protocol.MaxFile+28 {
		http.Error(w, "invalid note", http.StatusBadRequest)
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.data.Notes[note.ID]; exists {
		http.Error(w, "note ID already exists", http.StatusConflict)
		return
	}
	if s.update(w, func(next *state) { next.Notes[note.ID] = note }) {
		w.WriteHeader(http.StatusCreated)
	}
}

func (s *Server) download(w http.ResponseWriter, r *http.Request, user string) {
	s.mu.Lock()
	note, found := s.data.Notes[r.PathValue("id")]
	s.mu.Unlock()
	if !found || note.Owner != user {
		http.NotFound(w, r)
		return
	}
	writeJSON(w, http.StatusOK, note)
}

func (s *Server) deleteNote(w http.ResponseWriter, r *http.Request, user string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	id := r.PathValue("id")
	if note, found := s.data.Notes[id]; !found || note.Owner != user {
		http.NotFound(w, r)
		return
	}
	if s.update(w, func(next *state) {
		delete(next.Notes, id)
		maps.DeleteFunc(next.Shares, func(_ string, share protocol.Share) bool {
			return share.NoteID == id
		})
	}) {
		w.WriteHeader(http.StatusNoContent)
	}
}

func (s *Server) createShare(w http.ResponseWriter, r *http.Request, user string) {
	var share protocol.Share
	if !readJSON(w, r, maxEnvelope, &share) {
		return
	}
	if share.Owner != user || !protocol.ValidID(share.ID, 32) ||
		len(share.Encapsulation) != 32 || len(share.Ciphertext) < 16 ||
		len(share.Ciphertext) > protocol.MaxFile+16 || share.Recipient == user {
		http.Error(w, "invalid share", http.StatusBadRequest)
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.now()
	if share.Expires <= now.UnixMilli() || share.Expires > now.Add(protocol.MaxShare).UnixMilli() {
		http.Error(w, "expiration must be within the next 7 days", http.StatusBadRequest)
		return
	}
	if note, ok := s.data.Notes[share.NoteID]; !ok || note.Owner != user {
		http.NotFound(w, r)
		return
	}
	if _, ok := s.data.Users[share.Recipient]; !ok {
		http.Error(w, "recipient is not registered", http.StatusBadRequest)
		return
	}
	if _, ok := s.data.Shares[share.ID]; ok {
		http.Error(w, "share ID already exists", http.StatusConflict)
		return
	}
	if s.update(w, func(next *state) { next.Shares[share.ID] = share }) {
		w.WriteHeader(http.StatusCreated)
	}
}

func (s *Server) openShare(w http.ResponseWriter, r *http.Request, user string) {
	s.mu.Lock()
	share, found := s.data.Shares[r.PathValue("id")]
	available := found && share.Recipient == user && share.Expires > s.now().UnixMilli()
	s.mu.Unlock()
	if !available {
		http.NotFound(w, r)
		return
	}
	writeJSON(w, http.StatusOK, share)
}

func (s *Server) revokeShare(w http.ResponseWriter, r *http.Request, user string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	id := r.PathValue("id")
	if share, found := s.data.Shares[id]; !found || share.Owner != user {
		http.NotFound(w, r)
		return
	}
	if s.update(w, func(next *state) { delete(next.Shares, id) }) {
		w.WriteHeader(http.StatusNoContent)
	}
}

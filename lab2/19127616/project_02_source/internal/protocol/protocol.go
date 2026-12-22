package protocol

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"time"
	"unicode/utf8"
)

const (
	MaxFile    = 4 << 20
	MaxLabel   = 255
	MaxShare   = 7 * 24 * time.Hour
	Origin     = "http://127.0.0.1:8080"
	ShareRoute = "/v1/shares/"
)

var usernamePattern = regexp.MustCompile("^[a-z][a-z0-9_-]{2,31}$")

func ValidUser(name string) bool {
	return usernamePattern.MatchString(name)
}

func ValidLabel(label string) bool {
	return label != "" && utf8.ValidString(label) && utf8.RuneCountInString(label) <= MaxLabel
}

func RandomBytes(n int) []byte {
	result := make([]byte, n)
	rand.Read(result)
	return result
}

func ID(n int) string {
	return base64.RawURLEncoding.EncodeToString(RandomBytes(n))
}

func ValidID(id string, size int) bool {
	raw, err := base64.RawURLEncoding.Strict().DecodeString(id)
	return err == nil && len(raw) == size && base64.RawURLEncoding.EncodeToString(raw) == id
}

type Credentials struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type Session struct {
	Token string `json:"token"`
}

type NoteInfo struct {
	ID    string `json:"id"`
	Owner string `json:"owner"`
	Label string `json:"label"`
}

type Note struct {
	NoteInfo
	WrappedKey []byte `json:"wrapped_key"`
	Ciphertext []byte `json:"ciphertext"`
}

type ShareInfo struct {
	ID        string `json:"id"`
	NoteID    string `json:"note_id"`
	Owner     string `json:"owner"`
	Recipient string `json:"recipient"`
	Expires   int64  `json:"expires_unix_ms"`
}

type Share struct {
	ShareInfo
	Encapsulation []byte `json:"encapsulation"`
	Ciphertext    []byte `json:"ciphertext"`
}

type Listing struct {
	Notes  []NoteInfo  `json:"notes"`
	Shares []ShareInfo `json:"shares"`
}

// SaveJSON commits via a same-directory rename and keeps a partial write private.
func SaveJSON(path string, value any) error {
	return writeJSONFile(path, value, os.Rename)
}

// CreateJSON installs the completed file only if the destination is absent.
func CreateJSON(path string, value any) error {
	return writeJSONFile(path, value, os.Link)
}

func writeJSONFile(path string, value any, install func(string, string) error) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	file, err := os.CreateTemp(dir, ".notes-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	defer file.Close()
	if err := json.NewEncoder(file).Encode(value); err != nil {
		return err
	}
	if err := file.Sync(); err != nil {
		return err
	}
	if err := file.Close(); err != nil {
		return err
	}
	return install(file.Name(), path)
}

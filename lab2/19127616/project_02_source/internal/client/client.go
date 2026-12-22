package client

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"lab2notes/internal/crypt"
	"lab2notes/internal/protocol"
)

type profile struct {
	Origin   string `json:"origin"`
	Username string `json:"username"`
	Identity []byte `json:"identity"`
	Vault    []byte `json:"vault"`
	Token    string `json:"token,omitempty"`
}

type Client struct {
	origin, path string
	http         *http.Client
}

func New(origin, path string) (*Client, error) {
	u, err := url.Parse(origin)
	if err != nil || u.Scheme != "http" || u.User != nil || !net.ParseIP(u.Hostname()).IsLoopback() ||
		u.Port() == "" || u.Path != "" || u.ForceQuery || u.RawQuery != "" || u.Fragment != "" || u.String() != origin {
		return nil, errors.New("server origin must be http://<loopback IP>:<port>, with no trailing slash")
	}
	transport := &http.Transport{Proxy: nil, DialContext: (&net.Dialer{Timeout: 3 * time.Second}).DialContext}
	return &Client{origin, path, &http.Client{
		Transport: transport,
		Timeout:   30 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}}, nil
}

type responseError struct {
	status  int
	message string
}

func (e *responseError) Error() string {
	return fmt.Sprintf("HTTP %d: %s", e.status, e.message)
}

func (c *Client) request(method, path, token string, input, output any) error {
	var body io.Reader
	if input != nil {
		raw, err := json.Marshal(input)
		if err != nil {
			return err
		}
		body = bytes.NewReader(raw)
	}
	req, err := http.NewRequest(method, c.origin+path, body)
	if err != nil {
		return err
	}
	if input != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	res, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("server request failed: %w", err)
	}
	defer res.Body.Close()
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		message, _ := io.ReadAll(io.LimitReader(res.Body, 512))
		return &responseError{res.StatusCode, strings.TrimSpace(string(message))}
	}
	if output != nil {
		limit := int64(8 * protocol.MaxFile)
		raw, err := io.ReadAll(io.LimitReader(res.Body, limit+1))
		if err != nil {
			return err
		}
		if int64(len(raw)) > limit {
			return errors.New("server response exceeded size limit")
		}
		return json.Unmarshal(raw, output)
	}
	return nil
}

func (c *Client) load() (profile, error) {
	var p profile
	info, err := os.Stat(c.path)
	if err != nil {
		return p, err
	}
	if !info.Mode().IsRegular() {
		return p, errors.New("expected a regular profile file")
	}
	file, err := os.Open(c.path)
	if err != nil {
		return p, err
	}
	defer file.Close()
	stat, err := file.Stat()
	if err != nil {
		return p, err
	}
	if !stat.Mode().IsRegular() || stat.Size() > 4096 {
		return p, errors.New("invalid profile file")
	}
	if runtime.GOOS != "windows" && stat.Mode().Perm()&0077 != 0 {
		return p, errors.New("profile permissions are too broad; set them to 0600")
	}
	if err := json.NewDecoder(file).Decode(&p); err != nil {
		return p, err
	}
	if p.Origin != c.origin {
		return p, errors.New("profile belongs to a different server origin")
	}
	if !protocol.ValidUser(p.Username) || len(p.Identity) != crypt.KeySize || len(p.Vault) != crypt.KeySize {
		return p, errors.New("invalid profile contents")
	}
	return p, nil
}

func (c *Client) active() (profile, error) {
	p, err := c.load()
	if errors.Is(err, os.ErrNotExist) || err == nil && p.Token == "" {
		return p, errors.New("log in first with this profile")
	}
	return p, err
}

func (c *Client) Register(username, password string) error {
	return c.request(http.MethodPost, "/v1/users", "", protocol.Credentials{Username: username, Password: password}, nil)
}

// Login reports whether it created a local key profile.
func (c *Client) Login(username, password string) (bool, error) {
	p, err := c.load()
	firstLogin := errors.Is(err, os.ErrNotExist)
	if firstLogin {
		identity, err := crypt.NewIdentity()
		if err != nil {
			return false, err
		}
		p = profile{Origin: c.origin, Username: username, Identity: identity, Vault: protocol.RandomBytes(crypt.KeySize)}
	} else if err != nil {
		return false, err
	}
	if p.Username != username {
		return false, errors.New("profile belongs to another user; choose a different -profile")
	}
	var session protocol.Session
	if err := c.request(http.MethodPost, "/v1/sessions", "", protocol.Credentials{Username: username, Password: password}, &session); err != nil {
		return false, err
	}
	if !protocol.ValidID(session.Token, 32) {
		return false, errors.New("server returned an invalid session token")
	}
	created, err := c.saveSession(p, session.Token, firstLogin)
	if err != nil {
		_ = c.request(http.MethodDelete, "/v1/sessions/current", session.Token, nil, nil)
	}
	return created, err
}

func (c *Client) saveSession(p profile, token string, firstLogin bool) (bool, error) {
	if firstLogin {
		p.Token = token
		err := protocol.CreateJSON(c.path, p)
		if !errors.Is(err, os.ErrExist) {
			return err == nil, err
		}
		username := p.Username
		p, err = c.load()
		if err != nil {
			return false, err
		}
		if p.Username != username {
			return false, errors.New("profile was created for another user")
		}
	}
	oldToken := p.Token
	p.Token = token
	if err := protocol.SaveJSON(c.path, p); err != nil {
		return false, err
	}
	if oldToken != "" {
		_ = c.request(http.MethodDelete, "/v1/sessions/current", oldToken, nil, nil)
	}
	return false, nil
}

func (c *Client) Logout() error {
	p, err := c.active()
	if err != nil {
		return err
	}
	if err := c.request(http.MethodDelete, "/v1/sessions/current", p.Token, nil, nil); err != nil {
		var res *responseError
		if !errors.As(err, &res) || res.status != http.StatusUnauthorized {
			return err
		}
	}
	p.Token = ""
	return protocol.SaveJSON(c.path, p)
}

func (c *Client) Key() (string, error) {
	p, err := c.load()
	if err != nil {
		return "", err
	}
	key, err := crypt.PublicKey(p.Identity)
	return base64.RawURLEncoding.EncodeToString(key), err
}

func (c *Client) Upload(path string) (string, error) {
	p, err := c.active()
	if err != nil {
		return "", err
	}
	label := filepath.Base(path)
	if !protocol.ValidLabel(label) {
		return "", fmt.Errorf("file name must have 1 to %d Unicode characters", protocol.MaxLabel)
	}
	fileInfo, err := os.Stat(path)
	if err != nil {
		return "", err
	}
	if !fileInfo.Mode().IsRegular() {
		return "", errors.New("expected a regular input file")
	}
	file, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer file.Close()
	stat, err := file.Stat()
	if err != nil {
		return "", err
	}
	if !stat.Mode().IsRegular() || stat.Size() > protocol.MaxFile {
		return "", errors.New("expected a regular file of at most 4 MiB")
	}
	plaintext, err := io.ReadAll(io.LimitReader(file, protocol.MaxFile+1))
	if err != nil {
		return "", err
	}
	defer clear(plaintext)
	if len(plaintext) > protocol.MaxFile {
		return "", errors.New("file exceeds 4 MiB")
	}
	info := protocol.NoteInfo{ID: protocol.ID(16), Owner: p.Username, Label: label}
	note, err := crypt.SealNote(p.Vault, info, plaintext)
	if err != nil {
		return "", err
	}
	return note.ID, c.request(http.MethodPost, "/v1/notes", p.Token, note, nil)
}

func (c *Client) List() (protocol.Listing, error) {
	p, err := c.active()
	var list protocol.Listing
	if err != nil {
		return list, err
	}
	err = c.request(http.MethodGet, "/v1/notes", p.Token, nil, &list)
	return list, err
}

func (c *Client) ownerPlain(p profile, id string) ([]byte, error) {
	if !protocol.ValidID(id, 16) {
		return nil, errors.New("invalid note ID")
	}
	var note protocol.Note
	if err := c.request(http.MethodGet, "/v1/notes/"+id, p.Token, nil, &note); err != nil {
		return nil, err
	}
	if note.ID != id || note.Owner != p.Username {
		return nil, errors.New("unexpected note metadata")
	}
	plaintext, err := crypt.OpenNote(p.Vault, note)
	if err != nil {
		return nil, fmt.Errorf("could not decrypt the note; check that you are using its original profile: %w", err)
	}
	return plaintext, nil
}

func (c *Client) Download(id, output string) error {
	p, err := c.active()
	if err != nil {
		return err
	}
	plaintext, err := c.ownerPlain(p, id)
	if err != nil {
		return err
	}
	defer clear(plaintext)
	return writeNewFile(output, plaintext)
}

func (c *Client) Share(id, recipient, publicKey string, ttl time.Duration) (string, error) {
	p, err := c.active()
	if err != nil {
		return "", err
	}
	if ttl < time.Second || ttl > protocol.MaxShare || !protocol.ValidUser(recipient) || recipient == p.Username {
		return "", errors.New("choose another recipient and a duration between 1s and 168h")
	}
	if !protocol.ValidID(publicKey, crypt.KeySize) {
		return "", errors.New("invalid recipient public key")
	}
	key, _ := base64.RawURLEncoding.DecodeString(publicKey)
	plaintext, err := c.ownerPlain(p, id)
	if err != nil {
		return "", err
	}
	defer clear(plaintext)
	info := protocol.ShareInfo{
		ID: protocol.ID(32), NoteID: id, Owner: p.Username,
		Recipient: recipient, Expires: time.Now().Add(ttl).UnixMilli(),
	}
	share, err := crypt.SealShare(p.Identity, key, info, plaintext)
	if err != nil {
		return "", err
	}
	err = c.request(http.MethodPost, "/v1/shares", p.Token, share, nil)
	return c.origin + protocol.ShareRoute + share.ID, err
}

func (c *Client) Receive(link, sender, publicKey, output string) error {
	p, err := c.active()
	if err != nil {
		return err
	}
	id, match := strings.CutPrefix(link, c.origin+protocol.ShareRoute)
	if !match || !protocol.ValidID(id, 32) {
		return errors.New("share URL does not match configured server")
	}
	if !protocol.ValidUser(sender) || !protocol.ValidID(publicKey, crypt.KeySize) {
		return errors.New("invalid sender username or public key")
	}
	key, _ := base64.RawURLEncoding.DecodeString(publicKey)
	var share protocol.Share
	if err := c.request(http.MethodGet, protocol.ShareRoute+id, p.Token, nil, &share); err != nil {
		return err
	}
	if share.ID != id || share.Owner != sender || share.Recipient != p.Username || share.Expires <= time.Now().UnixMilli() {
		return errors.New("unexpected or expired share metadata")
	}
	plaintext, err := crypt.OpenShare(p.Identity, key, share)
	if err != nil {
		return fmt.Errorf("share authentication failed; check the sender key and recipient profile: %w", err)
	}
	defer clear(plaintext)
	return writeNewFile(output, plaintext)
}

func (c *Client) Delete(id string) error {
	return c.remove("/v1/notes/", id, 16)
}

func (c *Client) Revoke(id string) error {
	return c.remove(protocol.ShareRoute, id, 32)
}

func (c *Client) remove(prefix, id string, size int) error {
	p, err := c.active()
	if err != nil {
		return err
	}
	if !protocol.ValidID(id, size) {
		return errors.New("invalid ID")
	}
	return c.request(http.MethodDelete, prefix+id, p.Token, nil, nil)
}

func writeNewFile(path string, plaintext []byte) error {
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	_, err = file.Write(plaintext)
	if closeErr := file.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		_ = os.Remove(path)
	}
	return err
}

package lab2_test

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"lab2notes/internal/backend"
	"lab2notes/internal/client"
	"lab2notes/internal/crypt"
	"lab2notes/internal/protocol"
)

const password = "correct-notes-password"

type fixture struct {
	dir, db, origin string
	seconds         atomic.Int64
}

type testServer struct {
	*httptest.Server
	stop func()
}

func (s *testServer) Close() {
	s.stop()
}

func newFixture(t *testing.T) *fixture {
	t.Helper()
	f := &fixture{dir: t.TempDir()}
	f.db = filepath.Join(f.dir, "server.json")
	return f
}

func (f *fixture) start(t *testing.T, address string) *testServer {
	t.Helper()
	server, err := backend.Open(f.db, func() time.Time {
		return time.Now().Add(time.Duration(f.seconds.Load()) * time.Second)
	})
	ok(t, err)
	release := sync.OnceFunc(func() { ok(t, server.Close()) })
	t.Cleanup(release)
	srv := httptest.NewUnstartedServer(server.Handler())
	_ = srv.Listener.Close()
	srv.Listener, err = net.Listen("tcp", address)
	ok(t, err)
	srv.Start()
	result := &testServer{Server: srv, stop: sync.OnceFunc(func() {
		srv.Close()
		release()
	})}
	t.Cleanup(result.Close)
	return result
}

func (f *fixture) app(t *testing.T, name string) *client.Client {
	t.Helper()
	c, err := client.New(f.origin, filepath.Join(f.dir, name+".json"))
	ok(t, err)
	return c
}

func (f *fixture) account(t *testing.T, name string) *client.Client {
	t.Helper()
	c := f.app(t, name)
	ok(t, c.Register(name, password))
	created, err := c.Login(name, password)
	ok(t, err)
	if !created {
		t.Fatal("first login did not create a key profile")
	}
	return c
}

func ok(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func reject(t *testing.T, err error, contains string) {
	t.Helper()
	if err == nil || !strings.Contains(err.Error(), contains) {
		t.Fatalf("wanted error containing %q, got %v", contains, err)
	}
}

func equalFile(t *testing.T, path string, wanted []byte) {
	t.Helper()
	actual, err := os.ReadFile(path)
	ok(t, err)
	if !bytes.Equal(actual, wanted) {
		t.Fatal("recovered file differs from input")
	}
}

func TestAuthentication(t *testing.T) {
	f := newFixture(t)
	f.origin = f.start(t, "127.0.0.1:0").URL
	alice := f.app(t, "alice")
	t.Run("register and reject invalid credentials", func(t *testing.T) {
		reject(t, alice.Register("x", password), "400")
		reject(t, alice.Register("alice", "short"), "400")
		ok(t, alice.Register("alice", password))
		reject(t, alice.Register("alice", password), "409")
		_, err := alice.Login("alice", "wrong")
		reject(t, err, "401")
		_, err = alice.Login("unknown", password)
		reject(t, err, "401")
	})
	t.Run("session and logout retain identity", func(t *testing.T) {
		_, err := alice.Login("alice", password)
		ok(t, err)
		key, err := alice.Key()
		ok(t, err)
		raw, err := os.ReadFile(filepath.Join(f.dir, "alice.json"))
		ok(t, err)
		var session protocol.Session
		ok(t, json.Unmarshal(raw, &session))
		checkSession := func(status int) {
			t.Helper()
			req, err := http.NewRequest(http.MethodGet, f.origin+"/v1/notes", nil)
			ok(t, err)
			req.Header.Set("Authorization", "Bearer "+session.Token)
			resp, err := http.DefaultClient.Do(req)
			ok(t, err)
			defer resp.Body.Close()
			if resp.StatusCode != status {
				t.Fatalf("HTTP status %d, wanted %d", resp.StatusCode, status)
			}
		}
		checkSession(http.StatusOK)
		_, err = alice.List()
		ok(t, err)
		ok(t, alice.Logout())
		checkSession(http.StatusUnauthorized)
		_, err = alice.List()
		reject(t, err, "log in first")
		created, err := alice.Login("alice", password)
		ok(t, err)
		if created {
			t.Fatal("re-login replaced the existing profile")
		}
		again, err := alice.Key()
		ok(t, err)
		if again != key {
			t.Fatal("login changed the sharing identity")
		}
	})
	t.Run("session expiry and storage", func(t *testing.T) {
		f.seconds.Store(9 * 3600)
		_, err := alice.List()
		reject(t, err, "401")
		ok(t, alice.Logout())
		raw, err := os.ReadFile(f.db)
		ok(t, err)
		if bytes.Contains(raw, []byte(password)) || bytes.Contains(raw, []byte("token")) ||
			!bytes.Contains(raw, []byte("\"salt\"")) || !bytes.Contains(raw, []byte("\"hash\"")) {
			t.Fatal("unexpected account data in server database")
		}
	})
	t.Run("server rejects requests without a session", func(t *testing.T) {
		resp, err := http.Get(f.origin + "/v1/notes")
		ok(t, err)
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusUnauthorized {
			t.Fatal(resp.Status)
		}
	})
}

func TestNoteSharing(t *testing.T) {
	f := newFixture(t)
	f.origin = f.start(t, "127.0.0.1:0").URL
	alice, bob, eve := f.account(t, "alice"), f.account(t, "bob"), f.account(t, "eve")
	aliceKey, err := alice.Key()
	ok(t, err)
	bobKey, err := bob.Key()
	ok(t, err)
	eveKey, err := eve.Key()
	ok(t, err)
	payload := []byte("private document marker\x00\xff\r\n")
	input := filepath.Join(f.dir, "note.bin")
	ok(t, os.WriteFile(input, payload, 0600))
	id, err := alice.Upload(input)
	ok(t, err)

	t.Run("owner downloads exactly and cannot overwrite", func(t *testing.T) {
		output := filepath.Join(f.dir, "owner.bin")
		ok(t, alice.Download(id, output))
		equalFile(t, output, payload)
		reject(t, alice.Download(id, output), "file exists")
		reject(t, bob.Download(id, filepath.Join(f.dir, "forbidden")), "404")
		reject(t, bob.Delete(id), "404")
		list, err := alice.List()
		ok(t, err)
		if len(list.Notes) != 1 || list.Notes[0].ID != id {
			t.Fatal("missing uploaded note in listing")
		}
	})

	t.Run("recipient opens and owner revokes", func(t *testing.T) {
		link, err := alice.Share(id, "bob", bobKey, time.Minute)
		ok(t, err)
		wrong := filepath.Join(f.dir, "wrong.bin")
		reject(t, eve.Receive(link, "alice", aliceKey, wrong), "404")
		reject(t, bob.Receive(link, "alice", eveKey, wrong), "authentication failed")
		reject(t, bob.Receive(link, "eve", aliceKey, wrong), "metadata")
		reject(t, bob.Receive("http://127.0.0.1:1"+protocol.ShareRoute+"ignored", "alice", aliceKey, wrong), "URL")
		if _, err := os.Stat(wrong); !errors.Is(err, os.ErrNotExist) {
			t.Fatal("a failed receive created a file")
		}
		list, err := alice.List()
		ok(t, err)
		if len(list.Shares) != 1 || list.Shares[0].Recipient != "bob" {
			t.Fatal("missing outgoing share in listing")
		}
		output := filepath.Join(f.dir, "recipient.bin")
		ok(t, bob.Receive(link, "alice", aliceKey, output))
		equalFile(t, output, payload)
		reject(t, bob.Revoke(list.Shares[0].ID), "404")
		ok(t, alice.Revoke(list.Shares[0].ID))
		reject(t, bob.Receive(link, "alice", aliceKey, wrong), "404")
	})

	t.Run("expiration and deletion", func(t *testing.T) {
		_, err := alice.Share(id, "bob", bobKey, 0)
		reject(t, err, "duration")
		_, err = alice.Share(id, "nobody", bobKey, time.Minute)
		reject(t, err, "400")
		link, err := alice.Share(id, "bob", bobKey, time.Minute)
		ok(t, err)
		f.seconds.Store(120)
		reject(t, bob.Receive(link, "alice", aliceKey, filepath.Join(f.dir, "expired")), "404")
		list, err := alice.List()
		ok(t, err)
		if len(list.Shares) != 0 {
			t.Fatal("expired share appeared in listing")
		}
		f.seconds.Store(0)
		again, err := alice.Share(id, "bob", bobKey, time.Minute)
		ok(t, err)
		ok(t, alice.Delete(id))
		reject(t, bob.Receive(again, "alice", aliceKey, filepath.Join(f.dir, "deleted")), "404")
		reject(t, alice.Download(id, filepath.Join(f.dir, "missing")), "404")
	})
}

func TestCryptoIntegrity(t *testing.T) {
	payload := []byte("client-side crypto")
	vault := protocol.RandomBytes(32)
	info := protocol.NoteInfo{ID: protocol.ID(16), Owner: "alice", Label: "note.txt"}
	a, err := crypt.SealNote(vault, info, payload)
	ok(t, err)
	b, err := crypt.SealNote(vault, info, payload)
	ok(t, err)
	if bytes.Equal(a.WrappedKey, b.WrappedKey) || bytes.Equal(a.Ciphertext, b.Ciphertext) {
		t.Fatal("encryption repeated an envelope")
	}
	opened, err := crypt.OpenNote(vault, a)
	ok(t, err)
	if !bytes.Equal(opened, payload) {
		t.Fatal("round trip failed")
	}
	a.Ciphertext[0] ^= 1
	_, err = crypt.OpenNote(vault, a)
	reject(t, err, "authentication")
	b.Label = "other.txt"
	_, err = crypt.OpenNote(vault, b)
	reject(t, err, "authentication")
	_, err = crypt.OpenNote(protocol.RandomBytes(32), a)
	reject(t, err, "authentication")

	alice, err := crypt.NewIdentity()
	ok(t, err)
	bob, err := crypt.NewIdentity()
	ok(t, err)
	eve, err := crypt.NewIdentity()
	ok(t, err)
	alicePublic, err := crypt.PublicKey(alice)
	ok(t, err)
	bobPublic, err := crypt.PublicKey(bob)
	ok(t, err)
	shareInfo := protocol.ShareInfo{
		ID: protocol.ID(32), NoteID: info.ID, Owner: "alice", Recipient: "bob", Expires: time.Now().Add(time.Minute).UnixMilli(),
	}
	first, err := crypt.SealShare(alice, bobPublic, shareInfo, payload)
	ok(t, err)
	second, err := crypt.SealShare(alice, bobPublic, shareInfo, payload)
	ok(t, err)
	if bytes.Equal(first.Encapsulation, second.Encapsulation) || bytes.Equal(first.Ciphertext, second.Ciphertext) {
		t.Fatal("HPKE context was reused")
	}
	opened, err = crypt.OpenShare(bob, alicePublic, first)
	ok(t, err)
	if !bytes.Equal(opened, payload) {
		t.Fatal("HPKE round trip failed")
	}
	_, err = crypt.OpenShare(eve, alicePublic, first)
	reject(t, err, "authentication")
	first.Expires++
	_, err = crypt.OpenShare(bob, alicePublic, first)
	reject(t, err, "authentication")
	second.Ciphertext[0] ^= 1
	_, err = crypt.OpenShare(bob, alicePublic, second)
	reject(t, err, "authentication")
}

func TestPersistenceAndConcurrentUploads(t *testing.T) {
	f := newFixture(t)
	service := f.start(t, "127.0.0.1:0")
	f.origin = service.URL
	alice, bob := f.account(t, "alice"), f.account(t, "bob")
	payload := []byte("only the clients should retain this phrase")
	input := filepath.Join(f.dir, "input.bin")
	ok(t, os.WriteFile(input, payload, 0600))
	var wg sync.WaitGroup
	const workers = 6
	results := make(chan error, workers)
	for range workers {
		wg.Go(func() {
			_, err := alice.Upload(input)
			results <- err
		})
	}
	wg.Wait()
	for range workers {
		ok(t, <-results)
	}
	list, err := alice.List()
	ok(t, err)
	if len(list.Notes) != workers {
		t.Fatalf("lost a concurrent upload: got %d of %d", len(list.Notes), workers)
	}
	bobKey, err := bob.Key()
	ok(t, err)
	aliceKey, err := alice.Key()
	ok(t, err)
	link, err := alice.Share(list.Notes[0].ID, "bob", bobKey, time.Minute)
	ok(t, err)
	serverData, err := os.ReadFile(f.db)
	ok(t, err)
	t.Run("server has ciphertext and no client keys", func(t *testing.T) {
		profile, err := os.ReadFile(filepath.Join(f.dir, "alice.json"))
		ok(t, err)
		if !bytes.Contains(profile, []byte("\"vault\"")) ||
			bytes.Contains(serverData, []byte("\"vault\"")) ||
			bytes.Contains(serverData, []byte("\"identity\"")) ||
			bytes.Contains(serverData, payload) ||
			bytes.Contains(serverData, []byte(base64.StdEncoding.EncodeToString(payload))) {
			t.Fatal("unexpected key or plaintext serialization")
		}
	})
	t.Run("restart retains data and invalidates sessions", func(t *testing.T) {
		address := service.Listener.Addr().String()
		service.Close()
		f.start(t, address)
		_, err := alice.List()
		reject(t, err, "401")
		_, err = alice.Login("alice", password)
		ok(t, err)
		_, err = bob.Login("bob", password)
		ok(t, err)
		out := filepath.Join(f.dir, "from-restart.bin")
		ok(t, bob.Receive(link, "alice", aliceKey, out))
		equalFile(t, out, payload)
	})
}

func TestFailedSaveDoesNotCommit(t *testing.T) {
	f := newFixture(t)
	f.origin = f.start(t, "127.0.0.1:0").URL
	alice := f.account(t, "alice")
	input := filepath.Join(f.dir, "note.txt")
	ok(t, os.WriteFile(input, []byte("data"), 0600))
	ok(t, os.Rename(f.db, f.db+".backup"))
	ok(t, os.Mkdir(f.db, 0700))
	_, err := alice.Upload(input)
	reject(t, err, "500")
	list, err := alice.List()
	ok(t, err)
	if len(list.Notes) != 0 {
		t.Fatal("failed commit leaked into in-memory state")
	}
	ok(t, os.Remove(f.db))
	ok(t, os.Rename(f.db+".backup", f.db))
	_, err = alice.Upload(input)
	ok(t, err)
}

func TestFileBounds(t *testing.T) {
	f := newFixture(t)
	f.origin = f.start(t, "127.0.0.1:0").URL
	alice := f.account(t, "alice")
	input := filepath.Join(f.dir, "input.bin")
	ok(t, os.WriteFile(input, nil, 0600))
	empty, err := alice.Upload(input)
	ok(t, err)
	output := filepath.Join(f.dir, "empty.bin")
	ok(t, alice.Download(empty, output))
	equalFile(t, output, nil)

	payload := bytes.Repeat([]byte{0, 0xff, 0x41, 0x42}, protocol.MaxFile/4)
	ok(t, os.WriteFile(input, payload, 0600))
	maximum, err := alice.Upload(input)
	ok(t, err)
	output = filepath.Join(f.dir, "maximum.bin")
	ok(t, alice.Download(maximum, output))
	equalFile(t, output, payload)

	ok(t, os.Truncate(input, protocol.MaxFile+1))
	_, err = alice.Upload(input)
	reject(t, err, "4 MiB")
}

func TestDatabaseExclusivity(t *testing.T) {
	f := newFixture(t)
	service := f.start(t, "127.0.0.1:0")
	f.origin = service.URL
	alice := f.account(t, "alice")
	input := filepath.Join(f.dir, "input.txt")
	payload := []byte("one writer protects this note")
	ok(t, os.WriteFile(input, payload, 0600))
	id, err := alice.Upload(input)
	ok(t, err)

	checkLocked := func(path string) {
		t.Helper()
		duplicate, err := backend.Open(path, time.Now)
		if duplicate != nil {
			ok(t, duplicate.Close())
		}
		reject(t, err, "database is already open")
	}
	checkLocked(f.db)
	if runtime.GOOS != "windows" {
		alias := filepath.Join(f.dir, "alias.json")
		ok(t, os.Symlink(f.db, alias))
		checkLocked(alias)
	}

	address := service.Listener.Addr().String()
	service.Close()
	f.start(t, address)
	_, err = alice.Login("alice", password)
	ok(t, err)
	output := filepath.Join(f.dir, "restored.txt")
	ok(t, alice.Download(id, output))
	equalFile(t, output, payload)
}

func TestClientProfile(t *testing.T) {
	f := newFixture(t)
	f.origin = f.start(t, "127.0.0.1:0").URL
	alice := f.account(t, "alice")
	input := filepath.Join(f.dir, "input.txt")
	ok(t, os.WriteFile(input, []byte("only the old profile opens this"), 0600))
	id, err := alice.Upload(input)
	ok(t, err)

	other := f.app(t, "another-profile")
	created, err := other.Login("alice", password)
	ok(t, err)
	if !created {
		t.Fatal("the client did not report the newly generated profile")
	}
	output := filepath.Join(f.dir, "output.txt")
	reject(t, other.Download(id, output), "original profile")
	if _, err := os.Stat(output); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("failed decryption created an output file")
	}

	if runtime.GOOS != "windows" {
		path := filepath.Join(f.dir, "alice.json")
		ok(t, os.Chmod(path, 0644))
		_, err := alice.Key()
		reject(t, err, "profile permissions are too broad")
		ok(t, os.Chmod(path, 0600))
		_, err = alice.Key()
		ok(t, err)
	}
}

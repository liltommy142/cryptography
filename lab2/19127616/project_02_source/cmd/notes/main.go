package main

import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"golang.org/x/term"
	"lab2notes/internal/backend"
	"lab2notes/internal/client"
	"lab2notes/internal/protocol"
)

const help = `Usage:
  notes serve [-listen 127.0.0.1:8080] [-db server.json]
  notes [-server http://127.0.0.1:8080] [-profile FILE] COMMAND

Commands:
  register USER         Create a server account
  login USER            Sign in and initialize the local profile
  logout                Revoke this session and retain local encryption keys
  key                   Print this profile's public sharing key
  upload FILE           Encrypt and upload a file; print its note ID
  list                  List your notes and shares
  download ID OUTPUT    Download and decrypt your note
  share ID USER PUBLIC_KEY DURATION
                        Share a note for a duration such as 15m; print the URL
  receive URL SENDER SENDER_PUBLIC_KEY OUTPUT
                        Open a share addressed to you
  revoke SHARE_ID       Cancel an outgoing share
  delete ID             Delete a note and its outgoing shares
`

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) == 0 || args[0] == "help" {
		fmt.Print(help)
		return nil
	}
	if args[0] == "serve" {
		return serve(args[1:])
	}
	flags := flag.NewFlagSet("notes", flag.ContinueOnError)
	flags.Usage = func() { fmt.Fprint(flags.Output(), help) }
	origin := flags.String("server", protocol.Origin, "server origin")
	profile := flags.String("profile", "", "path to the local key profile")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	args = flags.Args()
	if len(args) == 0 {
		return errors.New("missing command; run notes help")
	}
	arity := map[string]int{
		"register": 1, "login": 1, "logout": 0, "key": 0, "upload": 1, "list": 0,
		"download": 2, "share": 4, "receive": 4, "revoke": 1, "delete": 1,
	}
	count, known := arity[args[0]]
	if !known || len(args) != count+1 {
		return errors.New("unknown command or wrong number of arguments; run notes help")
	}
	if *profile == "" {
		path, err := defaultProfile()
		if err != nil {
			return err
		}
		*profile = path
	}
	c, err := client.New(*origin, *profile)
	if err != nil {
		return err
	}
	switch args[0] {
	case "register", "login":
		password, err := readPassword()
		if err != nil {
			return err
		}
		if args[0] == "register" {
			return c.Register(args[1], password)
		}
		created, err := c.Login(args[1], password)
		if created {
			fmt.Fprintln(os.Stderr, "Created a new key profile. Existing notes require the original profile.")
		}
		return err
	case "logout":
		return c.Logout()
	case "key":
		return printResult(c.Key())
	case "upload":
		return printResult(c.Upload(args[1]))
	case "list":
		list, err := c.List()
		if err != nil {
			return err
		}
		if len(list.Notes) == 0 && len(list.Shares) == 0 {
			fmt.Println("No notes or active shares.")
		}
		for _, note := range list.Notes {
			fmt.Printf("note  %s  %q\n", note.ID, note.Label)
		}
		for _, share := range list.Shares {
			fmt.Printf("share %s  note=%s  to=%s  expires=%s\n",
				share.ID, share.NoteID, share.Recipient, time.UnixMilli(share.Expires).UTC().Format(time.RFC3339))
		}
		return nil
	case "download":
		return c.Download(args[1], args[2])
	case "share":
		duration, err := time.ParseDuration(args[4])
		if err != nil {
			return err
		}
		return printResult(c.Share(args[1], args[2], args[3], duration))
	case "receive":
		return c.Receive(args[1], args[2], args[3], args[4])
	case "revoke":
		return c.Revoke(args[1])
	case "delete":
		return c.Delete(args[1])
	default:
		return errors.New("unknown command")
	}
}

func defaultProfile() (string, error) {
	const filename = "client.json"
	if runtime.GOOS != "windows" {
		return filename, nil
	}
	local := os.Getenv("LOCALAPPDATA")
	if !filepath.IsAbs(local) {
		return "", errors.New("LOCALAPPDATA is unavailable; set -profile to a file in a private directory")
	}
	path := filepath.Join(local, "Lab02", filename)
	if _, err := os.Lstat(path); errors.Is(err, os.ErrNotExist) {
		if _, err := os.Lstat(filename); err == nil {
			return "", errors.New("found an old client.json; use -profile client.json to keep the existing keys")
		}
	}
	return path, nil
}

func printResult(value string, err error) error {
	if err == nil {
		fmt.Println(value)
	}
	return err
}

func readPassword() (string, error) {
	fd := int(os.Stdin.Fd())
	if term.IsTerminal(fd) {
		fmt.Fprint(os.Stderr, "Password: ")
		password, err := term.ReadPassword(fd)
		fmt.Fprintln(os.Stderr)
		defer clear(password)
		return string(password), err
	}
	password, err := bufio.NewReader(io.LimitReader(os.Stdin, 260)).ReadString('\n')
	if err != nil && !errors.Is(err, io.EOF) {
		return "", err
	}
	return strings.TrimSuffix(strings.TrimSuffix(password, "\n"), "\r"), nil
}

func serve(args []string) error {
	flags := flag.NewFlagSet("serve", flag.ContinueOnError)
	address := flags.String("listen", "127.0.0.1:8080", "loopback IP and port")
	database := flags.String("db", "server.json", "server state file")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	host, _, err := net.SplitHostPort(*address)
	if err != nil || !net.ParseIP(host).IsLoopback() || flags.NArg() != 0 {
		return errors.New("expected -listen with a loopback IP and port")
	}
	listener, err := net.Listen("tcp", *address)
	if err != nil {
		return err
	}
	defer listener.Close()
	service, err := backend.Open(*database, time.Now)
	if err != nil {
		return err
	}
	defer service.Close()
	handler := service.Handler()
	server := &http.Server{
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       20 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
		Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Host != listener.Addr().String() && r.Host != *address {
				http.Error(w, "invalid Host", http.StatusForbidden)
				return
			}
			handler.ServeHTTP(w, r)
		}),
	}
	fmt.Println("Listening at http://" + listener.Addr().String())
	return server.Serve(listener)
}

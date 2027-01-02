package differ

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/yspoof/templstack/internal/testscale"
	"github.com/yspoof/templstack/ui"
)

// serveEnv, set in the environment of a child of the test binary, makes the
// tree's test serve its handler instead: "server" with server navigations,
// "browser" with ui.ServerNavigation(false).
const serveEnv = "TEMPLSTACK_DIFF_SERVE"

// serve runs in the child: it serves the tree on a port of the loopback,
// writes the server's URL as the first line of its output, and returns once
// its standard input ends (the parent closed it, or ended).
func serve(t *testing.T, tree Tree, mode string) {
	ui.ServerNavigation(mode != "browser")
	handler, err := tree.handler()
	if err != nil {
		t.Fatal(err)
	}
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	server := &http.Server{Handler: recorded(handler), ReadHeaderTimeout: 10 * time.Second}
	go server.Serve(listener)
	fmt.Printf("http://%s\n", listener.Addr())
	io.Copy(io.Discard, os.Stdin)
	server.Close()
}

// handler returns the tree's handler, which serves every request as the
// tree's visitor.
func (tree Tree) handler() (http.Handler, error) {
	next := tree.Handler()
	if tree.Visitor == nil {
		return next, nil
	}
	cookie, err := tree.Visitor(next)
	if err != nil {
		return nil, fmt.Errorf("the tree's visitor: %w", err)
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.Header.Set("Cookie", strings.TrimPrefix(r.Header.Get("Cookie")+"; "+cookie, "; "))
		next.ServeHTTP(w, r)
	}), nil
}

// requestsPath answers, in the child, the page requests seen since the
// last time it was asked (recorded).
const requestsPath = "/_differ/requests"

// recorded returns next recording each request for a page (not under
// /_templstack/): "METHOD PATH", with " view" when its answer was a frame
// document for the view to fill (X-Templstack-View: 1).
func recorded(next http.Handler) http.Handler {
	var mu sync.Mutex
	var seen []*string
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == requestsPath {
			mu.Lock()
			lines := make([]string, len(seen))
			for i, s := range seen {
				lines[i] = *s
			}
			seen = nil
			mu.Unlock()
			io.WriteString(w, strings.Join(lines, ", "))
			return
		}
		if strings.HasPrefix(r.URL.Path, "/_templstack/") {
			next.ServeHTTP(w, r)
			return
		}
		line := r.Method + " " + r.URL.RequestURI()
		mu.Lock()
		seen = append(seen, &line)
		mu.Unlock()
		next.ServeHTTP(w, r)
		if w.Header().Get("X-Templstack-View") == "1" {
			mu.Lock()
			line += " view"
			mu.Unlock()
		}
	})
}

// requests returns the page requests the child saw since the last call.
func (s *server) requests() string {
	response, err := http.Get(s.url + requestsPath)
	if err != nil {
		return err.Error()
	}
	defer response.Body.Close()
	body, _ := io.ReadAll(response.Body)
	return string(body)
}

// server is a child of the test binary serving the tree: a fresh process
// for each run, so state the example keeps in package variables starts
// anew.
type server struct {
	url  string
	stop func()
}

// startServer starts the child serving the tree in mode ("server" or
// "browser"), by running this test alone in the test binary with serveEnv
// set, and waits for its URL; it ends with stop, the test, or limit.
func startServer(t *testing.T, mode string, limit time.Duration) (*server, error) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), limit)
	top, _, _ := strings.Cut(t.Name(), "/")
	command := exec.CommandContext(ctx, os.Args[0], "-test.run=^"+regexp.QuoteMeta(top)+"$", "-test.count=1", "-test.timeout=0")
	// Development mode: the runtime says why a view navigation went to the
	// server, and checks a view's render against the server's.
	command.Env = append(os.Environ(), serveEnv+"="+mode, "TEMPLSTACK_DEV=1")
	command.Stderr = os.Stderr
	stdin, err := command.StdinPipe()
	if err != nil {
		cancel()
		return nil, err
	}
	stdout, err := command.StdoutPipe()
	if err != nil {
		cancel()
		return nil, err
	}
	if err := command.Start(); err != nil {
		cancel()
		return nil, err
	}
	stop := func() {
		stdin.Close()
		done := make(chan struct{})
		go func() { command.Wait(); close(done) }()
		select {
		case <-done:
		case <-time.After(testscale.Limit(5 * time.Second)):
			cancel() // kills the child this test started
			<-done
		}
		cancel()
	}
	lines := bufio.NewReader(stdout)
	first, err := lines.ReadString('\n')
	if err != nil || !strings.HasPrefix(first, "http://") {
		rest, _ := io.ReadAll(io.LimitReader(lines, 4096)) // why the child failed
		stop()
		return nil, fmt.Errorf("the %s server did not start: %v\n%s%s", mode, err, first, rest)
	}
	go io.Copy(io.Discard, lines) // the test binary's own output after the URL
	return &server{url: strings.TrimSpace(first), stop: stop}, nil
}

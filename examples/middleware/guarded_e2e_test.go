//go:build e2e

package main

import (
	_ "embed"
	"encoding/json/v2"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path"
	"reflect"
	"slices"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"
)

//go:embed testdata/guardedDriver.js
var guardedDriver string

// moduleRequest is one request of a code module: which, whether the
// browser asked with If-None-Match, and the status it got.
type moduleRequest struct {
	name        string
	conditional bool
	status      int
}

// statusWriter records the status of an answer.
type statusWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusWriter) WriteHeader(status int) {
	w.status = status
	w.ResponseWriter.WriteHeader(status)
}

// TestGuardedCodeInTheBrowser counts, in headless Chrome, the code module
// requests of a signed-in visitor of a program with middleware at its root
// and on /admin: the first document load of / fetches the root's module,
// preloaded, once; a second document load revalidates it, a 304; a
// navigation in place within the root's pages asks for nothing; one into
// /admin fetches the admin's module before the swap, and the page binds;
// going back and forth in place again asks for nothing.
func TestGuardedCodeInTheBrowser(t *testing.T) {
	var mu sync.Mutex
	var requests []moduleRequest
	steps := map[string][]moduleRequest{}
	seen := 0
	results := make(chan []byte, 1)
	page := Handler()
	mux := http.NewServeMux()
	mux.HandleFunc("GET /e2e.js", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
		io.WriteString(w, guardedDriver)
	})
	mux.HandleFunc("POST /e2e/mark", func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		steps[r.URL.Query().Get("step")] = requests[seen:]
		seen = len(requests)
	})
	mux.HandleFunc("POST /e2e/result", func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		select {
		case results <- body:
		default:
		}
	})
	mux.Handle("/", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.Header.Add("Cookie", "__Host-user=ada") // signed in, as identify would
		name := path.Base(r.URL.Path)
		if strings.HasPrefix(name, "code-") {
			sw := &statusWriter{ResponseWriter: w, status: http.StatusOK}
			page.ServeHTTP(sw, r)
			mu.Lock()
			requests = append(requests, moduleRequest{name, r.Header.Get("If-None-Match") != "", sw.status})
			mu.Unlock()
			return
		}
		if r.Method != http.MethodGet || strings.HasPrefix(r.URL.Path, "/_templstack/") || r.Header.Get("X-Templstack-Navigate") != "" {
			page.ServeHTTP(w, r)
			return
		}
		answer := httptest.NewRecorder()
		page.ServeHTTP(answer, r)
		for k, v := range answer.Header() {
			w.Header()[k] = v
		}
		w.Header().Del("Content-Length")
		w.WriteHeader(answer.Code)
		io.WriteString(w, strings.Replace(answer.Body.String(), "</body>", `<script type="module" src="/e2e.js"></script></body>`, 1))
	}))
	srv := httptest.NewServer(mux)
	defer srv.Close()
	defer srv.CloseClientConnections()

	got := runChrome(t, srv.URL+"/", results)
	if want := map[string]any{"errors": []any{}, "inside": true, "entered": true, "purged": true, "again": true}; !reflect.DeepEqual(got, want) {
		t.Errorf("saw %v, want %v", got, want)
	}
	mu.Lock()
	defer mu.Unlock()
	root, admin := moduleName("main"), moduleName("github.com/yspoof/templstack/examples/middleware/admin")
	byName := func(a, b moduleRequest) int { return strings.Compare(a.name, b.name) }
	for step, want := range map[string][]moduleRequest{
		"first":   {{root, false, 200}},
		"second":  {{root, true, 304}},
		"inside":  nil,
		"entered": {{admin, false, 200}},
		"again":   nil,
	} {
		slices.SortFunc(want, byName)
		if got := slices.SortedFunc(slices.Values(steps[step]), byName); !slices.Equal(got, want) {
			t.Errorf("%s: code module requests %+v, want %+v", step, got, want)
		}
	}
	t.Logf("code module requests by step: %+v", steps)
}

// runChrome opens url in headless Chrome, muted, in a profile inside the
// package's .templstack directory, and returns what the driver posted.
// CHROME names the browser when it is not in PATH.
func runChrome(t *testing.T, url string, results chan []byte) map[string]any {
	t.Helper()
	browser := ""
	for _, name := range []string{os.Getenv("CHROME"), "google-chrome-stable", "google-chrome", "chromium", "chromium-browser"} {
		if found, err := exec.LookPath(name); name != "" && err == nil {
			browser = found
			break
		}
	}
	if browser == "" {
		t.Fatal("this test needs Google Chrome or Chromium; set CHROME to its path")
	}
	if err := os.MkdirAll(".templstack", 0o755); err != nil {
		t.Fatal(err)
	}
	profile, err := os.MkdirTemp(".templstack", "chrome")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(profile)
	command := exec.Command(browser, "--headless=new", "--disable-gpu", "--no-first-run", "--disable-extensions", "--mute-audio",
		"--disable-dev-shm-usage", "--no-sandbox", "--window-size=800,600", "--user-data-dir="+profile, url)
	// Its own process group, so stopping it stops its helper processes too.
	command.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	if err := command.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		syscall.Kill(-command.Process.Pid, syscall.SIGKILL)
		command.Wait()
	}()
	select {
	case body := <-results:
		var seen map[string]any
		if err := json.Unmarshal(body, &seen); err != nil {
			t.Fatalf("result %q: %v", body, err)
		}
		return seen
	case <-time.After(60 * time.Second):
		t.Fatal("the driver posted no result within 60 seconds")
		return nil
	}
}

//go:build e2e

package main

import (
	"bytes"
	_ "embed"
	"encoding/json/v2"
	"io"
	"maps"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"reflect"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"
)

//go:embed testdata/e2eDriver.js
var e2eDriver string

// faultyStore is the store as the browser reaches it, with faults by the
// object's name: the first try of part 2 of a "flaky" file answers 500,
// every part of a "broken" one 500, and a part of a "slow" one waits until
// the browser stops it. It counts the bytes of the parts that reach the
// store.
type faultyStore struct {
	next     http.Handler
	mu       sync.Mutex
	tries    map[string]int
	received int64
}

func (s *faultyStore) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut {
		s.next.ServeHTTP(w, r)
		return
	}
	part := r.URL.Path + "#" + r.URL.Query().Get("partNumber")
	s.mu.Lock()
	s.tries[part]++
	try := s.tries[part]
	s.mu.Unlock()
	fail := func() {
		_, _ = io.Copy(io.Discard, r.Body)
		w.Header().Set("Access-Control-Allow-Origin", r.Header.Get("Origin"))
		http.Error(w, "500 internal server error", http.StatusInternalServerError)
	}
	switch {
	case strings.Contains(part, "flaky") && strings.HasSuffix(part, "#2") && try == 1, strings.Contains(part, "broken"):
		fail()
		return
	case strings.Contains(part, "slow"):
		// The server notices the browser closing the connection once the
		// body was read.
		_, _ = io.Copy(io.Discard, r.Body)
		select {
		case <-r.Context().Done():
		case <-time.After(30 * time.Second):
		}
		return
	}
	body, _ := io.ReadAll(r.Body)
	s.mu.Lock()
	s.received += int64(len(body))
	s.mu.Unlock()
	r.Body = io.NopCloser(bytes.NewReader(body))
	s.next.ServeHTTP(w, r)
}

// appRequests counts what the application's handler received: the bytes
// of every request body, the hook requests by word, and the begins by file
// name.
type appRequests struct {
	mu     sync.Mutex
	bytes  int64
	hooks  map[string]int
	begins map[string]int
}

func (a *appRequests) wrap(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		r.Body = io.NopCloser(bytes.NewReader(body))
		a.mu.Lock()
		a.bytes += int64(len(body))
		if word := r.URL.Query().Get("_upload"); word != "" {
			a.hooks[word]++
			var begin struct {
				Name string `json:"name"`
			}
			if word == "begin" && json.Unmarshal(body, &begin) == nil {
				a.begins[begin.Name]++
			}
		}
		a.mu.Unlock()
		h.ServeHTTP(w, r)
	})
}

// TestDirectUploadsInTheBrowser drives the page in headless Chrome, its
// store on another origin: a cover of three parts and a file go straight to
// the store while the application receives none of their bytes, the
// progress reaching 1; a part that fails once is tried again; a part that
// always fails ends as the field's error and an abort; cancel sends one
// abort; after a 422 for the title the next submit reuses the upload.
func TestDirectUploadsInTheBrowser(t *testing.T) {
	assets.Lock()
	assets.byRef, assets.next, assets.saved = nil, 0, nil
	assets.Unlock()
	results := make(chan []byte, 1)
	app := &appRequests{hooks: map[string]int{}, begins: map[string]int{}}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /e2e/driver.js", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
		w.Write([]byte(e2eDriver))
	})
	mux.HandleFunc("POST /e2e/result", func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		select {
		case results <- body:
		default:
		}
	})
	// The driver's steps, in the test's log.
	mux.HandleFunc("POST /e2e/log", func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		t.Logf("driver: %s", body)
	})
	mux.Handle("/", app.wrap(withDriver(Handler())))
	srv := httptest.NewServer(mux)
	defer srv.Close()
	defer srv.CloseClientConnections()
	faults := &faultyStore{tries: map[string]int{}}
	storeSrv := httptest.NewServer(faults)
	defer storeSrv.Close()
	defer storeSrv.CloseClientConnections()
	store = NewStore(storeSrv.URL, srv.URL)
	faults.next = store

	seen := runChrome(t, srv.URL+"/", results)
	want := map[string]any{
		"ready":   true,
		"first":   map[string]any{"saved": "First | photo.png (2561 KiB) | notes.txt (1 KiB)", "maxProgress": 1.0, "partial": true},
		"flaky":   map[string]any{"saved": "Flaky | flaky.png (1536 KiB)", "coverError": ""},
		"broken":  map[string]any{"coverError": "could not be uploaded", "failed": "", "pending": false},
		"cancel":  map[string]any{"coverError": "", "failed": "", "pending": false},
		"reuse":   map[string]any{"titleError": "is required, at most 80 characters", "saved": "Again | again.png (1229 KiB)"},
		"console": []any{},
	}
	if !reflect.DeepEqual(seen, want) {
		t.Errorf("saw %v\nwant %v", seen, want)
	}
	app.mu.Lock()
	defer app.mu.Unlock()
	faults.mu.Lock()
	defer faults.mu.Unlock()
	// The files saved, 5.2 MiB, went to the store; the application got
	// hook requests and URL-encoded forms, a few KiB.
	if faults.received < 5454107 || app.bytes > 64<<10 {
		t.Errorf("the store received %d bytes, the application %d", faults.received, app.bytes)
	}
	for part, tries := range faults.tries {
		switch {
		case strings.Contains(part, "flaky") && strings.HasSuffix(part, "#2") && tries != 2:
			t.Errorf("%s: %d tries, want 2", part, tries)
		case strings.Contains(part, "broken") && tries != 4:
			t.Errorf("%s: %d tries, want 4", part, tries)
		}
	}
	if app.hooks["abort"] != 2 || app.begins["again.png"] != 1 || app.begins["broken.png"] != 1 {
		t.Errorf("hooks %v, begins %v: want 2 aborts (broken, slow) and one begin of again.png", app.hooks, app.begins)
	}
	if store.Unfinished() != 0 {
		t.Errorf("%d uploads left unfinished at the store", store.Unfinished())
	}
}

// withDriver serves h's pages with the driver's script in their head.
func withDriver(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		recorded := httptest.NewRecorder()
		h.ServeHTTP(recorded, r)
		body := recorded.Body.Bytes()
		if strings.HasPrefix(recorded.Header().Get("Content-Type"), "text/html") {
			body = bytes.Replace(body, []byte("</head>"), []byte(`<script type="module" src="/e2e/driver.js"></script></head>`), 1)
		}
		maps.Copy(w.Header(), recorded.Header())
		w.Header().Del("Content-Length")
		w.WriteHeader(recorded.Code)
		w.Write(body)
	})
}

// runChrome opens url in headless Chrome, muted, in a profile inside the
// package's .templstack directory, and returns what the driver posted.
// CHROME names the browser when it is not in PATH.
func runChrome(t *testing.T, url string, results chan []byte) map[string]any {
	t.Helper()
	browser := ""
	for _, name := range []string{os.Getenv("CHROME"), "google-chrome-stable", "google-chrome", "chromium", "chromium-browser"} {
		if path, err := exec.LookPath(name); name != "" && err == nil {
			browser = path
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
		t.Logf("the driver saw %s", body)
		return seen
	case <-time.After(90 * time.Second):
		t.Fatal("the driver posted no result within 90 seconds")
		return nil
	}
}

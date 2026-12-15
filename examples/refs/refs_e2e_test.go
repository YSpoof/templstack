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
	"reflect"
	"strings"
	"syscall"
	"testing"
	"time"
)

//go:embed testdata/e2eDriver.js
var e2eDriver string

// TestFocusBackByID drives the dialog of the notice shard in headless
// Chrome. Its on.Close gives the focus to the button of the loader shard,
// found by its id, after each way of closing it: opened by a click and
// closed by Back; opened by Forward, with the focus elsewhere, and closed as
// Escape closes it; and closed after the loader's render again replaced the
// button that had the focus.
func TestFocusBackByID(t *testing.T) {
	results := make(chan []byte, 1)
	page := Handler()
	mux := http.NewServeMux()
	mux.HandleFunc("GET /e2e.js", func(w http.ResponseWriter, r *http.Request) {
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
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		answer := httptest.NewRecorder()
		page.ServeHTTP(answer, r)
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write([]byte(strings.Replace(answer.Body.String(), "</body>", `<script type="module" src="/e2e.js"></script></body>`, 1)))
	})
	mux.Handle("/", page)
	srv := httptest.NewServer(mux)
	defer srv.Close()
	defer srv.CloseClientConnections()

	seen := runChrome(t, srv.URL+"/", results)
	want := map[string]any{
		"ready":        true,
		"clickOpens":   true,
		"afterBack":    "loadButton",
		"forwardOpens": true,
		"afterForward": "loadButton",
		"replaced":     true,
		"afterRefresh": "loadButton",
		"errors":       []any{},
	}
	if !reflect.DeepEqual(seen, want) {
		t.Errorf("saw %v\nwant %v", seen, want)
	}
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
	case <-time.After(60 * time.Second):
		t.Fatal("the driver posted no result within 60 seconds")
		return nil
	}
}

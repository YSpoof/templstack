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
	"syscall"
	"testing"
	"time"
)

//go:embed testdata/e2eDriver.js
var e2eDriver string

// TestToastsInTheBrowser drives the page in headless Chrome (Scenario
// "Flash on a stay", with no script of the page's own): a flash on a stay
// adds a toast, a failed call adds the generic toast, a toast goes by its
// button and another after its seconds; a redirect's flash shows from the
// destination's render, and a stay's on that page joins it in the stack.
func TestToastsInTheBrowser(t *testing.T) {
	results := make(chan []byte, 1)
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
	mux.Handle("/", withDriver(Handler()))
	srv := httptest.NewServer(mux)
	defer srv.Close()
	defer srv.CloseClientConnections()

	seen := runChrome(t, srv.URL+"/", results)
	// The click handler's call fails: the runtime reports the handler's
	// failure, nothing else.
	errors, _ := seen["errors"].([]any)
	if len(errors) != 1 || !strings.Contains(errors[0].(string), "procedure toasts.broken failed: status 503") {
		t.Errorf("console: %v", errors)
	}
	delete(seen, "errors")
	want := map[string]any{
		"ready":                true,
		"afterStay":            []any{"success: Saved “milk”."},
		"afterFailure":         []any{"success: Saved “milk”.", "error: Something went wrong. Try again."},
		"afterClose":           []any{"error: Something went wrong. Try again."},
		"goneInTime":           true,
		"afterRedirect":        []any{"info: Published “Tea”."},
		"afterRedirectAndStay": []any{"info: Published “Tea”.", "success: Saved “bread”."},
	}
	if !reflect.DeepEqual(seen, want) {
		t.Errorf("saw %v\nwant %v", seen, want)
	}
}

// withDriver serves h's pages with the driver's script in their head: the
// page has no script of its own to carry it.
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
	case <-time.After(60 * time.Second):
		t.Fatal("the driver posted no result within 60 seconds")
		return nil
	}
}

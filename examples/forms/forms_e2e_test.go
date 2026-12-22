//go:build e2e

package main

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/json/v2"
	"fmt"
	"io"
	"maps"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"reflect"
	"strings"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	"github.com/a-h/templ"
	"github.com/yspoof/templstack/ui"
)

//go:embed testdata/e2eDriver.js
var e2eDriver string

// TestFormsInTheBrowser drives the page in headless Chrome: the dialog's
// form stays open with its error cleared and its field reset, the list
// shows the new item, templstack:flash comes before app:added; typing
// clears an error; Reset clears it on reopening; the sign-up's flash shows
// once after the redirect, in place and without the runtime; the
// attributes of signUp.Field follow an error in place and the password is
// emptied after it; the password's hint stays in aria-describedby, the error's
// id joining it while one shows; on the page a failed document submission rendered,
// typing clears the error and aria-invalid; a hover
// prefetch while a flash waits gets 204 and leaves it to the click's page.
func TestFormsInTheBrowser(t *testing.T) {
	emptyList(t)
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
	// The value of a flash cookie this process sealed, which the driver
	// plants as the cookie a redirect would have left.
	mux.HandleFunc("GET /e2e/flash", func(w http.ResponseWriter, r *http.Request) {
		rw := httptest.NewRecorder()
		ui.Page(func(*http.Request) templ.Component {
			return templ.ComponentFunc(func(ctx context.Context, _ io.Writer) error {
				ui.Flash(ctx, "info", "Hovered")
				return nil
			})
		}).ServeHTTP(rw, r)
		for _, c := range rw.Result().Cookies() {
			if c.Name == "__Host-flash" {
				io.WriteString(w, c.Value)
			}
		}
	})
	// Every POST the page sends, which /e2e/posts tells the driver.
	var posts atomic.Int64
	mux.HandleFunc("GET /e2e/posts", func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, posts.Load()) })
	h := Handler()
	mux.Handle("/", withDriver(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			posts.Add(1)
		}
		h.ServeHTTP(w, r)
	})))
	srv := httptest.NewServer(mux)
	defer srv.Close()
	defer srv.CloseClientConnections()

	seen := runChrome(t, srv.URL+"/", results)
	stay := map[string]any{"open": true, "field": "", "error": "", "url": "/", "history": 1.0}
	want := map[string]any{
		"ready":         true,
		"required":      true,
		"clearedOnEdit": true,
		"added":         true,
		"listed":        true,
		"addPosts":      1.0,
		"afterStay":     stay,
		"duplicate":     true,
		"afterReopen":   map[string]any{"open": true, "field": "Tea", "cleared": true},
		"flashes": []any{map[string]any{
			"kind": "success", "text": "Added Tea.", "bubbles": false, "cancelable": false, "toast": "Added Tea.", "toastHidden": false,
		}},
		"addedEvents": []any{map[string]any{"detail": "Tea", "flashesBefore": 1.0, "field": "", "disabledAfter": false}},
		"passwordHint": map[string]any{
			"before":    []any{nil, "passwordHint"},
			"failed":    []any{"true", "passwordHint ts:forms.signUp:Password"},
			"corrected": []any{nil, "passwordHint"},
		},
		"fieldHelper": map[string]any{
			"invalid": "true", "described": "is required, at most 40 characters", "password": "", "city": "Lisbon",
			"afterEdit": []any{nil, nil}, "afterFix": map[string]any{"name": []any{nil, nil}, "age": "true"},
		},
		"documentEdit": map[string]any{
			"before": map[string]any{"error": "is required, at most 40 characters", "invalid": "true"},
			"after":  map[string]any{"error": "", "invalid": nil},
		},
		"inPlaceFlash":       "Welcome, linus! Newsletter: yes",
		"inPlaceFlashAgain":  false,
		"documentFlash":      "Welcome, grace! Newsletter: yes",
		"documentFlashAgain": false,
		"prefetch": map[string]any{
			"prefetchStatus": 204.0, "shownBefore": "Welcome, grace! Newsletter: yes", "waitingBefore": true,
			"shownAfter": "Hovered", "fetches": 2.0, "waitingAfter": false, "reported": []any{},
		},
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
// flags are more command-line flags of the browser.
func runChrome(t *testing.T, url string, results chan []byte, flags ...string) map[string]any {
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
	args := []string{"--headless=new", "--disable-gpu", "--no-first-run", "--disable-extensions", "--mute-audio",
		"--disable-dev-shm-usage", "--no-sandbox", "--window-size=800,600", "--user-data-dir=" + profile}
	command := exec.Command(browser, append(append(args, flags...), url)...)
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

//go:embed testdata/portugueseDriver.js
var portugueseDriver string

// TestFormsInPortuguese loads the page with Accept-Language pt-BR (Chrome's
// --accept-lang): a failed submission in place shows the framework's own
// error for Age in the words ui.ProblemText gives it.
func TestFormsInPortuguese(t *testing.T) {
	results := make(chan []byte, 1)
	mux := http.NewServeMux()
	mux.HandleFunc("GET /e2e/driver.js", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
		w.Write([]byte(portugueseDriver))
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

	seen := runChrome(t, srv.URL+"/", results, "--accept-lang=pt-BR")
	if want := map[string]any{"ready": true, "age": "não é um número inteiro"}; !reflect.DeepEqual(seen, want) {
		t.Errorf("saw %v\nwant %v", seen, want)
	}
}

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

// TestCarouselInTheBrowser drives the carousel in headless Chrome, its track
// below the fold: Next, Previous and a dot scroll the track and not the
// page, a scroll of the track by a script moves the current dot when it
// ends, and autoplay, paused while the pointer is over the carousel, goes on
// to the next slide once it leaves. A right click opens the menu at the
// pointer, prevented; its item centres the carousel with ScrollIntoView's
// options. A request for fullscreen without a user activation is refused by
// the browser and leaves no unhandled rejection. A space typed in the note
// field is left alone (not prevented, autoplay goes on); on the page it is
// prevented and stops the autoplay. The playlist's one click handler reads
// the data-track of the row a click came from with e.TargetData, ShowPopoverAt
// opens the menu below its ⋮ button, and ScrollToChild(i, AlignCenter,
// Smooth) centres a line of the lyrics in their panel, the page's scroll
// unchanged.
func TestCarouselInTheBrowser(t *testing.T) {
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
		"ready":    true,
		"next":     []any{1.0, 1.0, 0.0},
		"previous": []any{0.0, 0.0, 0.0},
		"dot":      []any{4.0, 4.0, 0.0},
		"scrolled": 2.0,
		"autoplay": 3.0,
		"menu":     []any{false, false, "50px", "61px"},
		"centred": []any{true, true, []any{
			[]any{"scrollIntoView", "carousel", map[string]any{"block": "center", "inline": "nearest", "behavior": "smooth"}},
		}},
		"fullscreen": []any{1.0, true, false},
		"space":      []any{true, "Playing: press space to stop", false, "Stopped: press space to play"},
		"picked":     []any{"Picked: Dusk", "Picked: "},
		"anchored":   []any{true, true},
		"lyrics":     []any{true, true, true},
		"errors":     []any{},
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

//go:build e2e

package main

import (
	"bytes"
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

// driver adds an entry in the page and posts what it saw: the list shows
// it, and the server's POSTs meanwhile.
const driver = `
const wait = (ms) => {
  const { promise, resolve } = Promise.withResolvers();
  setTimeout(resolve, ms);
  return promise;
};
const until = async (check) => {
  for (let i = 0; i < 500 && !check(); i++) await wait(10);
  return Boolean(check());
};
const $ = (selector) => document.querySelector(selector);
const result = { ready: await until(() => document.documentElement.dataset.templstack === "ready") };
const title = $("input.title");
title.value = "Ship it";
title.dispatchEvent(new Event("input", { bubbles: true }));
await until(() => !$("button.add").disabled);
await fetch("/e2e/reset");
$("button.add").click();
result.listed = await until(() => [...document.querySelectorAll(".tasks li")].some((li) => li.textContent.trim() === "Ship it"));
await wait(200);
result.posts = await (await fetch("/e2e/posts")).json();
await fetch("/e2e/result", { method: "POST", body: JSON.stringify(result) });
`

// TestAddInTheBrowser drives the page in headless Chrome: adding an entry
// costs one POST, the call, which carries the list's request; its answer
// carries the list's new content (ui.Refreshes).
func TestAddInTheBrowser(t *testing.T) {
	emptyTasks(t)
	results := make(chan []byte, 1)
	var mu sync.Mutex
	posts := []string{}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /e2e/driver.js", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
		io.WriteString(w, driver)
	})
	mux.HandleFunc("GET /e2e/reset", func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		posts = []string{}
		mu.Unlock()
	})
	mux.HandleFunc("GET /e2e/posts", func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		body, _ := json.Marshal(posts)
		w.Write(body)
	})
	mux.HandleFunc("POST /e2e/result", func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		select {
		case results <- body:
		default:
		}
	})
	h := Handler()
	mux.Handle("/", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			mu.Lock()
			posts = append(posts, r.URL.Path)
			mu.Unlock()
		}
		withDriver(h).ServeHTTP(w, r)
	}))
	srv := httptest.NewServer(mux)
	defer srv.Close()
	defer srv.CloseClientConnections()
	seen := runChrome(t, srv.URL+"/", results)
	want := map[string]any{"ready": true, "listed": true, "posts": []any{"/_templstack/call/refresh.add"}}
	if !reflect.DeepEqual(seen, want) {
		t.Errorf("saw %v\nwant %v", seen, want)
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
	case <-time.After(60 * time.Second):
		t.Fatal("the driver posted no result within 60 seconds")
		return nil
	}
}

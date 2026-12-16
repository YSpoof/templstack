//go:build e2e

package slashtree

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/json/v2"
	"html"
	"maps"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

//go:embed slashE2e.js
var slashDriver string

// This test has a package of its own: the tree it serves would make the
// other tests of browser/e2e run in a program with a route tree.

// recorder is a classic script in the head of every page: it records
// console errors and gives the driver e2eReady, which resolves true once
// the runtime is ready, or false after 20 seconds (as in
// browser/e2e/navigate_e2e_test.go).
const recorder = `globalThis.e2eErrors = [];
const original = console.error;
console.error = (...args) => { globalThis.e2eErrors.push(args.map(String).join(" ")); original(...args); };
globalThis.e2eReady = async () => {
  const start = performance.now();
  while (document.documentElement.dataset.templstack !== "ready") {
    if (performance.now() - start > 20000) return false;
    const { promise, resolve } = Promise.withResolvers();
    setTimeout(resolve, 25);
    await promise;
  }
  return true;
};
`

// virtualTimeBudget covers e2eReady's 20 seconds and the driver's waits.
const virtualTimeBudget = "--virtual-time-budget=40000"

var result = regexp.MustCompile(`(?s)<pre id="e2e">(.*?)</pre>`)

// chrome returns the browser to run; CHROME names it when it is not in PATH.
func chrome(t *testing.T) string {
	t.Helper()
	for _, name := range []string{os.Getenv("CHROME"), "google-chrome-stable", "google-chrome", "chromium", "chromium-browser"} {
		if path, err := exec.LookPath(name); name != "" && err == nil {
			return path
		}
	}
	t.Fatal("the end-to-end test needs Google Chrome or Chromium; set CHROME to its path")
	return ""
}

// TestTrailingSlashInTheBrowser drives a route tree with //templstack:slash
// in headless Chrome: a typed link ends in a slash and is followed in
// place; a link written by hand without the slash is fetched in place, the
// server's redirect answer followed in place, and the address bar ends at
// the slash form; the current mark is on both links; a form posts to the
// slash address and returns there; Back works. A document load of another
// spelling without the slash ends at the canonical address in the tree's
// form, after one redirect.
func TestTrailingSlashInTheBrowser(t *testing.T) {
	var targets []string
	var mu sync.Mutex
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		targets = append(targets, r.RequestURI)
		mu.Unlock()
		slashServer().ServeHTTP(w, r)
	}))
	defer srv.Close()
	seen := slashRun(t, srv.URL+"/")
	about := []any{"about", "aboutPlain"}
	compareSlash(t, seen, map[string]any{
		"ready":                  true,
		"markedHome":             []any{"home"},
		"typedHref":              "/about/",
		"typed":                  "/about/",
		"addressTyped":           "/about/",
		"markedTyped":            about,
		"back":                   "/",
		"addressBack":            "/",
		"plain":                  "/about/",
		"addressPlain":           "/about/",
		"markedPlain":            about,
		"action":                 "/about/",
		"submitted":              "/about/",
		"addressSubmitted":       "/about/",
		"sentAfter":              "1",
		"backAfterSubmit":        "/",
		"addressBackAfterSubmit": "/",
		"markedBackAfterSubmit":  []any{"home"},
		"errors":                 []any{},
	})
	compareSlash(t, slashRun(t, srv.URL+"/%61bout"), map[string]any{"ready": true, "address": "/about/", "marked": about})
	mu.Lock()
	defer mu.Unlock()
	if !slices.Contains(targets, "/%61bout") {
		t.Errorf("Chrome never sent /%%61bout, so the 307 was not met: %q", targets)
	}
}

// slashWhere is the script of every page but / loaded as a document: it
// writes where the page ended and which links are current.
const slashWhere = `const ready = await globalThis.e2eReady();
const marked = Array.from(document.querySelectorAll("nav a[aria-current=page]"), (a) => a.id).sort();
const pre = document.createElement("pre");
pre.id = "e2e";
pre.textContent = JSON.stringify({ ready, address: location.pathname, marked });
document.body.append(pre);
`

// slashServer serves the tree with the test scripts: the recorder in the
// head of every page, so the heads of the pages agree, and, on a page
// loaded as a document, the driver on / and slashWhere elsewhere.
func slashServer() http.Handler {
	app := Handler()
	script := func(body string) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
			w.Write([]byte(body))
		}
	}
	mux := http.NewServeMux()
	mux.Handle("/e2e/recorder.js", script(recorder))
	mux.Handle("/e2e/slash.js", script(slashDriver))
	mux.Handle("/e2e/where.js", script(slashWhere))
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		page := httptest.NewRecorder()
		app.ServeHTTP(page, r)
		body := page.Body.String()
		if strings.HasPrefix(page.Header().Get("Content-Type"), "text/html") {
			body = strings.Replace(body, "<head>", `<head><script src="/e2e/recorder.js"></script>`, 1)
			driver := "/e2e/where.js"
			if r.URL.Path == "/" {
				driver = "/e2e/slash.js"
			}
			if r.Header.Get("X-Templstack-Navigate") == "" {
				body = strings.Replace(body, "</body>", `<script type="module" src="`+driver+`"></script></body>`, 1)
			}
		}
		maps.Copy(w.Header(), page.Header())
		w.WriteHeader(page.Code)
		w.Write([]byte(body))
	})
	return mux
}

// slashRun loads url in headless Chrome and returns what the page's script
// wrote. A load that wrote no result is repeated once: when the machine is
// under heavy load Chrome's virtual time budget can end before the script
// runs. The server keeps no state, so the repeat starts from the same page. A
// load that wrote a result is never repeated.
func slashRun(t *testing.T, url string) map[string]any {
	t.Helper()
	dom := slashDump(t, url)
	found := result.FindSubmatch(dom)
	if found == nil {
		t.Logf("the first run wrote no result and was repeated")
		dom = slashDump(t, url)
		found = result.FindSubmatch(dom)
	}
	if found == nil {
		t.Fatalf("the driver wrote no result after two runs; when the machine is under heavy load Chrome's virtual time budget can end before the drivers run; the page was:\n%s", dom)
	}
	var seen map[string]any
	if err := json.Unmarshal([]byte(html.UnescapeString(string(found[1]))), &seen); err != nil {
		t.Fatal(err)
	}
	return seen
}

// slashDump loads url in headless Chrome and returns the document once it
// settled.
func slashDump(t *testing.T, url string) []byte {
	t.Helper()
	// Each load counts the note's submissions from zero: the count is the
	// package's, and an earlier run or a repeated load would add to it.
	sent.Store(0)
	// The profile stays inside the repository; nothing is written elsewhere.
	profile, err := os.MkdirTemp("../../testdata", "tmp")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(profile)
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	command := exec.CommandContext(ctx, chrome(t),
		"--headless=new", "--disable-gpu", "--no-first-run", "--disable-extensions", "--mute-audio",
		"--disable-dev-shm-usage", "--no-sandbox", "--user-data-dir="+profile, "--window-size=800,600",
		virtualTimeBudget, "--dump-dom", url)
	var stderr bytes.Buffer
	command.Stderr = &stderr
	dom, err := command.Output()
	if err != nil {
		t.Fatalf("chrome: %v\n%s", err, stderr.String())
	}
	return dom
}

// compareSlash reports every key of want that seen does not hold as wanted,
// and a failure of the driver.
func compareSlash(t *testing.T, seen, want map[string]any) {
	t.Helper()
	for key, value := range want {
		if !reflect.DeepEqual(seen[key], value) {
			t.Errorf("%s: saw %#v, want %#v", key, seen[key], value)
		}
	}
	if seen["failure"] != nil {
		t.Errorf("the driver failed: %v", seen["failure"])
	}
}

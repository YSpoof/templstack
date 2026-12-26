//go:build e2e

package e2e_test

import (
	"encoding/json/v2"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/yspoof/templstack/ui"
)

// navLimitRecorder keeps the console's errors and warnings in sessionStorage,
// which the document load after the limit keeps: the page that logged them is
// gone by then.
const navLimitRecorder = `globalThis.e2eLog = (line) => sessionStorage.setItem("e2eLog", JSON.stringify([...JSON.parse(sessionStorage.getItem("e2eLog") ?? "[]"), line]));
for (const level of ["error", "warn"]) {
  const original = console[level];
  console[level] = (...args) => { e2eLog(level + ": " + args.map(String).join(" ")); original(...args); };
}
addEventListener("error", (e) => e2eLog("uncaught: " + (e.message || e.target.src || e.target.localName)), true);
addEventListener("unhandledrejection", (e) => e2eLog("rejection: " + e.reason));
addEventListener("pageshow", (e) => e2eLog("pageshow " + location.pathname + " persisted=" + e.persisted));
`

// navLimitPage is the page at path: a link to each page.
func navLimitPage(hide bool, path string) string {
	head := ""
	if hide {
		head = `<script src="/e2e/hide.js"></script>`
	}
	return `<!DOCTYPE html><html lang="en"><head>` + head + `<meta charset="utf-8">` +
		`<script src="/e2e/navLimitRecorder.js"></script>` +
		`<script type="module" src="` + ui.AssetsPath + `runtime.js" data-templstack-token="` + navToken + `" data-templstack-build="` + navBuild + `" data-templstack-head="navhead1"></script>` +
		`<title>Limit</title></head><body><p id="shown">` + path + `</p>` +
		`<a id="toA" href="/a">A</a> <a id="toB" href="/b">B</a></body></html>`
}

// navLimitHeld is what the server saw of the requests for /b.
type navLimitHeld struct {
	mu        sync.Mutex
	fetches   int // by the runtime (Sec-Fetch-Dest empty), held
	cancelled int // of those, ended by the client
	documents int // by the browser's document load, answered
}

func (h *navLimitHeld) snapshot() (fetches, cancelled, documents int) {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.fetches, h.cancelled, h.documents
}

// navLimitProbe evaluates expression in the document on screen, as a string;
// ok is false while a document is being replaced under the question.
func navLimitProbe(c *cdp, expression string) (value string, ok bool) {
	c.t.Helper()
	raw, refused := c.ask("Runtime.evaluate", map[string]any{"expression": expression, "returnByValue": true})
	if refused == replaced {
		return "", false
	}
	if refused != "" {
		c.t.Fatalf("Runtime.evaluate: %s", refused)
	}
	var result struct {
		Result struct {
			Value string `json:"value"`
		} `json:"result"`
	}
	if err := json.Unmarshal(raw, &result); err != nil {
		c.t.Fatal(err)
	}
	return result.Result.Value, true
}

// navLimitUntil polls check every 250 ms until it holds or limit passed.
func navLimitUntil(limit time.Duration, check func() bool) bool {
	for start := time.Now(); time.Since(start) < limit; time.Sleep(250 * time.Millisecond) {
		if check() {
			return true
		}
	}
	return check()
}

// TestNavigationLimitLoadsDocumentInTheBrowser holds the answer of a link's
// destination for real: the runtime's fetch of /b gets no answer. Past
// prepareLimit (30 s, browser/navigatePending.js) the runtime aborts the
// fetch and loads /b as a document, which the server answers; Back returns
// to /a. Under both drivers. Real time, over the DevTools Protocol.
func TestNavigationLimitLoadsDocumentInTheBrowser(t *testing.T) {
	for _, driver := range []string{"api", "history"} {
		t.Run(driver, func(t *testing.T) {
			t.Parallel() // each waits 30 s, with a server and a browser of its own
			held := &navLimitHeld{}
			finish := make(chan struct{})
			mux := http.NewServeMux()
			script := func(body string) http.HandlerFunc {
				return func(w http.ResponseWriter, r *http.Request) {
					w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
					w.Write([]byte(body))
				}
			}
			mux.Handle(ui.AssetsPath, ui.Assets())
			mux.Handle(ui.AssetsPath+"pages.js", script(`export default ["/a", "/b"];`))
			mux.Handle("/e2e/navLimitRecorder.js", script(navLimitRecorder))
			mux.Handle("/e2e/hide.js", script(hideNavigationAPI))
			for _, path := range []string{"/a", "/b"} {
				mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
					if path == "/b" {
						if r.Header.Get("Sec-Fetch-Dest") != "document" {
							held.mu.Lock()
							held.fetches++
							held.mu.Unlock()
							select {
							case <-r.Context().Done():
								held.mu.Lock()
								held.cancelled++
								held.mu.Unlock()
							case <-finish:
							}
							return
						}
						held.mu.Lock()
						held.documents++
						held.mu.Unlock()
					}
					w.Header().Set("Content-Type", "text/html; charset=utf-8")
					w.Header().Set("X-Templstack-Page", navBuild)
					w.Write([]byte(navLimitPage(driver == "history", path)))
				})
			}
			srv := httptest.NewServer(mux)
			defer srv.Close()
			defer close(finish) // before srv.Close, which waits for the handlers

			c, stop := openPage(t, srv.URL+"/a")
			defer stop()
			time.Sleep(500 * time.Millisecond) // the page list
			c.evaluate(`(() => { window.e2eMarker = "a"; sessionStorage.removeItem("e2eLog"); return 1; })()`)
			var at struct{ X, Y float64 }
			if err := json.Unmarshal([]byte(c.evaluate(`(() => { const r = document.querySelector("#toB").getBoundingClientRect(); return { X: r.x + r.width / 2, Y: r.y + r.height / 2 }; })()`)), &at); err != nil {
				t.Fatal(err)
			}
			start := time.Now()
			for _, kind := range []string{"mousePressed", "mouseReleased"} {
				c.call("Input.dispatchMouseEvent", map[string]any{"type": kind, "x": at.X, "y": at.Y, "button": "left", "clickCount": 1})
			}

			// Before the limit: the fetch is held, the page stays, pending.
			if !navLimitUntil(5*time.Second, func() bool { f, _, _ := held.snapshot(); return f >= 1 }) {
				t.Fatal("the runtime's fetch of /b never reached the server")
			}
			time.Sleep(time.Second)
			before := navLimitState(c, "after the click")
			if before.Path != "/a" || before.Marker != "a" || !before.Pending || len(before.Log) != 0 {
				t.Errorf("1 s after the click: %+v, want /a, its marker, the pending mark and no log", before)
			}

			// After the limit: /b loads as a document.
			loaded := navLimitUntil(40*time.Second, func() bool {
				name, ok := navLimitProbe(c, `performance.getEntriesByType("navigation")[0]?.name ?? ""`)
				return ok && strings.HasSuffix(name, "/b") && c.ready()
			})
			if !loaded {
				t.Fatal("no document load of /b within 40 s")
			}
			if elapsed := time.Since(start); elapsed < 29*time.Second {
				t.Errorf("/b loaded as a document after %v, before the limit", elapsed)
			}
			navLimitUntil(5*time.Second, func() bool { _, cancelled, _ := held.snapshot(); return cancelled >= 1 })
			after := navLimitState(c, "after the limit")
			if after.Path != "/b" || after.Marker != "" || after.Document != "/b" {
				t.Errorf("after the limit: %+v, want /b loaded as a document (no marker)", after)
			}
			// The only console entry is the runtime's own line for the lapse.
			lapse := "warn: templstack: loading the page instead Error: " + srv.URL + "/b was not ready within 30000 ms"
			if want := []string{lapse, "pageshow /b persisted=false"}; !slices.Equal(after.Log, want) {
				t.Errorf("console %q, want %q", after.Log, want)
			}
			if fetches, cancelled, documents := held.snapshot(); fetches != 1 || cancelled != 1 || documents != 1 {
				t.Errorf("/b: %d fetches held, %d of them cancelled, %d document requests; want 1, 1, 1", fetches, cancelled, documents)
			}

			// Back: /a returns from the back-forward cache, marker and all.
			c.evaluate(`(() => { history.back(); return 1; })()`)
			navLimitUntil(10*time.Second, func() bool {
				path, ok := navLimitProbe(c, `location.pathname`)
				return ok && path == "/a"
			})
			navLimitUntil(10*time.Second, c.ready)
			back := navLimitState(c, "after Back")
			if back.Path != "/a" || back.Marker != "a" || back.Document != "/a" {
				t.Errorf("after Back: %+v, want /a from the back-forward cache (its marker)", back)
			}
			if want := []string{lapse, "pageshow /b persisted=false", "pageshow /a persisted=true"}; !slices.Equal(back.Log, want) {
				t.Errorf("console after Back %q, want %q", back.Log, want)
			}
		})
	}
}

// navLimitSeen is what a document shows of itself.
type navLimitSeen struct {
	Path     string
	Marker   string // window.e2eMarker, "" when gone
	Pending  bool   // the pending mark
	Document string // the address of the document's own request
	Log      []string
}

func navLimitState(c *cdp, when string) navLimitSeen {
	c.t.Helper()
	var seen navLimitSeen
	raw, ok := navLimitProbe(c, `JSON.stringify({
  Path: location.pathname, Marker: window.e2eMarker ?? "", Pending: document.documentElement.hasAttribute("data-templstack-pending"),
  Document: new URL(performance.getEntriesByType("navigation")[0].name).pathname, Log: JSON.parse(sessionStorage.getItem("e2eLog") ?? "[]"),
})`)
	if !ok {
		c.t.Fatalf("%s: the document was replaced under the question", when)
	}
	if err := json.Unmarshal([]byte(raw), &seen); err != nil {
		c.t.Fatal(err)
	}
	return seen
}

//go:build e2e

package e2e_test

import (
	"encoding/json/v2"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strconv"
	"sync"
	"testing"

	"github.com/yspoof/templstack/ui"
)

// pendingBackPage is the page at path: what it shows, a link to each page.
func pendingBackPage(hide bool, path string) string {
	head := ""
	if hide {
		head = `<script src="/e2e/hide.js"></script>`
	}
	return `<!DOCTYPE html><html lang="en"><head>` + head + `<meta charset="utf-8">` +
		`<script src="/e2e/recorder.js"></script>` +
		`<script type="module" src="` + ui.AssetsPath + `runtime.js" data-templstack-token="` + navToken + `" data-templstack-build="` + navBuild + `" data-templstack-head="navhead1"></script>` +
		`<title>Pending back</title></head><body>` +
		`<p id="shown">` + path + `</p><a id="toA" href="/a">A</a> <a id="toB" href="/b">B</a></body></html>`
}

// pendingBackScript acts as the visitor on /a: a link to /b, then back to
// /a, whose answer the server holds; while it is held, a click on the link
// to /a. It returns what it saw, and opens the gate at the end.
const pendingBackScript = `(async () => {
  const wait = (ms) => {
    const { promise, resolve } = Promise.withResolvers();
    setTimeout(resolve, ms);
    return promise;
  };
  const text = () => document.querySelector("#shown").textContent;
  const until = async (check) => {
    for (let i = 0; i < 500 && !(await check()); i++) await wait(10);
    return check();
  };
  const seen = {};
  const swaps = [];
  document.addEventListener("templstack:navigate", (event) => swaps.push(new URL(event.detail.url).pathname));
  document.querySelector("#toB").click();
  seen.atB = await until(() => text() === "/b");
  history.back();
  // The back's request for /a has reached the server, which holds it.
  seen.held = await until(async () => (await (await fetch("/e2e/heldA")).text()) === "true");
  seen.pending = location.pathname === "/a" && text() === "/b";
  document.querySelector("#toA").click();
  seen.shown = (await until(() => text() === "/a")) && text();
  seen.address = location.pathname;
  seen.swaps = swaps;
  if (window.navigation) {
    seen.entries = navigation.entries().map((entry) => new URL(entry.url).pathname);
    seen.index = navigation.currentEntry.index;
  }
  await fetch("/e2e/release");
  seen.consoleErrors = globalThis.e2eErrors;
  return seen;
})()`

// TestLinkDuringPendingBackInTheBrowser: [/a, /b] with /b on screen, back to
// /a, whose answer the server holds; a link to /a clicked meanwhile adds an
// entry after the entry the back reached, under both drivers: the body shows
// /a, and under the Navigation API the entries are /a, /a with the last
// current (the browser alone would replace /a's entry, /b staying forward).
func TestLinkDuringPendingBackInTheBrowser(t *testing.T) {
	for _, driver := range []string{"api", "history"} {
		t.Run(driver, func(t *testing.T) {
			held := newGate()
			var mu sync.Mutex
			requestsA := 0
			mux := http.NewServeMux()
			script := func(body string) http.HandlerFunc {
				return func(w http.ResponseWriter, r *http.Request) {
					w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
					w.Write([]byte(body))
				}
			}
			mux.Handle(ui.AssetsPath, ui.Assets())
			mux.Handle(ui.AssetsPath+"pages.js", script(`export default ["/a", "/b"];`))
			mux.Handle("/e2e/recorder.js", script(recorder))
			mux.Handle("/e2e/hide.js", script(hideNavigationAPI))
			mux.HandleFunc("/e2e/release", held.release)
			mux.HandleFunc("/e2e/heldA", func(w http.ResponseWriter, r *http.Request) {
				mu.Lock()
				defer mu.Unlock()
				w.Write([]byte(strconv.FormatBool(requestsA >= 2)))
			})
			for _, path := range []string{"/a", "/b"} {
				mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
					if path == "/a" {
						mu.Lock()
						requestsA++
						n := requestsA
						mu.Unlock()
						// The document load answers; the back's request is held.
						if n == 2 {
							held.wait()
						}
					}
					w.Header().Set("Content-Type", "text/html; charset=utf-8")
					w.Header().Set("X-Templstack-Page", navBuild)
					w.Write([]byte(pendingBackPage(driver == "history", path)))
				})
			}
			srv := httptest.NewServer(mux)
			defer srv.Close()
			c, stop := openPage(t, srv.URL+"/a")
			defer stop()
			var seen map[string]any
			if err := json.Unmarshal([]byte(c.evaluate(pendingBackScript)), &seen); err != nil {
				t.Fatal(err)
			}
			want := map[string]any{
				"atB": true, "held": true, "pending": true,
				"shown": "/a", "address": "/a", "swaps": []any{"/b", "/a"},
				"consoleErrors": []any{},
			}
			if driver == "api" {
				want["entries"] = []any{"/a", "/a"}
				want["index"] = 1.0
			}
			if !reflect.DeepEqual(seen, want) {
				t.Errorf("saw %v, want %v", seen, want)
			}
			if held.missed.Load() {
				t.Error("the back's request was held 10 seconds: the driver did not release it")
			}
			mu.Lock()
			defer mu.Unlock()
			if requestsA != 3 {
				t.Errorf("/a was requested %d times, want 3: the document load, the back and the link", requestsA)
			}
		})
	}
}

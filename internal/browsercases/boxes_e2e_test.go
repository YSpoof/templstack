//go:build e2e

package browsercases

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/yspoof/templstack/ui"
)

// What a layout's box replaces when it writes a render key: the page region
// alone where the layout shows the key through markers, its box, its text
// and its State staying as they are, rendered by the page's view where views
// navigate, no page asked for; the body, by the server, the State starting
// again, where the layout reads the key in a statement too.
func TestLayoutBoxWritesARenderKey(t *testing.T) {
	for _, driver := range []struct{ name, before string }{{"api", ""}, {"history", `delete globalThis.NavigateEvent;`}} {
		for _, server := range []bool{true, false} {
			for _, box := range []struct{ id, swap, count, shown string }{{"word", "page", "1", "ab|"}, {"plain", "body", "0", "|ab"}} {
				name := driver.name + map[bool]string{true: "Server", false: "View"}[server] + strings.ToUpper(box.id[:1]) + box.id[1:]
				t.Run(name, func(t *testing.T) {
					ui.ServerNavigation(server)
					t.Cleanup(func() { ui.ServerNavigation(true) })
					var pages, views atomic.Int64
					srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
						if r.URL.Path == "/boxes" && r.Header.Get("X-Templstack-Navigate") == "1" {
							if r.Method == http.MethodPost {
								views.Add(1)
							} else {
								pages.Add(1)
							}
						}
						Handler().ServeHTTP(w, r)
					}))
					t.Cleanup(srv.Close)
					c := openPageWith(t, srv.URL+"/", driver.before)
					// Twice there: the second time by the view, once loaded.
					for range 2 {
						c.click(`#toBoxes`)
						c.waitFor(`document.querySelector("#shown") !== null`)
						time.Sleep(400 * time.Millisecond)
						c.click(`#toHome`)
						c.waitFor(`document.querySelector("#cheer") !== null`)
						time.Sleep(200 * time.Millisecond)
					}
					c.click(`#toBoxes`)
					c.waitFor(`document.querySelector("#shown") !== null`)
					c.click("#count")
					c.waitFor(`document.querySelector("#count").textContent === "1"`)
					c.evaluate(`(() => {
						document.querySelector("#` + box.id + `").e2eMark = "kept";
						document.addEventListener("templstack:navigate", (e) => { globalThis.navigatedAs = [e.detail.render, e.detail.swap].join(); });
					})()`)
					pages.Store(0)
					views.Store(0)
					c.click("#" + box.id)
					c.typeKeys("ab")
					c.waitFor(`document.querySelector("#shown").textContent === "` + box.shown + `"`)
					time.Sleep(300 * time.Millisecond)
					render, mark := "server", ""
					if box.swap == "page" {
						mark = "kept"
						if !server {
							render = "browser"
						}
					}
					c.expect("the render", `navigatedAs`, render+","+box.swap)
					c.expect("the layout", `(() => { const box = document.querySelector("#`+box.id+`"); return [box.e2eMark ?? "", box.value, box.selectionStart, document.activeElement === box, document.querySelector("#count").textContent, document.querySelector("#layoutWord").textContent + "|" + document.querySelector("#layoutPlain").textContent].join(" "); })()`,
						strings.Join([]string{mark, "ab", "2", "true", box.count, box.shown}, " "))
					if p, v := pages.Load(), views.Load(); server && (p == 0 || v != 0) || !server && (v == 0 || p != 0) {
						t.Errorf("%d pages and %d page data requests for the renders", p, v)
					}
					c.noErrors()
				})
			}
		}
	}
}

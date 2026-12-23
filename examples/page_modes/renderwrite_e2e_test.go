//go:build e2e

package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/yspoof/templstack/ui"
)

// slowServer serves the example, answering each request that renders the
// report page again after delay, or with a failure while fail is set, and
// counts them: pages the pages asked for, views the page data requests of
// its view, documents the document loads.
type slowServer struct {
	*httptest.Server
	delay                   time.Duration
	fail                    atomic.Bool
	pages, views, documents atomic.Int64
}

func newSlowServer(t *testing.T, server bool, delay time.Duration) *slowServer {
	t.Helper()
	ui.ServerNavigation(server)
	t.Cleanup(func() { ui.ServerNavigation(true) })
	s := &slowServer{delay: delay}
	s.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/report" {
			switch {
			case r.Header.Get("X-Templstack-Navigate") != "1":
				s.documents.Add(1)
			case s.fail.Load():
				http.Error(w, "failed", http.StatusInternalServerError)
				return
			case r.Method == http.MethodPost:
				s.views.Add(1)
				time.Sleep(s.delay)
			default:
				s.pages.Add(1)
				time.Sleep(s.delay)
			}
		}
		Handler().ServeHTTP(w, r)
	}))
	t.Cleanup(s.Close)
	return s
}

// noNavigationAPI hides the Navigation API, so the page gets the History
// driver.
const noNavigationAPI = `delete globalThis.NavigateEvent;`

// typeKeys types text into the focused element with real key events, the
// next one 80 ms after the last.
func (c *cdp) typeKeys(text string) {
	c.t.Helper()
	for _, r := range text {
		key := string(r)
		c.call("Input.dispatchKeyEvent", map[string]any{"type": "keyDown", "key": key, "text": key})
		c.call("Input.dispatchKeyEvent", map[string]any{"type": "keyUp", "key": key})
		time.Sleep(80 * time.Millisecond)
	}
}

// boxState is what a box shows: its text, its caret, whether it has the
// focus, then the page's title, list and counter, the address, and the
// entries of the history.
func (c *cdp) boxState(selector string) string {
	c.t.Helper()
	return c.evaluate(`(() => { const box = document.querySelector(` + quote(selector) + `); return [box.value, box.selectionStart, box.selectionEnd, document.activeElement === box, document.title, [...document.querySelectorAll("#found li")].map((li) => li.textContent).join(","), document.querySelector("#count").textContent, location.search, history.length].join("|"); })()`)
}

// Typing into a box bound to a render key renders the page again, the page
// region alone, by the page's view where it navigates, which asks for no
// page, the counter kept: the page's own box, a new element after each
// render; and the layout's, which the layout shows through its marker alone,
// so its frame stays the same (docs/layouts.md, "The rule") and the box is
// the one the visitor typed into. The keys come 80 ms apart, with a pause that
// writes the address and a server that answers the render after more keys
// were typed: no character is lost or moved, the caret stays, and the page
// ends rendered for the whole text, in one history entry. Under both
// drivers.
func TestTypingRendersTheReportAgain(t *testing.T) {
	for _, driver := range []struct{ name, before string }{{"api", ""}, {"history", noNavigationAPI}} {
		for _, server := range []bool{true, false} {
			for _, box := range []string{"#filter", "#own"} {
				// Who renders the page, the box's key, and the mark its
				// element has after the renders.
				render, key, mark := "server", "own", ""
				if !server {
					render = "browser"
				}
				if box == "#filter" {
					key, mark = "q", "kept"
				}
				name := driver.name + map[bool]string{true: "Server", false: "View"}[server] + strings.TrimPrefix(box, "#")
				t.Run(name, func(t *testing.T) {
					srv := newSlowServer(t, server, 250*time.Millisecond)
					c := openPageWith(t, srv.URL+"/about", driver.before)
					if got := c.evaluate(`typeof globalThis.NavigateEvent`); (got == `"undefined"`) != (driver.before != "") {
						t.Fatalf("NavigateEvent: %s", got)
					}
					c.evaluate(`document.addEventListener("templstack:navigate", (e) => { globalThis.navigated = (globalThis.navigated ?? 0) + 1; globalThis.navigatedAs = [e.detail.driver, e.detail.render, e.detail.swap, String(e.detail.refresh)].join(); })`)
					// Twice there: the second time by the view, once loaded.
					for range 2 {
						c.click(`#toAbout`)
						c.waitFor(`document.title === "About · Page modes"`)
						c.click(`#toReport`)
						c.waitFor(`document.title.startsWith("Report")`)
						c.sleep(400 * time.Millisecond)
					}
					c.click(`#count`)
					c.waitFor(`document.querySelector("#count").textContent === "1"`)
					entries := c.evaluate(`history.length`)
					srv.pages.Store(0)
					srv.views.Store(0)
					documents := srv.documents.Load()
					c.evaluate(`globalThis.navigated = 0`)
					c.evaluate(`document.querySelector(` + quote(box) + `).e2eMark = "kept"`)
					c.click(box)
					c.typeKeys("ap")
					time.Sleep(330 * time.Millisecond) // the address is written; the answer is on its way
					c.typeKeys("ri")
					time.Sleep(1200 * time.Millisecond)
					c.typeKeys("co")
					time.Sleep(330 * time.Millisecond)
					c.typeKeys("t")
					c.waitFor(`document.title === "Report apricot · Page modes"`)
					c.sleep(1500 * time.Millisecond)
					want := `"apricot|7|7|true|Report apricot · Page modes|apricot|1|?` + key + `=apricot|` + entries + `"`
					if got := c.boxState(box); got != want {
						t.Errorf("after typing: %s, want %s", got, want)
					}
					// The caret in the middle: typed there, it stays there.
					c.evaluate(`document.querySelector(` + quote(box) + `).setSelectionRange(1, 1)`)
					c.typeKeys("x")
					c.waitFor(`document.title === "Report axpricot · Page modes"`)
					c.sleep(300 * time.Millisecond)
					want = `"axpricot|2|2|true|Report axpricot · Page modes||1|?` + key + `=axpricot|` + entries + `"`
					if got := c.boxState(box); got != want {
						t.Errorf("after typing in the middle: %s, want %s", got, want)
					}
					how := strings.Join([]string{driver.name, render, "page", "true"}, ",")
					if got := c.evaluate(`navigatedAs`); got != quote(how) {
						t.Errorf("the last render: %s, want %q", got, how)
					}
					if got := c.evaluate(`document.querySelector(` + quote(box) + `).e2eMark ?? ""`); got != quote(mark) {
						t.Errorf("the box's mark after the renders: %s, want %q", got, mark)
					}
					pages, views := srv.pages.Load(), srv.views.Load()
					if asked, other := pages, views; server && (asked < 2 || asked > 6 || other != 0) || !server && (other < 2 || other > 6 || asked != 0) {
						t.Errorf("%d pages and %d page data requests for the renders", pages, views)
					}
					if got := srv.documents.Load(); got != documents {
						t.Errorf("%d documents loaded", got-documents)
					}
					// One entry: Back leaves the page.
					c.evaluate(`history.back()`)
					c.waitFor(`document.title === "About · Page modes" && location.pathname === "/about"`)
					c.noErrors()
				})
			}
		}
	}
}

// A render that fails loads the written address as a document.
func TestFailedRenderLoadsTheAddress(t *testing.T) {
	for _, driver := range []struct{ name, before string }{{"api", ""}, {"history", noNavigationAPI}} {
		t.Run(driver.name, func(t *testing.T) {
			srv := newSlowServer(t, true, 0)
			c := openPageWith(t, srv.URL+"/report", driver.before)
			c.evaluate(`globalThis.e2eMark = "kept"`)
			documents := srv.documents.Load()
			srv.fail.Store(true)
			c.click(`#filter`)
			c.typeKeys("ch")
			c.waitFor(`globalThis.e2eMark === undefined && document.title === "Report ch · Page modes" && document.documentElement.dataset.templstack === "ready"`)
			if got := c.evaluate(`[location.search, document.querySelector("#filter").value, document.querySelector("#found").textContent].join("|")`); got != `"?q=ch|ch|cherrypeach"` {
				t.Errorf("the document: %s", got)
			}
			if got := srv.documents.Load() - documents; got != 1 {
				t.Errorf("%d documents loaded, want 1", got)
			}
			c.noErrors()
		})
	}
}

// A number field tells no caret: the new render's field, which stands for
// the focused one, gets it at the end of its value, where the next key goes
// (browser/carryView.js).
func TestCaretOfAReplacedNumberField(t *testing.T) {
	srv := newSlowServer(t, true, 0)
	c := openPage(t, srv.URL+"/about")
	c.evaluate(`(async () => {
		const { noteView, restoreView } = await import(new URL("carryView.js", document.querySelector('script[src*="runtime"]').src));
		const field = '<input id="number" type="number" value="12">';
		document.body.insertAdjacentHTML("beforeend", field);
		document.querySelector("#number").focus();
		const note = noteView(document, { writing: new Set() });
		document.querySelector("#number").outerHTML = field;
		restoreView(document, note);
	})()`)
	c.typeKeys("3")
	if got := c.evaluate(`document.querySelector("#number").value`); got != `"123"` {
		t.Errorf("the field holds %s, want 123", got)
	}
}

//go:build e2e

package main

import (
	"encoding/json/v2"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
	"time"
)

// tabsServer serves the example and, at /away, a document without the
// runtime, which a tab goes to and comes back from.
func tabsServer(t *testing.T) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()
	mux.Handle("/", Handler())
	mux.HandleFunc("/away", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, `<!DOCTYPE html><html lang="en"><head><meta charset="utf-8"><title>Away</title><link rel="icon" href="data:,"></head><body>Away</body></html>`)
	})
	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)
	return server
}

// showsNote is the condition that the page shows note, in the text and in
// the field.
func showsNote(note string) string {
	return `document.querySelector(".note").textContent === ` + quote(note) + ` && document.querySelector(".noteInput").value === ` + quote(note)
}

// write types note into the field, in place of what it holds.
func (w *tab) write(note string) {
	w.t.Helper()
	w.front()
	w.click(".noteInput")
	w.evaluate(`document.querySelector(".noteInput").select()`)
	w.call("Input.insertText", map[string]any{"text": note})
	w.waitFor(showsNote(note))
}

// leave loads /away in the tab, a document of its own, so that the page left
// may go to the back-forward cache. The page keeps a mark and records its
// pageshow events: only the same document given back still has them.
func (w *tab) leave() {
	w.t.Helper()
	w.evaluate(`(() => {
		window.e2eMark = "kept";
		window.e2ePageshow = [];
		addEventListener("pageshow", (e) => window.e2ePageshow.push(e.persisted));
	})()`)
	w.call("Page.navigate", map[string]any{"url": w.evaluateString(`location.origin`) + "/away"})
	w.waitFor(`location.pathname === "/away" && document.readyState === "complete"`)
}

// restore goes back to /tabs and fails the test unless the back-forward
// cache gave the document back.
func (w *tab) restore() {
	w.t.Helper()
	w.evaluate(`setTimeout(() => history.back()) > 0`)
	w.waitFor(`location.pathname === "/tabs" && document.documentElement.dataset.templstack === "ready"`)
	w.waitFor(`window.e2ePageshow === undefined || window.e2ePageshow.length > 0`)
	got := w.evaluate(`[window.e2eMark ?? "", window.e2ePageshow ?? null, performance.getEntriesByType("navigation")[0]?.notRestoredReasons ?? null]`)
	w.t.Logf("back: mark, persisted, notRestoredReasons: %s", got)
	if want := `["kept",[true],null]`; got != want {
		w.t.Fatalf("the page did not come from the back-forward cache: %s, want %s", got, want)
	}
}

// evaluateString is evaluate for a string's own text.
func (w *tab) evaluateString(expression string) string {
	w.t.Helper()
	var text string
	if err := json.Unmarshal([]byte(w.evaluate(expression)), &text); err != nil {
		w.t.Fatal(err)
	}
	return text
}

// TestBroadcastInTheBrowser drives the note the tabs share: a set in one tab
// shows in the other, which nobody touches; a tab opened later, a navigation
// in place, a reload and a page the back-forward cache gives back show the
// tabs' value, not the initial one.
func TestBroadcastInTheBrowser(t *testing.T) {
	server := tabsServer(t)
	b := startChrome(t)
	one := b.open(server.URL+"/tabs", true)
	two := b.open(server.URL+"/tabs", true)
	one.waitFor(showsNote("Hello"))
	two.waitFor(showsNote("Hello"))

	one.write("from one")
	two.waitFor(showsNote("from one"))
	two.write("from two")
	one.waitFor(showsNote("from two"))
	two.click(".clear")
	one.waitFor(showsNote(""))
	one.write("<b>&amp; é")
	two.waitFor(showsNote("<b>&amp; é"))
	one.expect(`[localStorage.length, Object.keys(sessionStorage).filter((key) => key.includes("note")).length]`, `[0,0]`)

	// A tab opened later asks the open ones.
	three := b.open(server.URL+"/tabs", true)
	three.waitFor(showsNote("<b>&amp; é"))
	three.write("from three")
	one.waitFor(showsNote("from three"))
	two.waitFor(showsNote("from three"))
	three.close()

	// A navigation in place and back, in the same document; what another tab
	// sets while the page is not shown shows too.
	one.front()
	one.evaluate(`window.e2eMark = "in place"`)
	one.click(`nav a[href="/favorites"]`)
	one.waitFor(`location.pathname === "/favorites" && document.querySelector(".pagePlaying")`)
	one.click(`nav a[href="/tabs"]`)
	one.waitFor(showsNote("from three"))
	one.click(`nav a[href="/favorites"]`)
	one.waitFor(`location.pathname === "/favorites" && document.querySelector(".pagePlaying")`)
	two.write("while away")
	one.front()
	one.click(`nav a[href="/tabs"]`)
	one.waitFor(showsNote("while away"))
	one.expect(`window.e2eMark`, `"in place"`)

	// A reload starts from the server's initial and asks the other tab.
	one.call("Page.reload", map[string]any{})
	one.waitFor(`window.e2eMark === undefined && document.documentElement.dataset.templstack === "ready"`)
	one.waitFor(showsNote("while away"))

	// The page goes to the back-forward cache, and the other tab sends there
	// meanwhile: Chrome caches a page with an open channel, but drops it at the
	// first message, so a page given back had closed its channel. It shows
	// what it missed, and hears the other tab again.
	one.leave()
	two.write("while cached")
	one.restore()
	one.waitFor(showsNote("while cached"))
	two.write("after the cache")
	one.waitFor(showsNote("after the cache"))
	one.write("back to two")
	two.waitFor(showsNote("back to two"))
}

// leading returns what each tab of tabs shows of the lead: true for the text
// and the part of the leading tab, false for neither. A tab that shows one
// without the other fails the test.
func leading(t *testing.T, tabs ...*tab) []bool {
	t.Helper()
	out := make([]bool, len(tabs))
	for i, w := range tabs {
		switch got := w.evaluateString(`document.querySelector(".lead").textContent + "|" + (document.querySelector(".work")?.textContent ?? "")`); got {
		case "This tab leads|Only this tab does the work of all.":
			out[i] = true
		case "Another tab leads|":
		default:
			t.Fatalf("tab %d shows %q", i, got)
		}
	}
	return out
}

// waitLeading waits until tabs show want, and then watches them for half a
// second: a second leader would come late.
func waitLeading(t *testing.T, want []bool, tabs ...*tab) {
	t.Helper()
	var got []bool
	for start := time.Now(); !slices.Equal(got, want); time.Sleep(25 * time.Millisecond) {
		if got = leading(t, tabs...); time.Since(start) > 10*time.Second {
			t.Fatalf("after 10 s the tabs that lead are %v, want %v", got, want)
		}
	}
	for start := time.Now(); time.Since(start) < 500*time.Millisecond; time.Sleep(50 * time.Millisecond) {
		if got = leading(t, tabs...); !slices.Equal(got, want) {
			t.Fatalf("the tabs that lead changed to %v, want %v", got, want)
		}
	}
}

// TestLeaderInTheBrowser: of the open tabs exactly one leads, the first to
// ask; when it closes the next one does; a tab in the back-forward cache
// gives the lead up, and does not lead beside another when it is given back.
func TestLeaderInTheBrowser(t *testing.T) {
	server := tabsServer(t)
	b := startChrome(t)
	one := b.open(server.URL+"/tabs", true)
	t.Logf("%s: secure context, navigator.locks: %s", server.URL, one.evaluate(`[isSecureContext, typeof navigator.locks?.request]`))
	waitLeading(t, []bool{true}, one)
	two := b.open(server.URL+"/tabs", true)
	waitLeading(t, []bool{true, false}, one, two)

	one.close()
	waitLeading(t, []bool{true}, two)
	three := b.open(server.URL+"/tabs", true)
	waitLeading(t, []bool{true, false}, two, three)

	// The leading tab goes to the back-forward cache. Chrome caches a page that
	// holds a lock too: that the other tab leads meanwhile, and that the page is
	// given back, show together that it gave the lock up.
	two.leave()
	waitLeading(t, []bool{true}, three)
	two.restore()
	waitLeading(t, []bool{false, true}, two, three)
	three.close()
	waitLeading(t, []bool{true}, two)
}

// TestLeaderWithoutLocks: where the browser has no locks, as over plain HTTP
// outside localhost, every tab leads, though the server rendered that none
// does.
func TestLeaderWithoutLocks(t *testing.T) {
	server := tabsServer(t)
	b := startChrome(t)
	var tabs []*tab
	for range 2 {
		w := b.open("about:blank", false)
		w.call("Page.addScriptToEvaluateOnNewDocument", map[string]any{"source": `Object.defineProperty(Navigator.prototype, "locks", { value: undefined })`})
		w.call("Page.navigate", map[string]any{"url": server.URL + "/tabs"})
		w.waitFor(`document.documentElement.dataset.templstack === "ready"`)
		tabs = append(tabs, w)
	}
	waitLeading(t, []bool{true, true}, tabs...)
}

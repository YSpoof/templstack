//go:build e2e

package e2e_test

import (
	"fmt"
	"net/http"
	"sync/atomic"
	"testing"
	"time"

	"github.com/yspoof/templstack/internal/testscale"
	"github.com/yspoof/templstack/ui"
	"github.com/yspoof/templstack/ui/gen"
)

// preventKey is the script key of the prevent pages' expression table.
const preventKey = "e2e9e7e0"

// preventExpressions: 0 is the picker's Enter handler, which chooses the
// option and closes the list while the list is open, and prevents that
// Enter's default only then; 1 shows an int; 2 is a window wheel handler
// that prevents and counts; 3 the same handler without the call.
const preventExpressions = `[` +
	`[(open, chosen) => (e) => { if (open.get()) { e.preventDefault(); chosen.set($.add(chosen.get(), 1n)); open.set(false); } }, ["sb", "si"]],` +
	`[(n) => n.get(), ["si"]],` +
	`[(n) => (e) => { e.preventDefault(); n.set($.add(n.get(), 1n)); }, ["si"]],` +
	`[(n) => (e) => { n.set($.add(n.get(), 1n)); }, ["si"]]` +
	`]`

const preventHead = `<!DOCTYPE html><html lang="en"><head><meta charset="utf-8"><title>Prevent</title>` +
	`<script src="/e2e/recorder.js"></script>` +
	`<script type="module" src="` + ui.AssetsPath + `runtime.js" data-templstack-token="` + pageToken + `" data-templstack-build="prevent1"></script></head><body>`

// preventCount shows the int signal 1.
const preventCount = `<span id="count"><!--ts$ ` + pageToken + ` ` + preventKey + `.1 [[1,"i","0"]]-->0<!--/ts$ ` + pageToken + `--></span>`

var preventPage = preventHead +
	`<form id="form" action="/submitted">` +
	`<input id="pick" name="pick"` + markerOf(preventKey, "0", "e", "keydown/active,keys:enter", `[[0,"b",true],[1,"i","0"]]`) + `></form>` +
	preventCount + `</body></html>`

// wheelPage is a tall page with a wheel handler of the window: with the
// call, as the generator writes it (active); without, as before.
func wheelPage(prevent bool) string {
	index, field := "3", "wheel"
	if prevent {
		index, field = "2", "wheel/active"
	}
	return preventHead + `<div` + markerOf(preventKey, index, "w", field, `[[1,"i","0"]]`) + `></div>` +
		preventCount + `<div style="height: 5000px"></div></body></html>`
}

// TestConditionalPreventInTheBrowser drives e.PreventDefault() with input
// Chrome trusts. Enter in the field of a form whose handler calls it only
// while the list is open: the first Enter chooses and does not submit, and
// closes the list; the second submits the form. A wheel turn over a page
// whose window handler calls it: the page does not scroll, which it would
// if the listener were passive, as the window's are by default; the same
// handler without the call lets it scroll.
func TestConditionalPreventInTheBrowser(t *testing.T) {
	gen.RegisterScript(preventKey, preventExpressions)
	var submits atomic.Int64
	mux := http.NewServeMux()
	mux.Handle(ui.AssetsPath, ui.Assets())
	mux.HandleFunc("/e2e/recorder.js", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
		w.Write([]byte(recorder))
	})
	mux.HandleFunc("/submitted", func(w http.ResponseWriter, r *http.Request) {
		submits.Add(1)
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write([]byte(`<!DOCTYPE html><title>Submitted</title><p id="done">` + r.URL.Query().Get("pick") + `</p>`))
	})
	page := func(body string) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Write([]byte(body))
		}
	}
	mux.HandleFunc("/{$}", page(preventPage))
	mux.HandleFunc("/wheel/prevent", page(wheelPage(true)))
	mux.HandleFunc("/wheel/plain", page(wheelPage(false)))
	srv := loggedServer(t, mux)
	defer srv.Close()

	t.Run("enter", func(t *testing.T) {
		c, stop := openPage(t, srv.URL+"/")
		defer stop()
		enter := func() {
			for _, kind := range []string{"keyDown", "keyUp"} {
				c.call("Input.dispatchKeyEvent", map[string]any{"type": kind, "key": "Enter", "code": "Enter", "text": "\r", "windowsVirtualKeyCode": 13, "nativeVirtualKeyCode": 13})
			}
		}
		c.evaluate(`document.querySelector("#pick").focus()`)
		c.call("Input.insertText", map[string]any{"text": "red"})

		enter() // the list is open: Enter chooses
		time.Sleep(300 * time.Millisecond)
		if got := c.evaluate(`[location.pathname, document.querySelector("#count").textContent, (globalThis.e2eErrors ?? []).length].join(" ")`); got != `"/ 1 0"` {
			t.Fatalf("after Enter with the list open: path, chosen, errors = %s, want \"/ 1 0\"", got)
		}
		if n := submits.Load(); n != 0 {
			t.Fatalf("Enter with the list open submitted the form %d times", n)
		}

		enter() // the list is closed: Enter submits
		for i := 0; submits.Load() == 0 && i < int(testscale.Limit(2*time.Second)/(20*time.Millisecond)); i++ {
			time.Sleep(20 * time.Millisecond)
		}
		if n := submits.Load(); n != 1 {
			t.Fatalf("Enter with the list closed submitted the form %d times, want 1", n)
		}
	})
	for _, c := range []struct {
		name, path string
		scrolled   bool
	}{{"wheelPrevent", "/wheel/prevent", false}, {"wheelPlain", "/wheel/plain", true}} {
		t.Run(c.name, func(t *testing.T) {
			page, stop := openPage(t, srv.URL+c.path)
			defer stop()
			page.call("Input.dispatchMouseEvent", map[string]any{"type": "mouseWheel", "x": 100, "y": 100, "deltaX": 0, "deltaY": 400})
			// The handler has run when the wheel turn has been handled, however
			// slow the machine; what the page did not do by then, it has 500 ms
			// more to do wrongly.
			for i := 0; i < int(testscale.Limit(10*time.Second)/(20*time.Millisecond)) && page.evaluate(`document.querySelector("#count").textContent`) != `"1"`; i++ {
				time.Sleep(20 * time.Millisecond)
			}
			for i := 0; c.scrolled && i < int(testscale.Limit(5*time.Second)/(20*time.Millisecond)) && page.evaluate(`scrollY > 0`) != "true"; i++ {
				time.Sleep(20 * time.Millisecond)
			}
			time.Sleep(500 * time.Millisecond)
			got := page.evaluate(`[scrollY > 0, document.querySelector("#count").textContent, (globalThis.e2eErrors ?? []).length].join(" ")`)
			want := fmt.Sprintf(`"%v 1 0"`, c.scrolled)
			if got != want {
				t.Errorf("after a wheel turn: scrolled, handler runs, errors = %s, want %s", got, want)
			}
		})
	}
}

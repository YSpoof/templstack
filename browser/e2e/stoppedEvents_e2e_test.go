//go:build e2e

package e2e_test

import (
	"fmt"
	"html"
	"net/http"
	"slices"
	"testing"
	"time"

	"github.com/yspoof/templstack/ui"
	"github.com/yspoof/templstack/ui/gen"
)

// The page's own capture listener on the document, there before the
// runtime's, stops an event with stopImmediatePropagation. The runtime's own
// bookkeeping hears the event all the same, on the window (browser/dom.js
// watch). Node's cases are browser/test/stoppedEvents.test.mjs.

const (
	stoppedKey   = "e2e5b0d3"
	stoppedToken = "STOPPEDTOKENSTOPPEDTOKENS2"
)

// stoppedNotes is a head script that keeps what the page notes, in order.
const stoppedNotes = `<script>
globalThis.e2ePress = { log: [], at: [] };
globalThis.e2eNote = (what) => { e2ePress.log.push(what); e2ePress.at.push(performance.now()); sessionStorage.setItem("stopped", JSON.stringify(e2ePress.log)); };
</script>`

// stopping is stoppedNotes with a script whose listener on the document notes each event
// of type, with the text the page shows for the typed one, and stops it.
func stopping(eventType string) string {
	return stoppedNotes + `<script>
document.addEventListener("` + eventType + `", (e) => { e2eNote(e.type + ":" + (document.querySelector("#text")?.textContent ?? "")); e.stopImmediatePropagation(); }, true);
</script>`
}

// TestStoppedClickOnALinkMakesTheWaitingWriteInTheBrowser: what a Lazy field
// holds back while the link is pressed is written as the click is heard, before
// the page's listener stops it and the browser follows the link, so the leave
// guard over the text is asked.
func TestStoppedClickOnALinkMakesTheWaitingWriteInTheBrowser(t *testing.T) {
	c, _ := openPressWrite(t, "outside", "lazy", stopping("click"))
	c.typeInField("typed")
	at := c.pressPoint()
	c.mouse("mousePressed", at)
	c.mouse("mouseReleased", at)
	c.until("the other document", `document.title === "outside"`)
	if got, want := c.evaluate(`[JSON.parse(sessionStorage.getItem("stopped")), sessionStorage.getItem("asked")]`), `[["click:typed"],"unload"]`; got != want {
		t.Errorf("at the click, and asked: %s, want %s", got, want)
	}
}

// TestStoppedSubmitSendsTheTypedTextInTheBrowser: a script submits a form
// while the focused Debounce field still waits; the hidden field sends what
// is typed, though the page's listener stops the submit.
func TestStoppedSubmitSendsTheTypedTextInTheBrowser(t *testing.T) {
	c, posted := openPressWrite(t, "form", slowDebounce, stopping("submit"))
	c.typeInField("typed")
	c.evaluate(`document.querySelector("form").requestSubmit()`)
	c.until("the form's answer", `document.title === "outside"`)
	posted.Lock()
	defer posted.Unlock()
	if !slices.Equal(posted.sent, []string{"typed"}) {
		t.Errorf("sent %q, want the typed text", posted.sent)
	}
}

// openStopped opens a page of content, a function of the address's q, with
// head before the runtime's script; posted holds what its form sent.
func openStopped(t *testing.T, head string, content func(q string) string) (c *cdp, posted *pressWritePosted) {
	t.Helper()
	posted = &pressWritePosted{}
	gen.RegisterScript(stoppedKey, `[
  [() => () => { e2eNote("outside"); }, []],
  [(s) => (b) => s.get() === "" ? "<form></form>" : "", ["st"]],
]`)
	mux := http.NewServeMux()
	mux.Handle(ui.AssetsPath, anyBuild(ui.Assets()))
	mux.Handle(ui.AssetsPath+"pages.js", jsScript(`export default ["/stopped"];`))
	mux.HandleFunc("GET /stopped", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("X-Templstack-Page", "stopped1")
		fmt.Fprint(w, `<!DOCTYPE html><html lang="en"><head><meta charset="utf-8"><title>Stopped</title><script>`+recorder+`</script>`+head+
			`<script type="module" src="`+ui.AssetsPath+`runtime.js" data-templstack-token="`+stoppedToken+`" data-templstack-build="stopped1" data-templstack-head="stoppedhead"></script></head><body>`+content(r.URL.Query().Get("q"))+`</body></html>`)
	})
	mux.HandleFunc("POST /posted", func(w http.ResponseWriter, r *http.Request) {
		posted.Lock()
		posted.sent = append(posted.sent, r.FormValue("sent"))
		posted.Unlock()
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, `<!DOCTYPE html><title>posted</title>`)
	})
	srv := loggedServer(t, mux)
	t.Cleanup(srv.Close)
	c, stop := openPage(t, srv.URL+"/stopped")
	t.Cleanup(stop)
	return c, posted
}

// TestStoppedPointerdownInsideIsNoClickOutsideInTheBrowser: a drag begun in
// an element with an outside handler and released elsewhere ends in a click
// outside it, which does not count, though the page stops the pointerdown. The
// press after it, outside from its start, does.
func TestStoppedPointerdownInsideIsNoClickOutsideInTheBrowser(t *testing.T) {
	c, _ := openStopped(t, stopping("pointerdown"), func(string) string {
		return `<div id="press" style="width:200px;height:60px" data-ts-` + stoppedKey + `.0="` + stoppedToken + ` e click/outside []"></div><div id="elsewhere" style="height:300px"></div>`
	})
	c.evaluate(`document.addEventListener("click", () => e2eNote("click"), true)`)
	inside := c.pressPoint()
	outside := pressPoint{inside.X, inside.Y + 150}
	c.mouse("mousePressed", inside)
	c.mouse("mouseMoved", outside)
	c.mouse("mouseReleased", outside)
	c.until("the drag's click", `e2ePress.log.filter((what) => what === "click").length === 1`)
	c.mouse("mousePressed", outside)
	c.mouse("mouseReleased", outside)
	c.until("the second click", `e2ePress.log.filter((what) => what === "click").length === 2`)
	// The outside handler listens before the note of the click does.
	if seen, want := c.pressSeen(), []string{"pointerdown:", "click", "pointerdown:", "outside", "click"}; !slices.Equal(seen.Log, want) {
		t.Errorf("saw %v, want %v", seen.Log, want)
	}
	c.noPressErrors()
}

// TestStoppedChangeOfASelectMovesInTheBrowser: a select bound to a render
// key, whose choice is made at its change: the page is rendered for it, though
// the page's listener stops the change.
func TestStoppedChangeOfASelectMovesInTheBrowser(t *testing.T) {
	c, _ := openStopped(t, stopping("change"), func(q string) string {
		options := `<option value="">none</option><option value="a">a</option>`
		if q == "a" {
			options = `<option value="">none</option><option value="a" selected>a</option>`
		}
		model := html.EscapeString(fmt.Sprintf(`%s [[0,"t",%q,["q","q","","render"]]]`, stoppedToken, q))
		return `<h1>page ` + html.EscapeString(q) + `</h1><select id="press" data-ts-model="` + model + `">` + options + `</select>`
	})
	c.evaluate(`document.querySelector("#press").focus()`)
	for _, kind := range []string{"keyDown", "keyUp"} {
		c.call("Input.dispatchKeyEvent", map[string]any{"type": kind, "key": "ArrowDown", "code": "ArrowDown", "windowsVirtualKeyCode": 40})
	}
	c.until("the choice", `document.querySelector("#press").value === "a" && e2ePress.log.includes("change:")`)
	start := time.Now()
	c.until("the page of the choice", `document.querySelector("h1").textContent === "page a" && location.search === "?q=a"`)
	t.Logf("rendered %s after the choice", time.Since(start))
	c.noPressErrors()
}

// TestSubmitWhoseWriteRemovesItsFormInTheBrowser: a block that shows the form
// while the text is empty takes it away as the waiting write is made, during
// the form's own submit. A browser sends nothing for a form out of the page:
// the documented limit (docs/handleroptions.md), the same for a visitor and a
// script. A script's submission was sent, with the field's old value, while
// what follows from the write came in a microtask, after requestSubmit().
func TestSubmitWhoseWriteRemovesItsFormInTheBrowser(t *testing.T) {
	const entry = `[0,"t",""]`
	field := `<input id="field" data-ts-model="` + html.EscapeString(stoppedToken+` [`+entry+`] `+slowDebounce) + `">`
	form := func(more string) string {
		return `<!--ts% ` + stoppedToken + ` ` + stoppedKey + `.1 [` + entry + `]--><form method="post" action="/posted"><input type="hidden" name="sent" value="sent">` + more + `<button id="press">send</button></form><!--/ts% ` + stoppedToken + `-->`
	}
	click := func(c *cdp) {
		at := c.pressPoint()
		c.mouse("mousePressed", at)
		c.mouse("mouseReleased", at)
	}
	script := func(c *cdp) { c.evaluate(`document.querySelector("form").requestSubmit()`) }
	for _, row := range []struct {
		name, content string
		submit        func(*cdp)
		sent          bool
	}{
		{"the visitor, the field outside the form", field + form(""), click, false},
		{"the visitor, the field in the form", form(field), click, false},
		{"a script, the field outside the form", field + form(""), script, false},
		{"a script, the field in the form", form(field), script, false},
	} {
		t.Run(row.name, func(t *testing.T) {
			c, posted := openStopped(t, stoppedNotes, func(string) string { return row.content })
			// The browser says formdata within the submission it makes, right
			// after the submit's listeners (as does a FormData the runtime makes
			// for one it may follow), and nothing for one it drops.
			c.evaluate(`for (const type of ["submit", "formdata"]) window.addEventListener(type, (e) => e2eNote(type + (e.target.isConnected ? "" : " removed")))`)
			c.evaluate(`document.querySelector("#field").focus()`)
			c.call("Input.insertText", map[string]any{"text": "typed"})
			row.submit(c)
			c.until("the submit", `(JSON.parse(sessionStorage.getItem("stopped")) ?? []).some((what) => what.startsWith("submit"))`)
			log := c.evaluate(`JSON.parse(sessionStorage.getItem("stopped"))`)
			t.Logf("saw %s", log)
			if !row.sent {
				if log != `["submit removed"]` {
					t.Errorf("saw %s, want the submit of a form removed and no submission", log)
				}
				return
			}
			c.until("the form's answer", `document.title === "posted"`)
			posted.Lock()
			defer posted.Unlock()
			if !slices.Equal(posted.sent, []string{"sent"}) {
				t.Errorf("sent %q", posted.sent)
			}
		})
	}
}

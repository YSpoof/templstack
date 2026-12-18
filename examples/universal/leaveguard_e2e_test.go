//go:build e2e

package main

import (
	"testing"
	"time"
)

// unloadPrevented dispatches a cancelable beforeunload and reports, as
// JSON text, whether a listener prevented it: what the leave guard does
// for a reload or a closed tab while its condition holds.
const unloadPrevented = `(() => { const e = new Event("beforeunload", { cancelable: true }); dispatchEvent(e); return e.defaultPrevented; })()`

// The leave guard of the detail page, which the browser rendered on
// navigation: it holds a reload while the editor is dirty and not while it
// is clean; leaving a dirty editor asks, and the visitor who agrees goes;
// once the page is left, neither a later navigation nor a reload asks:
// the guard went with its page.
func TestLeaveGuardOfABrowserRenderedPage(t *testing.T) {
	srv, n := newServer(t)
	c := openPageWith(t, srv.URL+"/", before)
	detail := `document.title === "Kettle · Products" && document.querySelector("#stock")?.textContent === "4 in stock"`
	list := `document.title === "Products · The Tea Shop" && document.querySelector("#card6") !== null`
	viewsReady(c)
	navigate(t, c, n, `#card6 a.open`, detail, "server")
	moduleLoaded(c, "/items/6")
	navigate(t, c, n, `#back`, list, "server")
	moduleLoaded(c, "/")
	navigate(t, c, n, `#card6 a.open`, detail, "browser")

	if got := c.evaluate(unloadPrevented); got != "false" {
		t.Errorf("a clean editor holds a reload: %s", got)
	}
	c.typeKeys(`#name`, "Kettle 2")
	c.waitFor(`document.querySelector("#preview").textContent === "Preview: Kettle 2"`)
	if got := c.evaluate(unloadPrevented); got != "true" {
		t.Errorf("a dirty editor does not hold a reload: %s", got)
	}

	// Dirty, and the visitor agrees: one question, and the list shows.
	c.evaluate(`e2eAnswer = true`)
	navigate(t, c, n, `#back`, list, "browser")
	if got := c.evaluate(`e2eConfirms.join("|")`); got != `"Discard your changes?"` {
		t.Errorf("leaving a dirty editor asked %s", got)
	}

	// Left: no question, for a reload or a navigation.
	if got := c.evaluate(unloadPrevented); got != "false" {
		t.Errorf("the list holds a reload after the guard's page was left: %s", got)
	}
	c.evaluate(`e2eAnswer = false`)
	navigate(t, c, n, `#card6 a.open`, detail, "browser")
	c.sleep(300 * time.Millisecond)
	if got := c.evaluate(`[e2eConfirms.length, document.querySelector("#name").value].join("|")`); got != `"1|Kettle"` {
		t.Errorf("after leaving (questions, name on the new render): %s", got)
	}
	c.noErrors()
}

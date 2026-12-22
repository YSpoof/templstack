//go:build e2e

package main

import (
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/yspoof/templstack/ui"
)

// The layout's search box and the list page hold one signal of ?q=, through
// the handle search, in every way the page is reached: a document load, a
// navigation the browser renders, one the server renders, a link that
// changes only q, and Back from a page without the handle.
// Typing in the box filters the list and writes the address once; the
// page's button clears both.
func TestSharedQueryInTheBrowser(t *testing.T) {
	srv, n := newServer(t)
	c := openPage(t, srv.URL+"/list?q=an")
	const state = `[document.querySelector("#filter").value, [...document.querySelectorAll("#matches li")].map((li) => li.textContent).join(","), location.search].join("|")`
	if got := c.evaluate(state); got != `"an|banana,mango|?q=an"` {
		t.Errorf("document load: %s", got)
	}
	// The layout sets it: the page's list follows, the address once.
	c.evaluate(`(() => { const box = document.querySelector("#filter"); box.value = "ap"; box.dispatchEvent(new Event("input", { bubbles: true })); })()`)
	c.waitFor(`document.querySelector("#matches").textContent === "appleapricotgrape" && location.search === "?q=ap"`)
	// The page sets it: the layout's box follows, the key leaves the address.
	c.click(`#clear`)
	c.waitFor(`document.querySelector("#filter").value === "" && document.querySelectorAll("#matches li").length === 7 && location.search === ""`)
	// A link that changes only q: no request, both follow.
	n.reset()
	c.click(`#cherries`)
	c.waitFor(`document.querySelector("#filter").value === "ch" && document.querySelector("#matches").textContent === "cherrypeach"`)
	if got := n.String(); got != "" {
		t.Errorf("requests of a link that changes only q: %s, want none", got)
	}
	// About does not use the handle: the layout's box takes its address's
	// value, none; Back shows the list again with the entry's.
	c.click(`#toAbout`)
	c.waitFor(`document.title === "About · Page modes" && document.querySelector("#filter").value === ""`)
	c.evaluate(`history.back()`)
	c.waitFor(`document.title === "List · Page modes" && document.querySelector("#matches").textContent === "cherrypeach" && document.querySelector("#filter").value === "ch"`)
	// Forward and Back again: each entry's address, the box follows.
	c.evaluate(`history.forward()`)
	c.waitFor(`document.title === "About · Page modes" && document.querySelector("#filter").value === "" && location.search === ""`)
	c.evaluate(`history.back()`)
	c.waitFor(`document.title === "List · Page modes" && document.querySelector("#matches").textContent === "cherrypeach" && document.querySelector("#filter").value === "ch" && location.search === "?q=ch"`)
	// Navigations to the list the browser renders, then one the server
	// renders, each from a page with the box set: the list shows the
	// address's value, the box keeps the one signal.
	for _, server := range []bool{false, true} {
		ui.ServerNavigation(server)
		c.click(`#toHome`)
		c.waitFor(`document.title === "Home · Page modes" && document.querySelector("#summary")?.textContent === "Page 1 of 3"`)
		c.sleep(300 * time.Millisecond)
		c.evaluate(`(() => { const box = document.querySelector("#filter"); box.value = "pe"; box.dispatchEvent(new Event("input", { bubbles: true })); })()`)
		c.waitFor(`location.search === "?q=pe"`)
		n.reset()
		c.evaluate(`document.querySelector("#toList").href = "/list?q=pe"`)
		c.click(`#toList`)
		c.waitFor(`document.title === "List · Page modes" && document.querySelector("#matches").textContent === "grapepeach"`)
		if got := c.evaluate(state); got != `"pe|grape,peach|?q=pe"` {
			t.Errorf("server navigation %t: %s", server, got)
		}
		c.evaluate(`(() => { const box = document.querySelector("#filter"); box.value = "man"; box.dispatchEvent(new Event("input", { bubbles: true })); })()`)
		c.waitFor(`document.querySelector("#matches").textContent === "mango" && location.search === "?q=man"`)
		want := "VIEW /list"
		if server {
			want = "NAVIGATE GET /list"
		}
		if got := n.String(); !strings.Contains(got, want) || strings.Contains(got, "GET /list,") {
			t.Errorf("server navigation %t: requests %s, want %s and no document", server, got, want)
		}
	}
	c.noErrors()
}

// The layout's note box and the list and about pages hold one snapshot,
// through the handle note: a page reached by a navigation in place shows
// the layout's value, whether the server or the browser renders it; Back
// and Forward in place restore each entry's own value, the layout's box
// too; a reload starts afresh, layout and page alike.
func TestSharedSnapshotInTheBrowser(t *testing.T) {
	srv, _ := newServer(t)
	c := openPage(t, srv.URL+"/list")
	typeNote := func(text string) {
		c.evaluate(`(() => { const box = document.querySelector("#note"); box.value = ` + strconv.Quote(text) + `; box.dispatchEvent(new Event("input", { bubbles: true })); })()`)
	}
	for _, server := range []bool{false, true} {
		if server {
			// The other mode is another build: the first navigation after
			// the switch loads a document, which starts from the server's
			// value; the list is reached again in place.
			ui.ServerNavigation(true)
			c.click(`#toHome`)
			c.waitFor(`document.title === "Home · Page modes" && document.querySelector("#summary")?.textContent === "Page 1 of 3"`)
			c.click(`#toList`)
			c.waitFor(`document.title === "List · Page modes" && document.querySelector("#listNote")?.textContent === ""`)
		}
		typeNote("a")
		c.waitFor(`document.querySelector("#listNote").textContent === "a"`)
		c.click(`#toAbout`)
		c.waitFor(`document.title === "About · Page modes" && document.querySelector("#aboutNote")?.textContent === "a" && document.querySelector("#note").value === "a"`)
		c.click(`#toList`)
		c.waitFor(`document.title === "List · Page modes" && document.querySelector("#listNote")?.textContent === "a"`)
	}
	c.click(`#toAbout`)
	c.waitFor(`document.title === "About · Page modes" && document.querySelector("#aboutNote").textContent === "a"`)
	typeNote("b")
	c.waitFor(`document.querySelector("#aboutNote").textContent === "b"`)
	c.evaluate(`history.back()`)
	c.waitFor(`document.title === "List · Page modes" && document.querySelector("#listNote").textContent === "a" && document.querySelector("#note").value === "a"`)
	c.evaluate(`history.forward()`)
	c.waitFor(`document.title === "About · Page modes" && document.querySelector("#aboutNote").textContent === "b" && document.querySelector("#note").value === "b"`)
	c.evaluate(`location.reload()`)
	c.waitFor(`document.readyState === "complete" && document.title === "About · Page modes" && document.querySelector("#aboutNote")?.textContent === "" && document.querySelector("#note")?.value === ""`)
	c.noErrors()
}

// The tool page, which the browser renders on its first load, shares ?q=
// with the layout's box through the handle: the document load shows the
// address's value in both, typing in the box changes the page's text.
func TestSharedQueryOnABrowserRenderedPage(t *testing.T) {
	srv, _ := newServer(t)
	c := openPage(t, srv.URL+"/tool?q=ap")
	c.waitFor(`document.querySelector("#toolQ")?.textContent === "ap" && document.querySelector("#filter").value === "ap"`)
	c.evaluate(`(() => { const box = document.querySelector("#filter"); box.value = "man"; box.dispatchEvent(new Event("input", { bubbles: true })); })()`)
	c.waitFor(`document.querySelector("#toolQ").textContent === "man" && location.search === "?q=man"`)
	c.noErrors()
}

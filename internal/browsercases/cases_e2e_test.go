//go:build e2e

package browsercases

import (
	"maps"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/yspoof/templstack/ui"
)

// newServer serves the tree with navigations the browser renders turned on
// (ui.ServerNavigation(false)).
func newServer(t *testing.T) *httptest.Server {
	t.Helper()
	ui.ServerNavigation(false)
	t.Cleanup(func() { ui.ServerNavigation(true) })
	srv := httptest.NewServer(Handler())
	t.Cleanup(srv.Close)
	return srv
}

// before runs first in every document: it records who rendered each
// navigation (templstack:navigate's detail.render).
const before = `globalThis.e2eRenders = [];
document.addEventListener("templstack:navigate", (e) => e2eRenders.push(e.detail.render));`

// views is a promise of the runtime's view navigation (browser/navigateView.js
// viewsOf), from the module the runtime loaded.
const views = `import(new URL("navigateView.js", document.querySelector('script[type="module"][src$="/runtime.js"]').src)).then((m) => m.viewsOf(document))`

// region is the markup of the main element, which holds the page region,
// with every render token written T.
const region = `document.querySelector("main").innerHTML.replace(/[A-Z2-7]{26}/g, "T")`

// navigate clicks selector and waits for condition after one navigation,
// which render ("server" or "browser") must have rendered.
func navigate(c *cdp, selector, condition, render string) {
	c.t.Helper()
	c.evaluate(`e2eRenders.length = 0`)
	c.click(selector)
	c.waitFor(`e2eRenders.length === 1 && (` + condition + `)`)
	if got := c.evaluate(`e2eRenders.join(",")`); got != quote(render) {
		c.t.Fatalf("navigation by %s rendered by %s, want %s", selector, got, render)
	}
}

// warmUp navigates from / to the page of link and back, both rendered by
// the server, loading both pages' view modules: every later navigation
// between them is the browser's.
func warmUp(c *cdp, link, path, condition string) {
	c.t.Helper()
	c.evaluate(views + `.then(() => true)`)
	navigate(c, link, condition, "server")
	c.evaluate(views + `.then((v) => v.loadModule(new URL(` + quote(path) + `, location.href))).then(() => true)`)
	navigate(c, "#toHome", `document.querySelector("h1")?.textContent === "Home"`, "server")
	c.evaluate(views + `.then((v) => v.loadModule(new URL("/", location.href))).then(() => true)`)
}

// waitSeen waits up to 5 seconds for the server to have counted want runs
// of the handlers of Hooks since base, then 300 milliseconds more, and
// fails unless the counts are want exactly.
func waitSeen(t *testing.T, base, want map[string]int, what string) {
	t.Helper()
	got := func() map[string]int {
		now := Seen()
		out := map[string]int{}
		for kind, n := range now {
			if n -= base[kind]; n != 0 {
				out[kind] = n
			}
		}
		return out
	}
	for start := time.Now(); !maps.Equal(got(), want) && time.Since(start) < 5*time.Second; {
		time.Sleep(25 * time.Millisecond)
	}
	time.Sleep(300 * time.Millisecond)
	if g := got(); !maps.Equal(g, want) {
		t.Errorf("%s: handler runs %v, want %v", what, g, want)
	}
}

// On /hooks, rendered by the browser on navigation: on.Flash runs once
// when a call's answer carries a flash, on.Failure once when a call
// fails, on.Leave once when the page is left in place; once it is left,
// a flash and a failure on the next page run none of them.
func TestPageHooksOfABrowserRenderedPage(t *testing.T) {
	srv := newServer(t)
	c := openPageWith(t, srv.URL+"/", before)
	hooks := `document.querySelector("#flashes")?.textContent === "0"`
	warmUp(c, "#toHooks", "/hooks", hooks)
	navigate(c, "#toHooks", hooks, "browser")
	base := Seen()

	c.click("#cheer")
	c.waitFor(`document.querySelector("#flashes").textContent === "1"`)
	waitSeen(t, base, map[string]int{"flash": 1}, "a flash")
	c.click("#break")
	c.waitFor(`document.querySelector("#failures").textContent === "1"`)
	waitSeen(t, base, map[string]int{"flash": 1, "failure": 1}, "a failure")
	if got := c.evaluate(`["flashes", "failures", "leaves"].map((id) => document.querySelector("#" + id).textContent).join()`); got != `"1,1,0"` {
		t.Errorf("shown counts (flashes, failures, leaves): %s", got)
	}

	navigate(c, "#toHome", `document.querySelector("h1")?.textContent === "Home"`, "browser")
	waitSeen(t, base, map[string]int{"flash": 1, "failure": 1, "leave": 1}, "leaving")
	c.click("#cheer")
	c.click("#break")
	waitSeen(t, base, map[string]int{"flash": 1, "failure": 1, "leave": 1}, "a flash and a failure after the page was left")
}

// /raw writes a resource's raw HTML: its region is the same after a
// document load, a server navigation and a navigation the browser
// renders. Its script runs on the document load (the documented
// difference), and neither after a server navigation nor after the
// browser's render. The unclosed <b> reopens in the next element, the
// HTML parser's rule, alike in every render.
func TestRawHTMLOfABrowserRenderedPage(t *testing.T) {
	srv := newServer(t)
	ran := `globalThis.e2eRawRan ?? 0`

	load := openPageWith(t, srv.URL+"/raw", before)
	loaded := load.evaluate(region)
	if got := load.evaluate(ran); got != "1" {
		t.Errorf("the script's runs after the document load: %s, want 1", got)
	}

	c := openPageWith(t, srv.URL+"/", before)
	raw := `document.querySelector("#after") !== null`
	c.evaluate(views + `.then(() => true)`)
	navigate(c, "#toRaw", raw, "server")
	byServer, ranByServer := c.evaluate(region), c.evaluate(ran)
	c.evaluate(views + `.then((v) => v.loadModule(new URL("/raw", location.href))).then(() => true)`)
	navigate(c, "#toHome", `document.querySelector("h1")?.textContent === "Home"`, "server")
	c.evaluate(views + `.then((v) => v.loadModule(new URL("/", location.href))).then(() => true)`)
	navigate(c, "#toRaw", raw, "browser")
	byBrowser, ranByBrowser := c.evaluate(region), c.evaluate(ran)

	t.Logf("region %s; the script's runs after the server navigation %s", byServer, ranByServer)
	if byServer != loaded || byBrowser != loaded {
		t.Errorf("region\nloaded  %s\nserver  %s\nbrowser %s", loaded, byServer, byBrowser)
	}
	if ranByServer != "0" || ranByBrowser != "0" {
		t.Errorf("the script's runs: %s after the server navigation, %s after the browser's render, want 0 for both", ranByServer, ranByBrowser)
	}
	c.noErrors()
}

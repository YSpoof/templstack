//go:build e2e

package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/yspoof/templstack/examples/universal/store"
	"github.com/yspoof/templstack/ui"
)

// seen records the requests of the example after a page's load, but the
// framework's files: "GET /path" for a document, "NAVIGATE GET /path" for
// the fetch of a server navigation, "VIEW /path" for the page data request
// of a navigation the browser renders, "DATA /path" for one without
// X-Templstack-Navigate, "SHARD name", "RESOURCE name" and "CALL name".
type seen struct {
	mu   sync.Mutex
	list []string
}

// newServer starts the example from the store as the program starts, with
// navigations the browser renders turned on (ui.ServerNavigation(false)),
// recording its requests.
func newServer(t *testing.T) (*httptest.Server, *seen) {
	t.Helper()
	store.Reset()
	ui.ServerNavigation(false)
	t.Cleanup(func() { ui.ServerNavigation(true) })
	n := &seen{}
	h := Handler()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		navigate, data := r.Header.Get("X-Templstack-Navigate") == "1", r.Header.Get("X-Templstack-Data") == "1"
		what := ""
		switch {
		case strings.HasPrefix(r.URL.Path, "/_templstack/shard/"):
			what = "SHARD " + strings.TrimPrefix(r.URL.Path, "/_templstack/shard/")
		case strings.HasPrefix(r.URL.Path, "/_templstack/resource/"):
			what = "RESOURCE " + strings.TrimPrefix(r.URL.Path, "/_templstack/resource/")
		case strings.HasPrefix(r.URL.Path, "/_templstack/call/"):
			what = "CALL " + strings.TrimPrefix(r.URL.Path, "/_templstack/call/")
		case r.Method == http.MethodPost && navigate && data:
			what = "VIEW " + r.URL.Path
		case r.Method == http.MethodPost && data:
			what = "DATA " + r.URL.Path
		case strings.HasPrefix(r.URL.Path, "/_templstack/"):
		case navigate:
			what = "NAVIGATE " + r.Method + " " + r.URL.Path
		default:
			what = r.Method + " " + r.URL.Path
		}
		if what != "" {
			n.mu.Lock()
			n.list = append(n.list, what)
			n.mu.Unlock()
		}
		h.ServeHTTP(w, r)
	}))
	t.Cleanup(srv.Close)
	return srv, n
}

// reset forgets the requests recorded so far.
func (n *seen) reset() {
	n.mu.Lock()
	n.list = nil
	n.mu.Unlock()
}

// String writes the requests recorded, in order, joined by commas.
func (n *seen) String() string {
	n.mu.Lock()
	defer n.mu.Unlock()
	return strings.Join(n.list, ", ")
}

// before runs first in every document: it records who rendered each
// navigation (templstack:navigate's detail.render) and answers the leave
// guard's confirm with e2eAnswer, recording its messages.
const before = `globalThis.e2eRenders = [];
document.addEventListener("templstack:navigate", (e) => e2eRenders.push(e.detail.render));
globalThis.e2eConfirms = [];
globalThis.e2eAnswer = false;
window.confirm = (message) => { e2eConfirms.push(message); return e2eAnswer; };`

// names is the names of the list's cards, joined by commas.
const names = `[...document.querySelectorAll("#products article h2")].map((h) => h.textContent).join(",")`

// views is a promise of the runtime's view navigation, once created
// (browser/navigateView.js viewsOf), from the module the runtime loaded.
const views = `import(new URL("navigateView.js", document.querySelector('script[type="module"][src$="/runtime.js"]').src)).then((m) => m.viewsOf(document))`

// viewsReady waits for the runtime's view navigation: a link clicked by
// script before it is the server's whatever the module state.
func viewsReady(c *cdp) {
	c.t.Helper()
	c.evaluate(views + `.then(() => true)`)
}

// moduleLoaded waits for the load of the view module of path to settle
// (navigateView.js loadModule): a click by script on a link to it is then
// the browser's.
func moduleLoaded(c *cdp, path string) {
	c.t.Helper()
	c.evaluate(views + `.then((v) => v.loadModule(new URL(` + quote(path) + `, location.href))).then(() => true)`)
}

// scriptClick clicks selector as element.click() does: no pointer press, so
// nothing is fetched ahead.
func scriptClick(c *cdp, selector string) {
	c.t.Helper()
	c.evaluate(`(document.querySelector(` + quote(selector) + `).click(), true)`)
}

// navigate presses and releases the mouse on selector (a click that fetches
// ahead) and waits for condition after one navigation, which render
// ("server" or "browser") must have rendered; it returns the requests the
// navigation made.
func navigate(t *testing.T, c *cdp, n *seen, selector, condition, render string) string {
	t.Helper()
	return navigateWith(t, c, n, c.click, selector, condition, render)
}

// navigateWith is navigate with click as the way the link is clicked.
func navigateWith(t *testing.T, c *cdp, n *seen, click func(string), selector, condition, render string) string {
	t.Helper()
	c.evaluate(`e2eRenders.length = 0`)
	n.reset()
	click(selector)
	c.waitFor(`e2eRenders.length === 1 && (` + condition + `)`)
	if got := c.evaluate(`e2eRenders.join(",")`); got != quote(render) {
		t.Errorf("navigation by %s rendered by %s, want %s", selector, got, render)
	}
	return n.String()
}

// The list and the detail page, each rendered by the browser on every
// navigation to it, the first included, as a press fetched the page's view
// and its data ahead: one request each, the view navigation's, and one shard
// request for the detail's island; the title follows. On the detail page the button focuses the name through the ref;
// typing in the bound field changes the derived preview; the guard lets a
// clean editor go and asks for a dirty one; Save's answer carries the
// product and the list, so the page asks nothing more.
func TestPagesTheBrowserRenders(t *testing.T) {
	srv, n := newServer(t)
	c := openPageWith(t, srv.URL+"/", before)
	if got := c.evaluate(`[document.title, ` + names + `].join("|")`); got != `"Products · The Tea Shop|Teapot,Kettle,Mug"` {
		t.Fatalf("the list's first load: %s", got)
	}
	// A press fetches the page's view and data ahead: the first navigation
	// to each page is the browser's already.
	detail := `document.title === "Kettle · Products" && document.querySelector("#stock")?.textContent === "4 in stock"`
	list := `document.title === "Products · The Tea Shop" && document.querySelector("#card6") !== null`
	viewsReady(c)
	c.evaluate(`globalThis.e2eMark = "kept"`)

	got := navigate(t, c, n, `#card6 a.open`, detail, "browser")
	if got != "VIEW /items/6, SHARD universal.stock" {
		t.Errorf("requests of list → detail: %s, want VIEW /items/6, SHARD universal.stock", got)
	}
	if got := c.evaluate(`[globalThis.e2eMark, document.querySelector("#name").value, document.querySelector("#note").value, document.querySelector("#preview").textContent, document.querySelector("#price").textContent].join("|")`); got != `"kept|Kettle|Whistles.|Preview: Kettle|$29.99 · 4 stars"` {
		t.Errorf("the detail page (mark, name, note, preview, price): %s", got)
	}
	// Clean: the guard lets the page go.
	got = navigate(t, c, n, `#back`, list, "browser")
	if got != "VIEW /" {
		t.Errorf("requests of detail → list: %s, want VIEW /", got)
	}
	if got := c.evaluate(`e2eConfirms.length`); got != "0" {
		t.Errorf("the guard asked %s times leaving a clean editor", got)
	}
	navigate(t, c, n, `#card6 a.open`, detail, "browser")

	c.click(`#focus`)
	c.waitFor(`document.activeElement?.id === "name"`)
	c.typeKeys(`#name`, "Kettle 2")
	c.waitFor(`document.querySelector("#preview").textContent === "Preview: Kettle 2"`)
	// Dirty: the guard asks, and the visitor stays.
	c.click(`#back`)
	c.waitFor(`e2eConfirms.length === 1`)
	c.sleep(300 * time.Millisecond)
	if got := c.evaluate(`[e2eConfirms.join(), document.title, location.pathname].join("|")`); got != `"Discard your changes?|Kettle · Products|/items/6"` {
		t.Errorf("leaving a dirty editor (message, title, path): %s", got)
	}
	// Save: one call, whose answer carries the product and the list.
	n.reset()
	c.click(`#save`)
	c.waitFor(`document.querySelector("#saved").textContent === "Saved" && document.querySelector("#title").textContent === "Kettle 2"`)
	c.sleep(400 * time.Millisecond)
	if got := n.String(); got != "CALL universal.save" {
		t.Errorf("requests of Save: %s, want CALL universal.save", got)
	}
	// The head is the navigation's: a title takes no reactive text.
	if got := c.evaluate(`document.title`); got != `"Kettle · Products"` {
		t.Errorf("title after Save: %s", got)
	}
	// Clean again: the guard lets the page go, and the list shows the name.
	got = navigate(t, c, n, `#back`, list+` && document.querySelector("#card6 h2")?.textContent === "Kettle 2"`, "browser")
	if got != "VIEW /" {
		t.Errorf("requests of detail → list after Save: %s, want VIEW /", got)
	}
	if got := c.evaluate(`e2eConfirms.length`); got != "1" {
		t.Errorf("the guard asked %s times in all, want once", got)
	}
	c.noErrors()
}

// A link clicked by script (element.click(): no press, so nothing fetched
// ahead) goes to the server while the page's view module is not loaded, one
// NAVIGATE GET (and the island's shard), which loads the module; once it is loaded the same click is
// the browser's, one VIEW request.
func TestScriptClickIsTheServersUntilTheModuleLoads(t *testing.T) {
	srv, n := newServer(t)
	c := openPageWith(t, srv.URL+"/", before)
	detail := `document.title === "Kettle · Products" && document.querySelector("#stock")?.textContent === "4 in stock"`
	list := `document.title === "Products · The Tea Shop" && document.querySelector("#card6") !== null`
	viewsReady(c)
	if got := navigateWith(t, c, n, func(s string) { scriptClick(c, s) }, `#card6 a.open`, detail, "server"); got != "NAVIGATE GET /items/6, SHARD universal.stock" {
		t.Errorf("requests of the script click, module not loaded: %s, want NAVIGATE GET /items/6, SHARD universal.stock", got)
	}
	moduleLoaded(c, "/items/6")
	navigateWith(t, c, n, func(s string) { scriptClick(c, s) }, `#back`, list, "server")
	moduleLoaded(c, "/")
	if got := navigateWith(t, c, n, func(s string) { scriptClick(c, s) }, `#card6 a.open`, detail, "browser"); got != "VIEW /items/6, SHARD universal.stock" {
		t.Errorf("requests of the script click, module loaded: %s, want VIEW /items/6, SHARD universal.stock", got)
	}
	c.noErrors()
}

// On the list, Pick changes the URL's selected alone: the row's class
// follows, and nothing is asked. Next page changes the URL's page: the
// list asks for the resource's new page, and the rows follow, without a
// navigation. Adding a product is one request, the call,
// whose answer carries the list: the new row shows at the top.
func TestListInTheBrowser(t *testing.T) {
	srv, n := newServer(t)
	c := openPageWith(t, srv.URL+"/", before)
	viewsReady(c)
	cell := `[document.querySelector("#card5 .stars").textContent, document.querySelector("#card5 .price").textContent, document.querySelector("#card5 .added").textContent, document.querySelector("#card5").dataset.stars].join("|")`
	if got := c.evaluate(cell); got != `"★★★|$12.50|December 12, 2025|3"` {
		t.Errorf("a card's cells (stars, price, date, data-stars): %s", got)
	}
	n.reset()
	c.click(`#card5 button.pick`)
	c.waitFor(`new URL(location.href).searchParams.get("selected") === "5" && document.querySelector("#card5").parentElement.className === "row selected"`)
	c.sleep(300 * time.Millisecond)
	if got := n.String(); got != "" {
		t.Errorf("requests of Pick: %s, want none", got)
	}
	if got := c.evaluate(`[...document.querySelectorAll("#products li")].map((li) => li.className).join(",")`); got != `"row,row,row selected"` {
		t.Errorf("classes after Pick: %s", got)
	}

	n.reset()
	c.typeKeys(`#name`, "Cup")
	c.click(`#add`)
	c.waitFor(names + ` === "Cup,Teapot,Kettle" && document.querySelector("#added").textContent === "Cup"`)
	c.sleep(400 * time.Millisecond)
	if got := n.String(); got != "CALL universal.add" {
		t.Errorf("requests of Add: %s, want CALL universal.add", got)
	}
	if got := c.evaluate(`[document.querySelector("#total").textContent, document.title, document.querySelector("#name").value].join("|")`); got != `"8 products at The Tea Shop|Products · The Tea Shop|"` {
		t.Errorf("after Add (total, title, name): %s", got)
	}

	c.evaluate(`e2eRenders.length = 0; globalThis.e2eMark = "kept"`)
	n.reset()
	c.click(`#next`)
	c.waitFor(`location.search === "?page=2" && ` + names + ` === "Mug,Saucer,Spoon"`)
	c.sleep(300 * time.Millisecond)
	if got := n.String(); got != "RESOURCE universal.products" {
		t.Errorf("requests of Next page: %s, want RESOURCE universal.products", got)
	}
	if got := c.evaluate(`[globalThis.e2eMark, e2eRenders.join(), document.querySelector("#page").textContent, document.title].join("|")`); got != `"kept|none|Page 2 of 3|Products · The Tea Shop"` {
		t.Errorf("after Next page (mark, renders, page, title): %s", got)
	}
	c.noErrors()
}

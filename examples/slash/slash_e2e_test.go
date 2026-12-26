//go:build e2e

package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/yspoof/templstack/ui"
)

// seen records the requests of the example after a page's load, but the
// framework's files: "GET /path" for a document, "NAVIGATE GET /path" for
// the fetch of a server navigation, "VIEW /path" for the page data request
// of a navigation the browser renders.
type seen struct {
	mu   sync.Mutex
	list []string
}

// newServer starts the example with navigations the browser renders turned
// on (ui.ServerNavigation(false)), recording its requests.
func newServer(t *testing.T) (*httptest.Server, *seen) {
	t.Helper()
	ui.ServerNavigation(false)
	t.Cleanup(func() { ui.ServerNavigation(true) })
	n := &seen{}
	handler := Handler()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		navigate, data := r.Header.Get("X-Templstack-Navigate") == "1", r.Header.Get("X-Templstack-Data") == "1"
		what := ""
		switch {
		case r.Method == http.MethodPost && navigate && data:
			what = "VIEW " + r.URL.Path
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
		handler.ServeHTTP(w, r)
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

// renders records the detail.render of every templstack:navigate event of
// the documents the page loads.
const renders = `globalThis.e2eRenders = []; document.addEventListener("templstack:navigate", (e) => e2eRenders.push(e.detail.render));`

// views is a promise of the runtime's view navigation, once created
// (browser/navigateView.js viewsOf), from the module the runtime loaded.
const views = `import(new URL("navigateView.js", document.querySelector('script[type="module"][src$="/runtime.js"]').src)).then((m) => m.viewsOf(document))`

// navigate clicks selector and waits for the h1 of the page shown to be
// heading, then for the requests to settle; it returns them and forgets
// them, and checks that the browser rendered the page in place.
func navigate(t *testing.T, c *cdp, n *seen, selector, heading, path string) string {
	t.Helper()
	n.reset()
	c.evaluate(`globalThis.e2eMark = "kept"; e2eRenders.length = 0`)
	c.click(selector)
	c.waitFor(`document.querySelector("h1")?.textContent === ` + quote(heading) + ` && location.pathname === ` + quote(path))
	c.sleep(300 * time.Millisecond)
	if got := c.evaluate(`[globalThis.e2eMark, e2eRenders.join(",")].join("|")`); got != `"kept|browser"` {
		t.Errorf("%s: mark and renders %s, want kept|browser", selector, got)
	}
	return n.String()
}

// A navigation between the tree's pages is rendered by the browser, with
// one request, the page data request to the address with the final slash,
// which the address bar keeps: to a post, to the posts, back. A link
// written without the slash is sent to the address with it at once: no
// redirect, one request.
func TestSlashPagesInTheBrowser(t *testing.T) {
	srv, n := newServer(t)
	c := openPageWith(t, srv.URL+"/", renders)
	// The first navigation to each route goes through the server and loads
	// its view module, once the view navigation is installed; the next ones
	// are the browser's.
	c.evaluate(views + `.then(() => true)`)
	c.click(`nav a[href="/posts/"]`)
	c.waitFor(`document.querySelector("h1")?.textContent === "Posts"`)
	c.sleep(500 * time.Millisecond) // a region that animates takes no clicks
	c.click(`a[href="/posts/2/"]`)
	c.waitFor(`document.querySelector("h1")?.textContent === "Post 2" && performance.getEntriesByType("resource").filter((e) => e.name.includes("/view-")).length >= 2`)
	c.evaluate(views + `.then((v) => Promise.all(["/posts/", "/posts/2/"].map((path) => v.loadModule(new URL(path, location.href))))).then(() => true)`)
	c.sleep(500 * time.Millisecond)
	if got := navigate(t, c, n, `nav a[href="/posts/"]`, "Posts", "/posts/"); got != "VIEW /posts/" {
		t.Errorf("to the posts: %s, want VIEW /posts/", got)
	}
	if got := navigate(t, c, n, `a[href="/posts/3/"]`, "Post 3", "/posts/3/"); got != "VIEW /posts/3/" {
		t.Errorf("to post 3: %s, want VIEW /posts/3/", got)
	}
	n.reset()
	c.evaluate(`history.back()`)
	c.waitFor(`document.querySelector("h1")?.textContent === "Posts" && location.pathname === "/posts/"`)
	c.sleep(300 * time.Millisecond)
	if got := n.String(); got != "VIEW /posts/" {
		t.Errorf("back: %s, want VIEW /posts/", got)
	}
	c.evaluate(`document.body.insertAdjacentHTML("beforeend", '<a id="bare" href="/posts/1">Post 1</a>')`)
	if got := navigate(t, c, n, `#bare`, "Post 1", "/posts/1/"); got != "VIEW /posts/1/" {
		t.Errorf("a link without the slash: %s, want VIEW /posts/1/", got)
	}
	if got := c.evaluate(`globalThis.e2eErrors.join(" | ")`); got != `""` {
		t.Errorf("the page reported: %s", got)
	}
}

// A press and click on a link before the runtime made its view navigation
// (the server holds navigateView.js until then) are the server's, and load
// the view module of that page: back, the next navigation there is the
// browser's.
func TestSlashEarlyPressLoadsTheView(t *testing.T) {
	ui.ServerNavigation(false)
	t.Cleanup(func() { ui.ServerNavigation(true) })
	release := make(chan struct{})
	handler := Handler()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/navigateView.js") {
			<-release
		}
		handler.ServeHTTP(w, r)
	}))
	t.Cleanup(srv.Close)
	open := sync.OnceFunc(func() { close(release) })
	t.Cleanup(open) // before srv.Close, which waits for the held request
	c := openPageWith(t, srv.URL+"/", renders)
	c.click(`nav a[href="/posts/"]`)
	c.waitFor(`document.querySelector("h1")?.textContent === "Posts"`)
	c.sleep(300 * time.Millisecond)
	if got := c.evaluate(`e2eRenders.join(",")`); got != `"server"` {
		t.Errorf("the early click: renders %s, want server", got)
	}
	open()
	c.waitFor(`performance.getEntriesByType("resource").some((e) => e.name.includes("/view-"))`)
	// The early click asked for the module: once it is loaded, not only fetched.
	c.evaluate(views + `.then((v) => v.loadModule(new URL("/posts/", location.href))).then(() => true)`)
	c.evaluate(`history.back()`)
	c.waitFor(`document.querySelector("h1")?.textContent === "Home"`)
	c.sleep(500 * time.Millisecond) // a region that animates takes no clicks
	c.evaluate(`e2eRenders.length = 0`)
	c.click(`nav a[href="/posts/"]`)
	c.waitFor(`document.querySelector("h1")?.textContent === "Posts"`)
	c.sleep(300 * time.Millisecond)
	if got := c.evaluate(`e2eRenders.join(",")`); got != `"browser"` {
		t.Errorf("the next navigation: renders %s, want browser", got)
	}
	if got := c.evaluate(`globalThis.e2eErrors.join(" | ")`); got != `""` {
		t.Errorf("the page reported: %s", got)
	}
}

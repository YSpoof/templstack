package uitest

import (
	"context"
	"net/http"
	"net/http/httptest"
	"regexp"

	"github.com/yspoof/templstack/ui/internal/link"
)

// HasView reports whether the page of pattern, as its route tree lists the
// page (/posts/{id}), passed the page check: its view exists; templstack
// generate -explain says why not. The tree is the one the client's handler
// hands the page's address to (pageTree). It fails the test when that tree
// has no page of pattern.
func (c *Client) HasView(pattern string) bool {
	c.t.Helper()
	trees, has := link.HasView(c.pageTree(pattern), pattern)
	c.onePage("uitest.HasView", trees, pattern)
	return has
}

// RendersInBrowser reports whether a navigation to the page of pattern, as
// its route tree lists the page (/posts/{id}), may be rendered in the
// browser: its tree's pages.js names the page's view, which it does only
// once ui.ServerNavigation(false) turned views on, for a page with a view
// (HasView). The tree is HasView's; it fails the test as HasView does.
func (c *Client) RendersInBrowser(pattern string) bool {
	c.t.Helper()
	trees, renders := link.RendersInBrowser(c.pageTree(pattern), pattern)
	c.onePage("uitest.RendersInBrowser", trees, pattern)
	return renders
}

// wildcard matches a wildcard of a page pattern, {} or {...} as the page
// list writes them, or a route's {id} or {rest...}.
var wildcard = regexp.MustCompile(`\{[^{}/]*\}`)

// pageTree returns the route tree whose handler the client's handler hands
// an address of the page of pattern to (each wildcard a segment x), or nil
// when it reaches none: a request with a probe (link.Probe), which ends as
// the tree's handler marks it as its own, before its middleware, browser
// files and pages run. Nil asks every registered tree; a pattern that
// gives no address is one of no page, and no request is made of it.
func (c *Client) pageTree(pattern string) (t *link.Tree) {
	address := wildcard.ReplaceAllString(pattern, "x")
	if !isPath(address) {
		return nil
	}
	probe := &link.Probe{}
	r := c.newRequest(context.WithValue(context.Background(), link.ProbeKey{}, probe), http.MethodGet, address, nil)
	defer func() {
		if v := recover(); v != nil && v != probe {
			panic(v)
		}
		t = probe.Tree
	}()
	c.h.ServeHTTP(httptest.NewRecorder(), r)
	return nil
}

// onePage fails the test for caller unless exactly one route tree has a
// page of pattern: trees of them were asked about (pageTree).
func (c *Client) onePage(caller string, trees int, pattern string) {
	c.t.Helper()
	switch {
	case trees == 0:
		c.t.Fatalf("%s: no route tree has a page %q", caller, pattern)
	case trees > 1:
		c.t.Fatalf("%s: %d route trees have a page %q, and the client's handler hands its address to none: make the client of one tree's Handler", caller, trees, pattern)
	}
}

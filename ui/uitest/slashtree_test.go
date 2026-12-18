package uitest

import (
	"bytes"
	"net/http"
	"strings"
	"testing"

	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/ui"
	"github.com/yspoof/templstack/ui/uitest/internal/slashed"
	"github.com/yspoof/templstack/ui/uitest/internal/slashed/items"
	"github.com/yspoof/templstack/ui/uitest/internal/slashed/pub"
)

// slashPatterns are the patterns of the pages of the tree slashed, as its
// route tree lists them; the fixture's tree has / and /members too.
var slashPatterns = []string{"/", "/members", "/pub", "/members/login", "/items/{id}", "/files/{path...}"}

// The path values the server hands a page at a slash address are the
// values without the slash, the ones the endpoint gets as arguments: the
// page at /items/7/ reads the detail of 7 and the rest page at
// /files/a/b/ two segments, embedded as the endpoint answers them, and
// the page data request and the view navigation there answer the same
// items. The page sees the address as sent; a read of the data request
// sees the endpoint's request, no path value.
func TestSlashTreePathValues(t *testing.T) {
	withPageData(t)
	c := New(t, slashed.Handler())
	page := c.Get("/items/7/")
	endpoint := c.Resource(items.Detail, 7)
	if got, ok := Embedded[string](page, items.Detail, 7); page.Status != http.StatusOK || !ok || got != Value[string](endpoint) {
		t.Errorf("GET /items/7/: %d %q %t, the endpoint's %q", page.Status, got, ok, endpoint.Body)
	}
	if got, ok := Embedded[string](page, items.Where); !ok || got != "/items/7/ 7" {
		t.Errorf("the page's request: %q %t", got, ok)
	}
	a := c.PageData("/items/7/", Read(items.Detail, 7), Read(items.Where))
	if a.Status != http.StatusOK || !bytes.Equal(a.Item(0).item, endpoint.item) || Value[string](a.Item(1)) != Value[string](c.Resource(items.Where)) {
		t.Errorf("page data /items/7/: %d %q", a.Status, a.Body)
	}
	if nav := c.ViewNavigate(c.Navigate("/items/7/"), "/items/7/", Read(items.Detail, 7)); nav.Status != http.StatusOK || !strings.Contains(nav.Body, `"the detail of item 7"`) {
		t.Errorf("view navigation /items/7/: %d\n%s", nav.Status, nav.Body)
	}
	for path, n := range map[string]int{"/files/a/b/": 2, "/files/": 0} {
		page := c.Get(path)
		got, ok := Embedded[string](page, items.Detail, n)
		if page.Status != http.StatusOK || !ok || got != Value[string](c.Resource(items.Detail, n)) {
			t.Errorf("GET %s: %d %q %t\n%s", path, page.Status, got, ok, page.Body)
		}
		if a := c.PageData(path, Read(items.Detail, n)); a.Status != http.StatusOK || Value[string](a.Item(0)) != got {
			t.Errorf("page data %s: %d %q", path, a.Status, a.Body)
		}
	}
	if clean := c.Get("/files/a/b/").Clean(); !strings.Contains(clean, "<li>a</li><li>b</li>") || !strings.Contains(clean, "<p>2 segments</p>") {
		t.Errorf("GET /files/a/b/:\n%s", clean)
	}
}

// withoutPageToken returns body with its render's token replaced.
func withoutPageToken(body string) string {
	return strings.ReplaceAll(body, render.PageToken(body), "TOKEN")
}

// With the default (ui.ServerNavigation(true)) a slash tree is as before
// its views navigated: its pages.js names no view and does not say that
// its addresses end in a slash, no page renders in the browser though
// each has a view, the page data request and the view navigation at a
// slash address are a POST to a page without a form (405, no data), the
// other form still gets the 308, and the pages write the same bytes
// before and after views were on.
func TestSlashTreeDefaultMode(t *testing.T) {
	c := New(t, slashed.Handler())
	if _, list := pagesFile(t, c, "/"); strings.Contains(list, "views") || strings.Contains(list, "slash") {
		t.Errorf("pages.js:\n%s", list)
	}
	for _, pattern := range slashPatterns {
		if !c.HasView(pattern) || c.RendersInBrowser(pattern) {
			t.Errorf("%s: view %t, rendered in the browser %t", pattern, c.HasView(pattern), c.RendersInBrowser(pattern))
		}
	}
	paths := []string{"/", "/pub/", "/members/login/", "/items/7/", "/files/a/b/"}
	before := map[string]string{}
	for _, path := range paths {
		before[path] = withoutPageToken(c.Get(path).Body)
	}
	member := New(t, slashed.Handler())
	member.SetCookie("role", "member")
	screen := member.Navigate("/pub/")
	for _, path := range paths[1:] {
		reads := []PageRead{Read(pub.Notes), Read(items.Detail, 7)}
		for kind, a := range map[string]*Answer{"page data": member.PageData(path, reads...), "view navigation": member.ViewNavigate(screen, path, reads...)} {
			if a.Status != http.StatusMethodNotAllowed || a.Header.Get("Allow") != "GET, HEAD" || noneOf(a.Body, nil) != "" || a.Header.Get("X-Templstack-View") != "" {
				t.Errorf("%s %s: %d %v %q", kind, path, a.Status, a.Header, a.Body)
			}
		}
		short := strings.TrimSuffix(path, "/")
		if a := member.PageData(short, reads...); a.Status != http.StatusPermanentRedirect || a.Redirect() != path || noneOf(a.Body, nil) != "" {
			t.Errorf("page data %s: %d to %q %q", short, a.Status, a.Redirect(), a.Body)
		}
	}
	ui.ServerNavigation(false)
	ui.ServerNavigation(true)
	for _, path := range paths {
		if after := withoutPageToken(c.Get(path).Body); after != before[path] {
			t.Errorf("GET %s:\n%s\nbefore:\n%s", path, after, before[path])
		}
	}
	// Views on, the list names them and the form of the addresses.
	withPageData(t)
	_, list := pagesFile(t, c, "/")
	for _, want := range []string{`"/pub":"view-`, `"/items/{}":"view-`, `"/files/{...}":"view-`, "\nexport const slash = true;\n"} {
		if !strings.Contains(list, want) {
			t.Errorf("views on: pages.js lacks %s:\n%s", want, list)
		}
	}
}

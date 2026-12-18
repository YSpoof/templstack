package uitest

import (
	"net/http"
	"regexp"
	"strings"
	"testing"

	"github.com/yspoof/templstack/internal/routes/testdata/golden/realerrorpage"
	"github.com/yspoof/templstack/ui"
	"github.com/yspoof/templstack/ui/uitest/internal/owned"
)

// marks matches the comments of a render, which mark its page region and
// differ by request.
var marks = regexp.MustCompile(`<!--.*?-->`)

// refusing is a stand-in that answers every request with ui.ErrorPage 404
// instead of handing it on, as a guard of the application would.
func refusing(http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { ui.ErrorPage(w, r, http.StatusNotFound) })
}

// The view navigation of a guarded page runs past the guards as the page's
// other requests do (TestPastGuards has the document load and the
// navigation in place): the guard answers first for the plain client, the
// function's own refusal shows for another viewer, and the owner gets the
// frame document with the read's result.
func TestPastGuardsViewNavigation(t *testing.T) {
	withPageData(t)
	c := New(t, owned.Handler())
	ann := c.PastGuards(as(owned.Owner))
	from := ann.Get("/")
	if from.Status != http.StatusOK {
		t.Fatalf("the page on screen: %d %q", from.Status, from.Body)
	}
	if a := c.ViewNavigate(from, "/note", Read(owned.Note)); a.Status != http.StatusUnauthorized || a.Viewed() {
		t.Errorf("anonymous: %d %q", a.Status, a.Body)
	}
	bob := c.PastGuards(as("bob"))
	if a, nav := bob.ViewNavigate(from, "/note", Read(owned.Note)), bob.Navigate("/note"); a.Status != http.StatusNotFound || a.Viewed() || a.Body != nav.Body {
		t.Errorf("another viewer: %d %q, its navigation %d %q", a.Status, a.Body, nav.Status, nav.Body)
	}
	a := ann.ViewNavigate(from, "/note", Read(owned.Note))
	if a.Status != http.StatusOK || !a.Viewed() || Value[string](a.Item(0)) != "the owner's note" {
		t.Errorf("the owner: %d %v %q", a.Status, a.Viewed(), a.Body)
	}
}

// A stand-in that answers with ui.ErrorPage itself, instead of handing on,
// is answered with an error page and the status wherever it stands: a
// document load, a navigation in place, a path that names no page, with no
// panic whatever the depth of the directory. Behind an endpoint's chain it
// is the plain status, no HTML where the client reads data.
func TestPastGuardsStandInErrorPage(t *testing.T) {
	c := New(t, realerrorpage.Handler()).PastGuards(refusing)
	for _, path := range []string{"/", "/admin", "/admin/reports", "/admin/stats", "/admin/nothing", "/nothing"} {
		for kind, get := range map[string]func(string) *Answer{"document load": c.Get, "navigation": c.Navigate} {
			a := get(path)
			if a.Status != http.StatusNotFound || !strings.Contains(marks.ReplaceAllString(a.Body, ""), " oops 404</") {
				t.Errorf("%s %s: %d %q", kind, path, a.Status, a.Body)
			}
		}
	}
	if a := c.Get("/"); marks.ReplaceAllString(a.Body, "") != "<root>root oops 404</root>" {
		t.Errorf("at the root: %q", a.Body)
	}
	o := New(t, owned.Handler()).PastGuards(refusing)
	for name, a := range map[string]*Answer{
		"call":     o.Call(owned.Rename, "x"),
		"resource": o.Resource(owned.Note),
	} {
		if a.Status != http.StatusNotFound || a.Body != "404 page not found\n" || a.Header.Get("Content-Type") != "text/plain; charset=utf-8" {
			t.Errorf("%s: %d %v %q", name, a.Status, a.Header, a.Body)
		}
	}
}

// A real guard's ui.ErrorPage is not reached past the guards: the stand-in
// replaced the chain, so the request the guard would refuse reaches the
// page, whose own answer shows; the plain client gets the guard's.
func TestPastGuardsSkipsTheGuardsErrorPage(t *testing.T) {
	for _, k := range []struct{ guard, path, page string }{
		{"root", "/", "<root>home</root>"},
		{"admin", "/admin", "<root><admin>admin</admin></root>"},
		{"tools", "/admin/stats", "<root><admin><tools>stats</tools></admin></root>"},
	} {
		c := New(t, realerrorpage.Handler())
		c.Header.Set("X-Refuse", k.guard)
		plain, past := c.Get(k.path), c.PastGuards(as("x")).Get(k.path)
		if plain.Status != http.StatusNotFound || !strings.Contains(plain.Body, k.guard+" oops 404") {
			t.Errorf("%s, plain client: %d %q", k.guard, plain.Status, plain.Body)
		}
		if got := marks.ReplaceAllString(past.Body, ""); past.Status != http.StatusOK || got != k.page {
			t.Errorf("%s, past the guards: %d %q, want %q", k.guard, past.Status, got, k.page)
		}
	}
}

// An unknown path under a guarded directory is answered with the tree's
// 404 page past the guards as without them, the guard's answer aside: the
// error page of the deepest directory the path is under, its layouts, 404.
func TestPastGuardsUnknownPath(t *testing.T) {
	plain := New(t, realerrorpage.Handler())
	past := plain.PastGuards(as("x"))
	for path, want := range map[string]string{
		"/nothing":       "<root>root oops 404</root>",
		"/admin/nothing": "<root><admin>admin oops 404</admin></root>",
	} {
		for kind, send := range map[string]func(*Client, string) *Answer{
			"document load": (*Client).Get,
			"navigation":    (*Client).Navigate,
		} {
			a, b := send(plain, path), send(past, path)
			if a.Status != http.StatusNotFound || b.Status != http.StatusNotFound || marks.ReplaceAllString(a.Body, "") != want || marks.ReplaceAllString(b.Body, "") != want {
				t.Errorf("%s %s: without %d %q, past the guards %d %q, want %q", kind, path, a.Status, a.Body, b.Status, b.Body, want)
			}
		}
	}
	o := New(t, owned.Handler())
	if a := o.Get("/nothing"); a.Status != http.StatusUnauthorized {
		t.Errorf("a guard's tree, plain client: %d %q", a.Status, a.Body)
	}
	if a := o.PastGuards(as(owned.Owner)).Get("/nothing"); a.Status != http.StatusNotFound || a.Body != "404 page not found\n" {
		t.Errorf("a guard's tree, past the guards: %d %q", a.Status, a.Body)
	}
}

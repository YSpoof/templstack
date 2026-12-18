package uitest

import (
	"net/http"
	"strings"
	"testing"

	"github.com/yspoof/templstack/ui/uitest/internal/slasherr"
)

// In a tree whose addresses end in a slash, a guard that answers with
// ui.ErrorPage, at the root and in the directory admin, is answered with
// the error page of its own directory inside the layouts at and above it,
// never one below, with the status and the page marker, whether the page
// is loaded as a document, navigated to in place or as a view navigation;
// a path that names no page, below admin, gets the same.
func TestErrorPageInASlashTree(t *testing.T) {
	withPageData(t)
	base := New(t, slasherr.Handler())
	from := base.Get("/")
	if from.Status != http.StatusOK {
		t.Fatalf("the page on screen: %d", from.Status)
	}
	for _, k := range []struct {
		guard, path string
		has, hasNot []string
	}{
		{"root", "/", []string{"root layout", "root error 404"}, []string{"admin"}},
		{"root", "/admin/", []string{"root layout", "root error 404"}, []string{"admin"}},
		{"root", "/admin/nothing/", []string{"root layout", "root error 404"}, []string{"admin"}},
		{"admin", "/admin/", []string{"root layout", "admin layout", "admin error 404"}, []string{"root error"}},
		{"admin", "/admin/nothing/", []string{"root layout", "admin layout", "admin error 404"}, []string{"root error"}},
	} {
		c := base.With(t)
		c.Header.Set("X-Refuse", k.guard)
		answers := map[string]*Answer{"document load": c.Get(k.path), "navigation in place": c.Navigate(k.path)}
		if !strings.HasSuffix(k.path, "/nothing/") {
			answers["view navigation"] = c.ViewNavigate(from, k.path)
		}
		for kind, a := range answers {
			what := k.guard + " at " + k.path + ", " + kind
			if a.Status != http.StatusNotFound || a.Header.Get("X-Templstack-Page") == "" || a.Viewed() {
				t.Errorf("%s: %d %v", what, a.Status, a.Header)
			}
			for _, s := range k.has {
				if !strings.Contains(a.Body, s) {
					t.Errorf("%s: no %q in\n%s", what, s, a.Body)
				}
			}
			for _, s := range k.hasNot {
				if strings.Contains(a.Body, s) {
					t.Errorf("%s: %q in\n%s", what, s, a.Body)
				}
			}
		}
	}
}

// The view navigation to a path that names no page, which has no view
// to render, gets the guard's error page in place, as the view navigation
// to a page of the directory does: the same answer, whichever guard
// refuses.
func TestErrorPageViewNavigationToNoPageInASlashTree(t *testing.T) {
	withPageData(t)
	base := New(t, slasherr.Handler())
	from := base.Get("/")
	for _, guard := range []string{"root", "admin"} {
		c := base.With(t)
		c.Header.Set("X-Refuse", guard)
		page, nothing := c.ViewNavigate(from, "/admin/"), c.ViewNavigate(from, "/admin/nothing/")
		if nothing.Status != http.StatusNotFound || nothing.Viewed() || !strings.Contains(nothing.Body, guard+" error 404") ||
			page.Status != nothing.Status || alikeDrawn.ReplaceAllString(page.Body, "") != alikeDrawn.ReplaceAllString(nothing.Body, "") {
			t.Errorf("%s: %d %q\nthe page: %d %q", guard, nothing.Status, nothing.Body, page.Status, page.Body)
		}
	}
}

// A guard's refusal answers the address without the slash as a path that
// names no page: the redirect to the slash form comes behind the guard,
// as a path's 404 does; a request the guard hands on gets it.
func TestErrorPageSlashRedirectBehindTheGuard(t *testing.T) {
	c := New(t, slasherr.Handler())
	c.Header.Set("X-Refuse", "admin")
	for _, pair := range [][2]*Answer{{c.Get("/admin"), c.Get("/admin/nothing")}, {c.Navigate("/admin"), c.Navigate("/admin/nothing")}} {
		if a, want := pair[0], pair[1]; a.Status != http.StatusNotFound || alikeDrawn.ReplaceAllString(a.Body, "") != alikeDrawn.ReplaceAllString(want.Body, "") {
			t.Errorf("refused: %d %v %q", a.Status, a.Header, a.Body)
		}
	}
	c.Header.Del("X-Refuse")
	if a := c.Get("/admin"); a.Status != http.StatusPermanentRedirect || a.Header.Get("Location") != "/admin/" {
		t.Errorf("document load: %d %v", a.Status, a.Header)
	}
	if a := c.Navigate("/admin"); a.Status != http.StatusNoContent || a.Redirect() != "/admin/" {
		t.Errorf("navigation in place: %d %v", a.Status, a.Header)
	}
}

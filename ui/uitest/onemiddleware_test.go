package uitest

import (
	"net/http"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/yspoof/templstack/ui"
	"github.com/yspoof/templstack/ui/uitest/internal/owned"
	"github.com/yspoof/templstack/ui/uitest/internal/slasherr"
)

// seen is what membership saw of the requests it ran for, any of them a
// page data request or a view navigation (a read of the page behind its
// resource's chain is neither), and how often its OncePerRequest function
// ran.
type seen struct {
	data, view bool
	once       atomic.Int32
}

// onceKey is the key of membership's OncePerRequest.
type onceKey struct{}

// membership is a middleware under test, of the kind docs/testingguards.md
// shows: an anonymous visitor gets ui.ErrorPage 404; a member is the
// viewer, gets the cookie seen, and a view navigation is answered with the
// whole page.
func membership(s *seen) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			view := ui.IsViewNavigation(r)
			s.data, s.view = s.data || ui.IsDataRequest(r), s.view || view
			ui.OncePerRequest(r.Context(), onceKey{}, func() bool { s.once.Add(1); return true })
			name := ui.Cookie(r.Context(), "user")
			if name == "" {
				ui.ErrorPage(w, r, http.StatusNotFound)
				return
			}
			if view {
				ui.AnswerWithPage(r.Context())
			}
			ui.SetCookie(r.Context(), "seen", "1", time.Hour)
			next.ServeHTTP(w, r.WithContext(owned.WithViewer(r.Context(), name)))
		})
	}
}

// handing returns mw with what it hands on recorded in *handed: the
// recorder closure docs/testingguards.md shows.
func handing(mw func(http.Handler) http.Handler, handed **http.Request) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return mw(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { *handed = r; next.ServeHTTP(w, r) }))
	}
}

// One middleware run past the guards, alone, on a routed request of each
// kind: the helpers that need a request the tree serves tell its kind, it
// hands on with the viewer in the context, which the declaration reads,
// and its cookie is in the answer.
func TestOneMiddlewareEveryKind(t *testing.T) {
	withPageData(t)
	edit := url.Values{"Title": {"new"}}
	for _, k := range []struct {
		kind       string
		send       func(c *Client) *Answer
		want       int
		data, view bool
	}{
		{"document load", func(c *Client) *Answer { return c.Get("/") }, http.StatusOK, false, false},
		{"navigation", func(c *Client) *Answer { return c.Navigate("/note") }, http.StatusOK, false, false},
		{"view navigation", func(c *Client) *Answer { return c.ViewNavigate(c.Get("/"), "/note", Read(owned.Note)) }, http.StatusOK, true, true},
		{"page data", func(c *Client) *Answer { return c.PageData("/note", Read(owned.Note)) }, http.StatusOK, true, false},
		{"form", func(c *Client) *Answer { return c.Submit("/", owned.Edit, edit, InPlace()) }, http.StatusNoContent, false, false},
		{"resource", func(c *Client) *Answer { return c.Resource(owned.Note) }, http.StatusOK, false, false},
		{"call", func(c *Client) *Answer { return c.Call(owned.Rename, "new") }, http.StatusOK, false, false},
	} {
		t.Run(k.kind, func(t *testing.T) {
			s := &seen{}
			var handed *http.Request
			c := New(t, owned.Handler()).PastGuards(handing(membership(s), &handed))
			c.SetCookie("user", owned.Owner)
			a := k.send(c)
			if a.Status != k.want {
				t.Fatalf("%d %q", a.Status, a.Body)
			}
			if s.data != k.data || s.view != k.view {
				t.Errorf("IsDataRequest %v, IsViewNavigation %v", s.data, s.view)
			}
			if handed == nil || owned.Viewer(handed.Context()) != owned.Owner {
				t.Errorf("handed on: %v", handed)
			}
			if c.Cookie("seen") != "1" {
				t.Errorf("the middleware's cookie is not in the answer: %v", a.Header.Values("Set-Cookie"))
			}
		})
	}
}

// AnswerWithPage makes the answer to a view navigation the whole page, no
// frame document. On a page data request the stand-in runs for the page,
// then again for its read behind the resource's chain: OncePerRequest runs
// its function once.
func TestOneMiddlewareViewNavigationAndOnce(t *testing.T) {
	withPageData(t)
	s := &seen{}
	var runs atomic.Int32
	counting := func(next http.Handler) http.Handler {
		runs.Add(1)
		return membership(s)(next)
	}
	c := New(t, owned.Handler()).PastGuards(counting)
	c.SetCookie("user", owned.Owner)
	a := c.ViewNavigate(c.Get("/"), "/note", Read(owned.Note))
	if a.Status != http.StatusOK || a.Viewed() || !strings.Contains(a.Clean(), `<p class="note">the owner's note</p>`) {
		t.Errorf("not the whole page: %d %v %q", a.Status, a.Viewed(), a.Clean())
	}
	runs.Store(0)
	s.once.Store(0)
	if a := c.PageData("/note", Read(owned.Note)); a.Status != http.StatusOK || Value[string](a.Item(0)) != "the owner's note" {
		t.Fatalf("page data: %d %q", a.Status, a.Body)
	}
	if runs.Load() != 2 || s.once.Load() != 1 {
		t.Errorf("the stand-in ran %d times, the function of OncePerRequest %d", runs.Load(), s.once.Load())
	}
}

// An anonymous visitor gets the error page of the innermost directory with
// middleware at or above the page, whichever of the chain's middleware the
// stand-in stands for, and the middleware hands nothing on; behind an
// endpoint's chain, the plain status.
func TestOneMiddlewareErrorPage(t *testing.T) {
	s := &seen{}
	var handed *http.Request
	c := New(t, slasherr.Handler()).PastGuards(handing(membership(s), &handed))
	for path, want := range map[string]string{"/": "root error 404", "/admin/": "admin error 404"} {
		for kind, send := range map[string]func(string) *Answer{"document load": c.Get, "navigation": c.Navigate} {
			if a := send(path); a.Status != http.StatusNotFound || !strings.Contains(a.Body, want) {
				t.Errorf("%s %s: %d %q", kind, path, a.Status, a.Body)
			}
		}
	}
	plain := New(t, owned.Handler()).PastGuards(handing(membership(s), &handed))
	if a := plain.Resource(owned.Note); a.Status != http.StatusNotFound || strings.Contains(a.Body, "<") {
		t.Errorf("resource: %d %q", a.Status, a.Body)
	}
	if handed != nil {
		t.Errorf("handed on for an anonymous visitor: %v", handed.URL)
	}
}

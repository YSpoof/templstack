package uitest

import (
	"net/http"
	"net/url"
	"strings"
	"sync"
	"testing"

	"github.com/yspoof/templstack/ui"
	"github.com/yspoof/templstack/ui/uitest/internal/owned"
)

// seenLog is the predicates' answers a middleware recorded, in order, as
// "METHOD path dv": d for IsDataRequest, v for IsViewNavigation, - for
// false.
type seenLog struct {
	mu    sync.Mutex
	lines []string
}

// record adds what the predicates say of r under label.
func (l *seenLog) record(label string, r *http.Request) {
	mark := func(yes bool, c string) string {
		if yes {
			return c
		}
		return "-"
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	l.lines = append(l.lines, label+" "+mark(ui.IsDataRequest(r), "d")+mark(ui.IsViewNavigation(r), "v"))
}

// take returns the lines recorded since the last take.
func (l *seenLog) take() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	got := strings.Join(l.lines, "; ")
	l.lines = nil
	return got
}

// wrapped returns a middleware to wrap around a tree's Handler(): it
// records what the predicates say of each request before the framework's
// checks ran, then hands it on.
func (l *seenLog) wrapped(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		l.record(r.Method+" "+r.URL.Path, r)
		h.ServeHTTP(w, r)
	})
}

// IsDataRequest and IsViewNavigation in a middleware wrapped around the
// tree's Handler(), before the framework's checks and the routing ran
// (docs/middleware.md): with ServerNavigation(false) set the page data
// request, however it came, is a data request and nothing is a view
// navigation, which needs the route's view; with the default neither is
// true for any request. Only the method and the data header decide: a POST
// to a page with X-Templstack-Data: 1 is a data request even where the
// framework then refuses it, so the predicate alone is no proof of origin.
func TestPredicatesWrappedAroundTheHandler(t *testing.T) {
	for _, k := range []struct {
		name string
		off  bool
		want [6]string
		// cross is the status of the cross-site request: the framework's
		// 403 where the page data request is served, else the page's 405
		// for a POST without a form.
		cross int
	}{
		{"ServerNavigation(false)", true, [6]string{
			"GET /note --", "GET /note --", "POST /note d-", "POST /note d-", "POST / --", "POST /note d-",
		}, http.StatusForbidden},
		{"the default", false, [6]string{
			"GET /note --", "GET /note --", "POST /note --", "POST /note --", "POST / --", "POST /note --",
		}, http.StatusMethodNotAllowed},
	} {
		t.Run(k.name, func(t *testing.T) {
			ui.ServerNavigation(!k.off)
			t.Cleanup(func() { ui.ServerNavigation(true) })
			var seen seenLog
			c := New(t, seen.wrapped(owned.Handler()))
			ann := c.PastGuards(as(owned.Owner))
			screen := ann.Get("/")
			if screen.Status != http.StatusOK {
				t.Fatalf("the page on screen: %d %q", screen.Status, screen.Body)
			}
			seen.take()
			got := [6]string{}
			ann.Get("/note")
			got[0] = seen.take()
			ann.Navigate("/note")
			got[1] = seen.take()
			ann.PageData("/note", Read(owned.Note))
			got[2] = seen.take()
			ann.ViewNavigate(screen, "/note", Read(owned.Note))
			got[3] = seen.take()
			ann.Submit("/", owned.Edit, url.Values{"Title": {"x"}}, InPlace())
			got[4] = seen.take()
			evil := c.From("https://evil.example").PastGuards(as(owned.Owner))
			cross := evil.PageData("/note", Read(owned.Note))
			got[5] = seen.take()
			if got != k.want {
				t.Errorf("the wrapper saw\n%q\nwant\n%q", got, k.want)
			}
			if cross.Status != k.cross {
				t.Errorf("the cross-site page data request: %d %q, want %d", cross.Status, cross.Body, k.cross)
			}
		})
	}
}

// In a resource's chain, run for a read of a page data request or of a view
// navigation, both predicates are false: that request is the endpoint's;
// the page's chain sees the page data request as one and the view
// navigation as both. A GET of the page sees neither in its chain.
func TestPredicatesInTheChainsOfABatch(t *testing.T) {
	withPageData(t)
	var seen seenLog
	stand := func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			chain := "page"
			if strings.HasPrefix(r.URL.Path, "/_templstack/") {
				chain = "resource"
			}
			seen.record(chain, r)
			as(owned.Owner)(next).ServeHTTP(w, r)
		})
	}
	c := New(t, owned.Handler()).PastGuards(stand)
	screen := c.Get("/")
	seen.take()
	for _, k := range []struct {
		name string
		send func() *Answer
		want string
	}{
		{"page", func() *Answer { return c.Get("/note") }, "page --"},
		{"GET navigation", func() *Answer { return c.Navigate("/note") }, "page --"},
		{"page data request", func() *Answer { return c.PageData("/note", Read(owned.Note)) }, "page d-; resource --"},
		{"view navigation", func() *Answer { return c.ViewNavigate(screen, "/note", Read(owned.Note)) }, "page dv; resource --"},
		{"the resource's endpoint", func() *Answer { return c.Resource(owned.Note) }, "resource --"},
	} {
		if a := k.send(); a.Status != http.StatusOK {
			t.Errorf("%s: %d %q", k.name, a.Status, a.Body)
		}
		if got := seen.take(); got != k.want {
			t.Errorf("%s: %q, want %q", k.name, got, k.want)
		}
	}
}

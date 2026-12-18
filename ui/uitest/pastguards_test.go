package uitest

import (
	"net/http"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/yspoof/templstack/ui/uitest/internal/owned"
)

// as returns the stand-in of the fixture owned's Guard for the viewer
// name: it puts name where Guard puts its member, and refuses nobody.
func as(name string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			next.ServeHTTP(w, r.WithContext(owned.WithViewer(r.Context(), name)))
		})
	}
}

// The guard answers first for every visitor the functions refuse, with the
// plain client; past the guards, as a viewer who is not the owner, each
// function's own check answers 404, and as the owner each one answers. The
// stand-in counts as the chain that ran: the page past the guards places
// its shard, which the guard keeps.
func TestPastGuards(t *testing.T) {
	withPageData(t)
	c := New(t, owned.Handler())
	member := New(t, owned.Handler())
	member.SetCookie("user", "bob")
	page := c.PastGuards(as(owned.Owner)).Get("/")
	if page.Status != http.StatusOK || !strings.Contains(page.Body, `<p class="card">the owner's card</p>`) {
		t.Fatalf("the page past the guards as the owner: %d %q", page.Status, page.Body)
	}
	card := page.Shard(owned.Card, 1)
	edit := url.Values{"Title": {"new"}}
	reach := map[string]func(c *Client) int{
		"resource": func(c *Client) int { return c.Resource(owned.Note).Status },
		"by name":  func(c *Client) int { return c.ResourceByName("owned.note").Status },
		"call":     func(c *Client) int { return c.Call(owned.Rename, "new").Status },
		"form":     func(c *Client) int { return c.Submit("/", owned.Edit, edit, InPlace()).Status },
		"shard":    func(c *Client) int { return c.Refresh(card).Status },
		"page data": func(c *Client) int {
			a := c.PageData("/note", Read(owned.Note))
			if a.Status != http.StatusOK {
				return a.Status
			}
			return a.Item(0).Status
		},
		"page":     func(c *Client) int { return c.Get("/").Status },
		"navigate": func(c *Client) int { return c.Navigate("/note").Status },
	}
	for name, reach := range reach {
		for _, k := range []struct {
			who    string
			client *Client
			want   int
		}{
			{"anonymous", c, http.StatusUnauthorized},
			{"a visitor the guard refuses", member, http.StatusUnauthorized},
			{"past the guards as another viewer", c.PastGuards(as("bob")), http.StatusNotFound},
			{"past the guards as the owner", c.PastGuards(as(owned.Owner)), http.StatusOK},
		} {
			want := k.want
			if want == http.StatusOK && name == "form" {
				want = http.StatusNoContent // a stay
			}
			if got := reach(k.client); got != want {
				t.Errorf("%s, %s: %d, want %d", name, k.who, got, want)
			}
		}
	}
	ann := c.PastGuards(as(owned.Owner))
	if got := Value[string](ann.Resource(owned.Note)); got != "the owner's note" {
		t.Errorf("the owner's note: %q", got)
	}
	if got := Value[string](ann.Call(owned.Rename, "new")); got != "renamed new" {
		t.Errorf("the owner's call: %q", got)
	}
	if got := Value[string](ann.PageData("/note", Read(owned.Note)).Item(0)); got != "the owner's note" {
		t.Errorf("the owner's page data: %q", got)
	}
	if a := ann.Refresh(card); a.Clean() != `<p class="card">the owner's card</p>` {
		t.Errorf("the owner's shard: %d %q", a.Status, a.Clean())
	}
}

// Past the guards, the origin check still runs: a request from another
// site is refused 403 before the stand-in, and the stand-in never runs.
func TestPastGuardsKeepsTheOriginCheck(t *testing.T) {
	var ran atomic.Int32
	counting := func(next http.Handler) http.Handler {
		ran.Add(1)
		return as(owned.Owner)(next)
	}
	evil := New(t, owned.Handler()).PastGuards(counting).From("https://evil.example")
	if a := evil.Call(owned.Rename, "new"); a.Status != http.StatusForbidden {
		t.Errorf("call: %d %q", a.Status, a.Body)
	}
	if a := evil.Resource(owned.Note); a.Status != http.StatusForbidden {
		t.Errorf("resource: %d %q", a.Status, a.Body)
	}
	if a := evil.Submit("/", owned.Edit, url.Values{"Title": {"new"}}, InPlace()); a.Status != http.StatusForbidden {
		t.Errorf("form: %d %q", a.Status, a.Body)
	}
	if n := ran.Load(); n != 0 {
		t.Errorf("the stand-in ran %d times for refused requests", n)
	}
}

// The copy changes nothing of the client it was made of, nor of a client
// made of the original with With or From afterwards; a With or From of the
// copy stays past the guards.
func TestPastGuardsIsACopy(t *testing.T) {
	c := New(t, owned.Handler())
	past := c.PastGuards(as(owned.Owner))
	for name, client := range map[string]*Client{"original": c, "With": c.With(t), "From": c.From("https://localhost")} {
		if a := client.Resource(owned.Note); a.Status != http.StatusUnauthorized {
			t.Errorf("%s: %d, want the guard's 401", name, a.Status)
		}
	}
	for name, client := range map[string]*Client{"copy": past, "With": past.With(t), "From": past.From("https://localhost")} {
		if a := client.Resource(owned.Note); a.Status != http.StatusOK {
			t.Errorf("%s of the copy: %d, want 200", name, a.Status)
		}
	}
	mustFail(t, func(ft testing.TB) { New(ft, owned.Handler()).PastGuards(nil) }, "uitest.PastGuards", "nil")
}

// No request from the network goes past the guards, whatever it carries:
// the stand-in is in the context of the requests a test makes, never in a
// header, a query, a cookie or a body.
func TestPastGuardsNotFromTheNetwork(t *testing.T) {
	c := New(t, owned.Handler())
	for _, name := range []string{
		"X-Templstack-Past-Guards", "X-Templstack-Stand-In", "X-Templstack-Test", "X-Templstack-Probe",
		"X-Past-Guards", "X-Stand-In", "Past-Guards", "Stand-In", "StandInKey", "X-Forwarded-User", "X-User", "X-Viewer",
	} {
		c.Header.Set(name, owned.Owner)
	}
	c.Header.Set("Authorization", "Bearer "+owned.Owner)
	c.SetCookie("viewer", owned.Owner)
	c.SetCookie("stand-in", "1")
	if a := c.Resource(owned.Note); a.Status != http.StatusUnauthorized {
		t.Errorf("resource: %d, want the guard's 401", a.Status)
	}
	if a := c.Call(owned.Rename, "new"); a.Status != http.StatusUnauthorized {
		t.Errorf("call: %d, want the guard's 401", a.Status)
	}
	r, _ := http.NewRequest(http.MethodGet, "/?past-guards=1&stand-in=1&viewer="+owned.Owner, nil)
	if a := c.Do(r); a.Status != http.StatusUnauthorized {
		t.Errorf("page: %d, want the guard's 401", a.Status)
	}
}

// Resources and ResourceByName find the tree through an application's
// recovery middleware without a panic reaching it: they ask with the tree
// probe, which the tree's handler answers 400.
func TestResourcesThroughRecovery(t *testing.T) {
	var panicked atomic.Bool
	h := owned.Handler()
	recovering := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if v := recover(); v != nil {
				panicked.Store(true)
				http.Error(w, "500 internal server error", http.StatusInternalServerError)
			}
		}()
		h.ServeHTTP(w, r)
	})
	c := New(t, recovering)
	if list := c.Resources(); len(list) != 1 || list[0].Name != "owned.note" {
		t.Errorf("resources: %+v", list)
	}
	if got := Value[string](c.PastGuards(as(owned.Owner)).ResourceByName("owned.note")); got != "the owner's note" {
		t.Errorf("by name: %q", got)
	}
	if panicked.Load() {
		t.Error("a panic reached the recovery middleware")
	}
}

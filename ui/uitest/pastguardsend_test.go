package uitest

import (
	"net/http"
	"sync/atomic"
	"testing"

	"github.com/yspoof/templstack/ui/uitest/internal/fixture"
	"github.com/yspoof/templstack/ui/uitest/internal/fixture/data/guarded"
)

// counting returns a stand-in that hands every request on and counts the
// requests it ran for.
func counting() (func(http.Handler) http.Handler, *atomic.Int32) {
	var ran atomic.Int32
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ran.Add(1)
			next.ServeHTTP(w, r)
		})
	}, &ran
}

// The check at the end of a test is made per client (per PastGuards call),
// not per request: a client that sends a request behind no directory's
// middleware, answered with a success, and another behind a chain, passes,
// whichever comes first, and the first request is not named. That is a
// known limit: the public request proved nothing of the stand-in, and the
// guarded one hides it.
func TestPastGuardsEndChecksTheClientNotEachRequest(t *testing.T) {
	for name, send := range map[string]func(c *Client){
		"public first": func(c *Client) {
			if a := c.Get("/data"); a.Status != http.StatusOK {
				t.Errorf("public: %d", a.Status)
			}
			c.Get("/data/guarded")
		},
		"guarded first": func(c *Client) {
			c.Get("/data/guarded")
			if a := c.Get("/data"); a.Status != http.StatusOK {
				t.Errorf("public: %d", a.Status)
			}
		},
	} {
		stand, ran := counting()
		if got := end(t, func(tb testing.TB) { send(New(tb, fixture.App()).PastGuards(stand)) }); got != "" {
			t.Errorf("%s: %q", name, got)
		}
		if n := ran.Load(); n != 1 {
			t.Errorf("%s: the stand-in ran %d times, want once, for the guarded path alone", name, n)
		}
	}
}

// A client past the guards that made no request at all fails nothing.
func TestPastGuardsEndWithoutRequests(t *testing.T) {
	stand, ran := counting()
	if got := end(t, func(tb testing.TB) { New(tb, fixture.App()).PastGuards(stand) }); got != "" {
		t.Errorf("no request: %q", got)
	}
	if ran.Load() != 0 {
		t.Errorf("the stand-in ran %d times for no request", ran.Load())
	}
}

// A live connection is no request the check counts (it is not served
// through the client's request path), so a client used only for one has
// none answered and the check never fails, whether the stand-in ran for the
// connect or not: a live resource of a guarded directory is checked behind
// the stand-in when the connection opens, one of no chain is not.
func TestPastGuardsEndWithOnlyALiveConnection(t *testing.T) {
	onPage, ranOnPage := counting()
	behindChain, ranBehind := counting()
	noChain, ranNoChain := counting()
	got := end(t, func(tb testing.TB) {
		c := New(tb, fixture.App())
		page := c.PastGuards(onPage).Get("/data/guarded")
		if page.Status != http.StatusOK {
			t.Fatalf("the guarded page: %d %q", page.Status, page.Body)
		}
		live := c.PastGuards(behindChain).Live(page, ListeningAt(guarded.Tally, 1))
		live.Close()
		own := c.PastGuards(noChain).Live(c.Get("/live"), Listening(fixture.Visits))
		own.Close()
	})
	if got != "" {
		t.Errorf("a client used only for a live connection failed the test: %q", got)
	}
	if ranOnPage.Load() != 1 || ranBehind.Load() != 1 || ranNoChain.Load() != 0 {
		t.Errorf("the stand-ins ran %d (page), %d (live behind a chain), %d (live behind none) times, want 1, 1, 0", ranOnPage.Load(), ranBehind.Load(), ranNoChain.Load())
	}
}

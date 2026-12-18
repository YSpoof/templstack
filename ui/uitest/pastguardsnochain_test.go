package uitest

import (
	"fmt"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/yspoof/templstack/ui/uitest/internal/fixture"
	"github.com/yspoof/templstack/ui/uitest/internal/fixture/data"
)

// passing is a stand-in that hands every request on unchanged.
func passing(next http.Handler) http.Handler { return next }

// endT is a testing.TB that records Errorf and runs its cleanups at end,
// for a check made when a test ends. Fatalf fails t; any other method of
// testing.TB panics.
type endT struct {
	testing.TB
	t        *testing.T
	errors   []string
	cleanups []func()
}

func (e *endT) Helper()                      {}
func (e *endT) Cleanup(fn func())            { e.cleanups = append(e.cleanups, fn) }
func (e *endT) Fatalf(f string, args ...any) { e.t.Fatalf(f, args...) }
func (e *endT) Errorf(f string, args ...any) { e.errors = append(e.errors, fmt.Sprintf(f, args...)) }

// end runs fn with an endT, then its cleanups, and returns what they
// reported.
func end(t *testing.T, fn func(tb testing.TB)) string {
	e := &endT{t: t}
	fn(e)
	for _, fn := range slices.Backward(e.cleanups) {
		fn()
	}
	return strings.Join(e.errors, "\n")
}

// A client past the guards of which no request ran behind a directory's
// middleware, though one was answered with a success, fails the test at
// its end, naming the request: the stand-in never ran. A client whose
// requests were all refused before any chain (the origin check), or one
// request of which ran behind a chain, does not; each PastGuards call is
// checked alone, its With copies with it.
func TestPastGuardsBehindNoChain(t *testing.T) {
	withPageData(t)
	for name, send := range map[string]func(c *Client) *Answer{
		"page":      func(c *Client) *Answer { return c.Get("/data") },
		"navigate":  func(c *Client) *Answer { return c.Navigate("/data") },
		"page data": func(c *Client) *Answer { return c.PageData("/data", Read(data.Posts, 1)) },
		"resource":  func(c *Client) *Answer { return c.Resource(data.Posts, 1) },
	} {
		got := end(t, func(tb testing.TB) {
			if a := send(New(tb, fixture.App()).PastGuards(passing)); a.Status != http.StatusOK {
				t.Errorf("%s: %d %q", name, a.Status, a.Body)
			}
		})
		if !strings.Contains(got, "the stand-in never ran") || name != "resource" && !strings.Contains(got, " /data was answered") {
			t.Errorf("%s: %q", name, got)
		}
	}
	for name, send := range map[string]func(c *Client){
		"refused": func(c *Client) { c.From("https://evil.example").Resource(data.Posts, 1) },
		"behind a chain too": func(c *Client) {
			c.Get("/data")
			c.With(t).Get("/data/guarded")
		},
	} {
		if got := end(t, func(tb testing.TB) { send(New(tb, fixture.App()).PastGuards(passing)) }); got != "" {
			t.Errorf("%s: %q", name, got)
		}
	}
	got := end(t, func(tb testing.TB) {
		c := New(tb, fixture.App())
		c.PastGuards(passing).Get("/data/guarded")
		c.PastGuards(passing).Get("/data")
	})
	if strings.Count(got, "never ran") != 1 {
		t.Errorf("two calls: %q", got)
	}
}

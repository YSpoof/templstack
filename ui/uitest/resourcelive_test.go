package uitest

import (
	"slices"
	"testing"
	"testing/synctest"

	"github.com/yspoof/templstack/ui"
	"github.com/yspoof/templstack/ui/uitest/internal/fixture"
	"github.com/yspoof/templstack/ui/uitest/internal/fixture/data/guarded"
)

// pending returns how many frames of live wait to be read, once every
// goroutine of the bubble is blocked: call it in a testing/synctest bubble.
func pending(live *Live) int {
	synctest.Wait()
	return len(live.lines)
}

// Scenario "A live resource tells its pages": the page's table carries the
// generation of each live resource it shows; the connection lists them, and
// ui.Invalidate and ui.InvalidateFor reach it as resource frames, an
// invalidation of another audience or another resource not at all.
func TestLiveResource(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c := New(t, fixture.App())
		c.SetCookie("acct", "ann")
		live := c.Live(c.Get("/live"), Listening(fixture.Visits), Listening(fixture.Mine))
		if got, want := slices.Sorted(slices.Values(live.Resources())), []string{"fixture.mine", "fixture.visits"}; !slices.Equal(got, want) {
			t.Fatalf("kept %q, want %q", got, want)
		}
		if pending(live) != 0 {
			t.Fatalf("a frame waits at connect")
		}
		ui.Invalidate(fixture.Visits)
		if f := live.Next(); f.Kind != "resource" || f.Name != "fixture.visits" {
			t.Errorf("Invalidate: %+v", f)
		}
		ui.InvalidateFor(fixture.Mine, "bob")
		ui.InvalidateFor(fixture.Mine, "ann")
		if f := live.Next(); f.Kind != "resource" || f.Name != "fixture.mine" {
			t.Errorf("InvalidateFor ann: %+v", f)
		}
		if n := pending(live); n != 0 {
			t.Errorf("%d more frames: bob's invalidation reached ann", n)
		}
		live.Close()
	})
}

// A resource listed with a generation other than the server's current one
// is answered with one frame at connect: a page that saw an older state, or
// one told nothing of it (generation 0).
func TestLiveResourceStale(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c := New(t, fixture.App())
		page := c.Get("/live")
		ui.Invalidate(fixture.Visits)
		stale := c.Live(page, Listening(fixture.Visits))
		if f := stale.Next(); f.Kind != "resource" || f.Name != "fixture.visits" {
			t.Errorf("the page's generation is past: %+v", f)
		}
		if n := pending(stale); n != 0 {
			t.Errorf("%d more frames", n)
		}
		current := c.Live(c.Get("/live"), Listening(fixture.Visits))
		if n := pending(current); n != 0 {
			t.Errorf("%d frames for a current generation", n)
		}
		zero := c.Live(page, ListeningAt(fixture.Visits, 0))
		if f := zero.Next(); f.Kind != "resource" || f.Name != "fixture.visits" {
			t.Errorf("generation 0: %+v", f)
		}
	})
}

// A resource the visitor's middleware refuses is left out of the kept
// names, and answers no frame; the visitor it lets through gets the
// connection's frame for generation 0.
func TestLiveResourceRefused(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c := New(t, fixture.App())
		page := c.Get("/live")
		refused := c.Live(page, ListeningAt(guarded.Tally, 0))
		if got := refused.Resources(); got == nil || len(got) != 0 {
			t.Errorf("kept %#v, want none", got)
		}
		if n := pending(refused); n != 0 {
			t.Errorf("%d frames for a refused resource", n)
		}
		c.SetCookie("member", "1")
		member := c.Live(page, ListeningAt(guarded.Tally, 0))
		if got := member.Resources(); !slices.Equal(got, []string{"guarded.tally"}) {
			t.Errorf("member kept %q", got)
		}
		if f := member.Next(); f.Kind != "resource" || f.Name != "guarded.tally" {
			t.Errorf("member: %+v", f)
		}
	})
}

// A connection that lists no resource keeps none; a resource the page does
// not carry, a resource twice, a value that is no resource and an empty
// listing fail the test.
func TestLiveResourceRefusedListing(t *testing.T) {
	c := New(t, fixture.App())
	home := c.Get("/")
	if r := c.Live(home).Resources(); r != nil {
		t.Errorf("kept %q without listing", r)
	}
	live := c.Get("/live")
	mustFail(t, func(ft testing.TB) { c.With(ft).Live(home, Listening(fixture.Visits)) }, "uitest.Live", "fixture.visits", "ListeningAt")
	mustFail(t, func(ft testing.TB) { c.With(ft).Live(live, ListeningAt(fixture.Visits, 1), Listening(fixture.Visits)) }, "uitest.Live", "twice")
	mustFail(t, func(ft testing.TB) { c.With(ft).Live(live, Listening(fixture.List)) }, "uitest.Live", "no resource")
	mustFail(t, func(ft testing.TB) { c.With(ft).Live(live, LiveResource{}) }, "uitest.Live", "empty")
}

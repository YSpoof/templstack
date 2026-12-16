package uitest

import (
	"slices"
	"testing"
	"testing/synctest"

	"github.com/yspoof/templstack/ui"
	"github.com/yspoof/templstack/ui/uitest/internal/fixture"
)

// Scenario "The wake alone brings the rows": the live connection of the
// home page keeps its live shard, and an invalidation reaches it as a
// refresh frame, also in a bubble, where the wait takes no time.
func TestLive(t *testing.T) {
	check := func(t *testing.T) {
		c := New(t, fixture.App())
		live := c.Live(c.Get("/"))
		if !slices.Equal(live.Shards(), []string{"fixture.list"}) {
			t.Fatalf("kept %q", live.Shards())
		}
		ui.Invalidate(fixture.List)
		if f := live.Next(); f.Kind != "refresh" || f.Name != "fixture.list" {
			t.Errorf("frame %+v", f)
		}
		live.Close()
		live.Close()
	}
	t.Run("real time", check)
	synctest.Test(t, check)
}

// A page without a live shard or a server event keeps nothing: its
// connection stays open for restarting streams; Next after Close fails the
// test.
func TestLiveNothingKept(t *testing.T) {
	mustFail(t, func(ft testing.TB) {
		c := New(ft, fixture.App())
		live := c.Live(c.Get("/steps"))
		if len(live.Shards()) != 0 || len(live.Events()) != 0 {
			t.Errorf("kept %q %q", live.Shards(), live.Events())
		}
		live.Close()
		live.Next()
	}, "uitest.Live", "ended")
}

// Scenario "Clock on the connection": a restarting stream attached to the
// home page's connection begins at once, its values come from Next with
// its id, and the connection's end ends it, in a bubble.
func TestLiveAttach(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c := New(t, fixture.App())
		live := c.Live(c.Get("/"))
		a, id := live.Attach(fixture.Clock)
		if a.Status != 200 || id != 1 {
			t.Fatalf("attach: %d, id %d", a.Status, id)
		}
		if f := live.Next(); f.Kind != "attach" || f.Stream != 1 {
			t.Errorf("frame %+v", f)
		}
		for want := 1; want <= 2; want++ {
			if f := live.Next(); f.Kind != "value" || LiveValue[int](live, f) != want {
				t.Errorf("value %d: %+v", want, f)
			}
		}
		mustFail(t, func(ft testing.TB) {
			LiveValue[string](&Live{t: ft, values: live.values}, LiveFrame{Kind: "value", Stream: 1, typ: "i", value: `"1"`})
		}, "uitest.LiveValue")
		live.Close()
	})
}

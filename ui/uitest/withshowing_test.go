package uitest

import (
	"strings"
	"testing"

	"github.com/yspoof/templstack/ui/uitest/internal/fixture"
)

// A client With makes for a subtest is the client it was made of, but for
// its t: the placements of Showing and the sets of ShowingResources go
// with it, as the page of From and the stand-in of PastGuards do. Dropped,
// the subtest's call would send the plain call, and Rendered would answer
// nil, "not rendered", for a shard the request never asked for.
func TestWithKeepsShowing(t *testing.T) {
	c := New(t, fixture.App())
	list := c.Get("/").Shard(fixture.List, 1)
	shown, reads := c.Showing(list), c.ShowingResources(Shown(fixture.Visits))
	t.Run("subtest", func(t *testing.T) {
		a := shown.With(t).Call(fixture.Add, "with milk")
		if r := a.Rendered(list); r == nil || !strings.Contains(r.Clean(), "<li>with milk</li>") {
			t.Errorf("the client of With sent no placement of Showing: %s", a.Body)
		}
		if got := failing(t, func(ft testing.TB) { reads.With(ft).Call(fixture.Ride, "visits").Carried(fixture.Visits) }); got != "" {
			t.Errorf("the client of With sent no set of ShowingResources: %s", got)
		}
	})
	// The lists are the derived client's own, as its Header is.
	if sub, read := shown.With(t), reads.With(t); &sub.showing[0] == &shown.showing[0] || &read.showingResources[0] == &reads.showingResources[0] {
		t.Error("the client of With shares the lists of the client it was made of")
	}
}

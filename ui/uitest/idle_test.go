package uitest

import (
	"slices"
	"strings"
	"testing"
	"testing/synctest"

	"github.com/yspoof/templstack/ui/uitest/internal/fixture"
)

// Scenario "Idle stream in a bubble": the pings of the 50 seconds between the
// two values are on the wire, and Frames skips them.
func TestFramesSkipPings(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c := New(t, fixture.App())
		answer := c.Stream(fixture.Idle)
		values, failed := Frames[int](answer)
		if !slices.Equal(values, []int{1, 2}) || failed || strings.Count(answer.Body, `["ping"]`) != 3 {
			t.Errorf("%v %v: %q", values, failed, answer.Body)
		}
	})
}

// StreamFirst reads a stream that never ends up to its nth value, then
// cancels it; Frames reads the cut answer. A stream that ends sooner
// keeps its last frame.
func TestStreamFirst(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c := New(t, fixture.App())
		values, failed := Frames[int](c.StreamFirst(3, fixture.Forever))
		if !slices.Equal(values, []int{1, 2, 3}) || failed {
			t.Errorf("forever: %v %v", values, failed)
		}
		answer := c.StreamFirst(5, fixture.Ticks, 2)
		if values, failed := Frames[int](answer); !slices.Equal(values, []int{1, 2}) || failed || !strings.HasSuffix(answer.Body, `["end"]`+"\n") {
			t.Errorf("ticks: %v %v %q", values, failed, answer.Body)
		}
		mustFail(t, func(ft testing.TB) { c.With(ft).StreamFirst(0, fixture.Forever) }, "uitest.StreamFirst", "n is 0")
	})
}

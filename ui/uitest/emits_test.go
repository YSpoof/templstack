package uitest

import (
	"slices"
	"testing"
	"testing/synctest"

	"github.com/yspoof/templstack/ui/uitest/internal/fixture"
)

// Scenario "Job done" with the fixture's procedure: the recorder takes each
// accepted emit, in order, and nothing after the test's end.
func TestRecordEmits(t *testing.T) {
	c := New(t, fixture.App())
	emits := RecordEmits(t)
	Value[bool](c.Call(fixture.Save, "draft"))
	Value[bool](c.Call(fixture.Save, "final"))
	want := []ServerEvent{{Name: "fixture:saved", Detail: "draft"}, {Name: "fixture:saved", Detail: "final"}}
	if got := emits.Taken(); !slices.Equal(got, want) {
		t.Errorf("taken %+v", got)
	}
	t.Run("in a bubble", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			emits := RecordEmits(t)
			Value[bool](New(t, fixture.App()).Call(fixture.Save, "bubble"))
			if got := emits.Taken(); len(got) != 1 || got[0].Detail != "bubble" {
				t.Errorf("taken %+v", got)
			}
		})
	})
}

// Scenario "Event for the page": the live connection of the home page
// keeps the event its handler listens to, and the emit reaches it.
func TestLiveEvents(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c := New(t, fixture.App())
		live := c.Live(c.Get("/"))
		if !slices.Equal(live.Events(), []string{"fixture:saved"}) {
			t.Fatalf("events %q", live.Events())
		}
		Value[bool](c.Call(fixture.Save, "draft"))
		if f := live.Next(); f != (LiveFrame{Kind: "event", Name: "fixture:saved", Detail: "draft"}) {
			t.Errorf("frame %+v", f)
		}
	})
}

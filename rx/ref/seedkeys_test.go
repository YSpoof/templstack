package ref_test

import (
	"context"
	"net/http/httptest"
	"strings"
	"testing"

	irender "github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/rx"
	"github.com/yspoof/templstack/rx/ref"
)

// seedTable renders a page with URL state page, a render key when render,
// and three States in its region: one of a constant seed, one seeded from
// key q, one the generator could not classify; and one in the layouts.
func seedTable(t *testing.T, render bool) string {
	t.Helper()
	rc := &irender.Context{Request: httptest.NewRequest("GET", "/?q=e&page=2", nil)}
	rc.KeepTable()
	ctx := irender.With(context.Background(), rc)
	if page := rx.Query(ctx, "page", 1); render {
		ref.RenderKey(page)
	}
	rx.State(ctx, 1) // the layouts': not listed
	region0, err := irender.EnterRegion(ctx)
	if err != nil {
		t.Fatal(err)
	}
	rx.Query(region0, "q", "") // URL state of the region: not a State, not listed
	region := region0
	ref.SeedKeys(rx.State(region, 0), "a1b2c3d4:0")
	ref.SeedKeys(rx.LiveState(region, "e"), "a1b2c3d4:1", "q")
	rx.State(region, false)
	rx.State(region, map[string]int{}) // no wire type
	rx.State[any](region, nil)         // nil, of an interface type
	ref.VaryIn(region)                 // the body of an if, a for, a switch case
	ref.SeedKeys(rx.State(region, 7), "a1b2c3d4:2")
	ref.VaryIn(region)
	ref.VaryOut(region)
	ref.SeedKeys(rx.State(region, 8), "a1b2c3d4:3")
	ref.VaryOut(region)
	ref.SeedKeys(rx.State(region, 9), "a1b2c3d4:4")
	return rc.SignalTable()
}

// A render that has a render key lists every State of the page region in
// member k, in render order: its identity, its type, its site (where the
// generator found its call, "" for one it did not classify) and the keys
// its seed reads, [] for a constant seed, null for one the generator could
// not classify. URL state, which takes an identity too, is not listed; a
// State of a type no entry carries, or nil, is listed with the type "?",
// never kept; one made while an if, a for or a switch of a template runs,
// at any depth, is unknown. A render without a render key writes no member
// k: its bytes are those of before.
func TestSeedKeysMember(t *testing.T) {
	t.Cleanup(irender.SwitchKeepState(true))
	if got, want := seedTable(t, true), `"k":[["0:1","i","a1b2c3d4:0",[]],["0:2","t","a1b2c3d4:1",["q"]],["0:3","b","",null],["0:4","?","",null],["0:5","?","",null],["0:6","i","a1b2c3d4:2",null],["0:7","i","a1b2c3d4:3",null],["0:8","i","a1b2c3d4:4",[]]]}-->`; !strings.HasSuffix(got, want) {
		t.Errorf("with a render key: %s, want the end %s", got, want)
	}
	if got := seedTable(t, false); strings.Contains(got, `"k":`) {
		t.Errorf("without a render key: %s", got)
	}
}

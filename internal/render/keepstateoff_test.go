package render

import (
	"context"
	"reflect"
	"testing"
)

// With KeepState off, a render keeps nothing for member k, which it never
// writes: a State of the page region and its seed's keys are not recorded.
// With it on, both are (TestSeedKeysMember shows what member k lists).
func TestKeepStateOffHoldsNothing(t *testing.T) {
	for _, on := range []bool{false, true} {
		t.Cleanup(SwitchKeepState(on))
		rc := tableRender(t)
		region, _ := EnterRegion(With(context.Background(), rc))
		_, id := NextState(region, reflect.TypeFor[int]())
		rc.HoldState(id, &fakeSignal{id: id}, reflect.TypeFor[int]())
		rc.SeedKeys(id, "a1b2c3d4:0", []string{"q"})
		if held := rc.table.states != nil || rc.table.seeds != nil; held != on {
			t.Errorf("KeepState %t: states %v, seeds %v", on, rc.table.states, rc.table.seeds)
		}
	}
}

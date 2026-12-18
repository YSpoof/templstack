package transpile_test

import (
	"slices"
	"testing"
)

// TestMethodPromotedPath pins the receiver of a method promoted from an
// embedded field, read on a field path: the embedded field is captured as
// a path of its own, as on a variable (methodPromoted).
func TestMethodPromotedPath(t *testing.T) {
	js, err := apiCase(t, "methodPromotedPath")
	if err != nil {
		t.Fatal(err)
	}
	if want := "(shelf_Item_Money) => { " + moneyJS + " return Money$Label(shelf_Item_Money); }"; js.Source != want {
		t.Errorf("got  %s\nwant %s", js.Source, want)
	}
	if got := varNames(js.Captures); !slices.Equal(got, []string{"Money"}) {
		t.Errorf("captures %v", got)
	}
	if !slices.Equal(js.CaptureExprs, []string{"shelf.Item.Money"}) {
		t.Errorf("capture expressions %v", js.CaptureExprs)
	}
}

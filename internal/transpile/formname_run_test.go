package transpile_test

import (
	"fmt"
	"math"
	"strings"
	"testing"

	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/ui"
)

// formNameOrder is the form of the case formRowName of testdata/api, here
// with a name.
var formNameOrder = ui.NewForm("transpileRun.order", func(*ui.Cx, struct{ Items []struct{ Price float64 } }) error { return nil })

// TestFormNameRun runs f.Name(rows, i, field) in Go and, translated, in
// Node: the same name, and for an index that is no row's the same panic
// but for the form's name, which the translation does not hold.
func TestFormNameRun(t *testing.T) {
	js, err := apiCase(t, "formRowName")
	if err != nil {
		t.Fatal(err)
	}
	rows := []int{0, 7, render.FormRows - 1, render.FormRows, -1, math.MaxInt64, math.MinInt64}
	var cases []jsCase
	for _, n := range rows {
		cases = append(cases, jsCase{fmt.Sprint(n), "(n) => enc((" + js.Source + ")(n))", "[" + jsLiteral(t, n) + "]"})
	}
	got := runJS(t, cases)
	for _, n := range rows {
		want := goOutcome(func(n int) string { return formNameOrder.Name("Items", n, "Price") }, []any{n})
		want = strings.Replace(want, `form "transpileRun.order"`, "form", 1)
		if got := got[fmt.Sprint(n)]; got != want {
			t.Errorf("row %d: the browser gives %s, the server %s", n, got, want)
		}
	}
}

package rejected

import (
	"context"

	"github.com/yspoof/templstack/internal/transpile/testdata/procpkg"
	"github.com/yspoof/templstack/rx"
	templstackref "github.com/yspoof/templstack/rx/ref"
	"github.com/yspoof/templstack/ui"
)

var (
	rows     ui.Resource1[int, int]
	totals   ui.Resource0[map[string]int]
	sizes    ui.Resource0[int64]
	inputs   ui.Resource0[sizedInput]
	otherCtx context.Context
	heldRows rx.Signal[int]
)

// readRows reads a resource in the body of a called function, which has
// no component context: a parameter of type context.Context is refused.
func readRows() int { return rows.Get(context.Background(), 1) }

// resourceCases are resource uses the translator refuses; ctx stands for
// the context of a component.
func resourceCases(ctx context.Context) []any {
	return []any{
		func() { ui.NewResource0("x", func(cx *ui.Cx) (int, error) { return 0, nil }) }, // want "creating a resource"
		func() { later := func() { count.Set(rows.Get(ctx, 1)) }; later() },             // want "reading a resource in a nested function literal"
		readRows(),                                          // want "in function readRows: reading a resource inside a called function"
		rows.Get(context.Background(), 1),                   // want "passing a context other than the component's ctx to a resource"
		rows.Get(otherCtx, 1),                               // want "passing a context other than the component's ctx to a resource"
		func() { c := ctx; count.Set(rows.Get(c, 1)) },      // want "passing a context other than the component's ctx to a resource"
		rows.Get(templstackref.Consumed(context.TODO()), 1), // want "passing a context other than the component's ctx to a resource"
		func() { _ = rows },                                 // want "using the resource rows except to call Get, Pending, Failed or Refresh"
		func() { r := rows; heldRows.Set(r.Get(ctx, 1)) },   // want "using the resource rows except to call Get, Pending, Failed or Refresh"
		func() { p := procpkg.Latest; _ = p },               // want "using the resource procpkg.Latest except to call Get, Pending, Failed or Refresh"
		func() bool { rows.Refresh(); return true }(),       // want "refreshing a resource outside a handler"
		totals.Get(ctx),                                     // want "reading a resource of result type map[string]int is not supported in a reactive expression"
		sizes.Get(ctx),                                      // want "reading a resource of result type int64 is not supported in a reactive expression; use int and convert at the boundary, as int(id)"
		inputs.Get(ctx),                                     // want "reading a resource of result type rejected.sizedInput with the field sizedInput.Size of type int64 is not supported in a reactive expression; use int and convert at the boundary, as int(id)"
		func(e rx.Event) { count.Set(rows.Get(ctx, 1)); e.PreventDefault() }, // want "the handler waits for a procedure call, a stream, ui.CopyText or a resource read before it"
		func(d int) { count.Set(10/d + rows.Get(ctx, d)) },                   // want "integer division beside a call, && or || that Go runs first"
	}
}

package ref_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/rx"
	"github.com/yspoof/templstack/rx/ref"
)

type benchRow struct {
	Key         int
	Description string
	Quantity    int
	Price       float64
}

// BenchmarkRowMarkers renders n handler markers, each capturing one signal
// that holds n rows: the shape of a shard of n form rows, in a render with
// a signal table (a page or a shard answer: the rows once, in the table)
// and inline (ui.NewContext: the rows in every marker).
func BenchmarkRowMarkers(b *testing.B) {
	for _, table := range []bool{true, false} {
		for _, n := range []int{100, 300, 1000} {
			b.Run(fmt.Sprintf("table=%v/%d", table, n), func(b *testing.B) {
				rows := make([]benchRow, n)
				for i := range rows {
					rows[i] = benchRow{Key: i + 1, Description: "Pump", Quantity: 2, Price: 1.5}
				}
				for b.Loop() {
					rc := &render.Context{}
					if table {
						rc.KeepTable()
					}
					ctx := render.With(context.Background(), rc)
					lines := rx.State(ctx, rows)
					size := 0
					for i := range n {
						for _, kv := range ref.OnRef(ctx, "click", "ab.0", func() {}, lines, i).Items() {
							size += len(kv.Value.(string))
						}
					}
					b.ReportMetric(float64(size+len(rc.SignalTable())), "bytes/page")
				}
			})
		}
	}
}

// BenchmarkClassRef writes the class attribute and the toggle's marker of
// one row of a bound table: a static class and a toggle reading a signal
// and the row's id, in a render with a signal table.
func BenchmarkClassRef(b *testing.B) {
	rc := &render.Context{}
	rc.KeepTable()
	ctx := render.With(context.Background(), rc)
	sel := rx.State(ctx, 0)
	b.ReportAllocs()
	id := 0
	for b.Loop() {
		id++
		for _, kv := range ref.ClassRef(ctx, "row", ref.Toggle("sel", "ab.0", sel.Get() == id, sel, id)).Items() {
			_ = kv.Value.(string)
		}
	}
}

// Package view holds the case pages of the pages coherence suite: one per
// construct a page's view may hold, in a route tree with a layout.
package view

import (
	"context"
	"strconv"

	"github.com/yspoof/templstack/ui"
)

// Row is what the pages show of a row.
type Row struct {
	ID    string
	Title string
	N     int
}

// Rows is n rows with hostile titles.
var Rows = ui.NewResource1("pages.rows", func(cx *ui.Cx, n int) ([]Row, error) {
	titles := []string{"plain", `& < > " '`, "é😀", "<!-- -->"}
	rows := make([]Row, n)
	for i := range rows {
		rows[i] = Row{ID: "r" + strconv.Itoa(i), Title: titles[i%len(titles)], N: i * 7}
	}
	return rows, nil
})

// Count is a count of rows.
var Count = ui.NewResource0("pages.count", func(cx *ui.Cx) (int, error) { return 42, nil })

// Rename returns its argument renamed. It has no time limit, so the page's
// table, also where a comment carries it, names a procedure without one.
var Rename = ui.NewProc1("pages.rename", func(cx *ui.Cx, s string) string { return "renamed " + s }, ui.TimeLimit(ui.NoLimit))

// Echo writes its arguments back.
var Echo = ui.NewResource2("pages.echo", func(cx *ui.Cx, s string, n int) (string, error) { return s + "/" + strconv.Itoa(n), nil })

type viewerKey struct{}

// viewer returns the name of the visitor, which the request's ctx holds.
func viewer(ctx context.Context) string {
	name, _ := ctx.Value(viewerKey{}).(string)
	return name
}

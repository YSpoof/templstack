package view

import (
	"context"

	"github.com/yspoof/templstack/ui"
)

// Rename returns its argument renamed: a procedure that cases pass to a
// component.
var Rename = ui.NewProc1("blocks.rename", func(cx *ui.Cx, s string) string { return "renamed " + s })

type viewerKey struct{}

// viewer returns the name of the visitor, which the request's ctx holds.
func viewer(ctx context.Context) string {
	name, _ := ctx.Value(viewerKey{}).(string)
	return name
}

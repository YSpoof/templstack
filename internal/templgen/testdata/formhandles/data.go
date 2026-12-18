// Package formhandles is a route tree whose components read the
// procedures and resources of their packages.
package formhandles

import "github.com/yspoof/templstack/ui"

var save = ui.NewProc1("formhandles.save", func(cx *ui.Cx, s string) string { return s })

var count = ui.NewResource0("formhandles.count", func(cx *ui.Cx) (int, error) { return 1, nil })

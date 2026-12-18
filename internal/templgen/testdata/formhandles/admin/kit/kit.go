// Package kit holds a component that reads a procedure of admin.
package kit

import "github.com/yspoof/templstack/ui"

var purge = ui.NewProc0("formhandles.purge", func(cx *ui.Cx) bool { return true })

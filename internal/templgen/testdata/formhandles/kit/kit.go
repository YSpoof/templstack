// Package kit holds a component that reads a procedure of its own.
package kit

import "github.com/yspoof/templstack/ui"

var listen = ui.NewProc1("formhandles.listen", func(cx *ui.Cx, on bool) bool { return on })

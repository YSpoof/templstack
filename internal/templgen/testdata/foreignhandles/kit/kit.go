// Package kit declares handles that components of other packages read.
package kit

import "github.com/yspoof/templstack/ui"

var Rename = ui.NewProc1("foreignhandles.rename", func(cx *ui.Cx, s string) string { return s })

var Feed = ui.NewShard0("foreignhandles.feed", Item)

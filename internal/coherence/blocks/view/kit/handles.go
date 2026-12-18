package kit

import "github.com/yspoof/templstack/ui"

// shout is read by Shout's form as a handle of this package.
var shout = ui.NewProc1("blocks.shout", func(cx *ui.Cx, s string) string { return s + "!" })

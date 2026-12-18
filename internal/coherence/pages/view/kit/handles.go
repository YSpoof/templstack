package kit

import "github.com/yspoof/templstack/ui"

// shout is read by Shout's form as a handle of this package.
var shout = ui.NewProc1("pages.shout", func(cx *ui.Cx, s string) string { return s + "!" })

// Loud is read by components of other packages as a handle of this one.
var Loud = ui.NewProc1("pages.loud", func(cx *ui.Cx, s string) string { return s + "!!" })

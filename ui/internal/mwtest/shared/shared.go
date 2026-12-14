// Package shared is outside every route tree: what it creates on its own is
// public, what it creates for a package of a tree is that package's.
package shared

import (
	"github.com/a-h/templ"

	"github.com/yspoof/templstack/ui"
)

// Register creates a procedure that returns "done", on behalf of its
// caller.
func Register(name string) ui.Proc0[string] {
	return ui.NewProc0(name, func(*ui.Cx) string { return "done" })
}

var (
	Public = Register("mw.shared.public")
	Open   = ui.NewShard0("mw.shared.open", func() templ.Component { return templ.Raw("open") })
)

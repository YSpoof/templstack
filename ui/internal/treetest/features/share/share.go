// Package share is a feature package outside the trees that the root web
// attaches, without middleware; lan imports it too.
package share

import (
	"github.com/a-h/templ"

	"github.com/yspoof/templstack/rx/ref"
	"github.com/yspoof/templstack/ui"
	"github.com/yspoof/templstack/ui/gen"
)

// Open is a procedure of the attached package.
var Open = ui.NewProc0("share.open", func(*ui.Cx) string { return "opened" })

func init() { gen.RegisterScript("5a5a", "[[() => 3, []]]") }

// Live writes a marker of the package's expression table.
func Live() templ.Component { return ref.TextRef("5a5a.0", "share") }

package reallib

import (
	"github.com/a-h/templ"

	"github.com/yspoof/templstack/rx/ref"
	"github.com/yspoof/templstack/ui/gen"
)

// What templ generates from card.templ, written by hand: the expression
// table of the file and a component that writes a marker of it.
func init() { gen.RegisterScript("c1c1", "[[() => 1, []]]") }

// Card writes a marker of the library's table.
func Card() templ.Component { return ref.TextRef("c1c1.0", "card") }

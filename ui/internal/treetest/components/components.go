// Package components stands for a component library of no route tree that
// both roots import.
package components

import (
	"github.com/a-h/templ"

	"github.com/yspoof/templstack/rx/ref"
	"github.com/yspoof/templstack/ui/gen"
)

func init() { gen.RegisterScript("c0c0", "[[() => 1, []]]") }

// Live writes a marker of the library's expression table.
func Live() templ.Component { return ref.TextRef("c0c0.0", "components") }

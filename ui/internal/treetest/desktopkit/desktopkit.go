// Package desktopkit stands for a component library of no route tree that
// only the root web imports.
package desktopkit

import (
	"github.com/a-h/templ"

	"github.com/yspoof/templstack/rx/ref"
	"github.com/yspoof/templstack/ui/gen"
)

func init() { gen.RegisterScript("d0d0", "[[() => 2, []]]") }

// Live writes a marker of the library's expression table.
func Live() templ.Component { return ref.TextRef("d0d0.0", "desktopkit") }

// Package lib stands for a component library of no tree: it registers an
// expression table, as a generated template file does.
package lib

import (
	"github.com/a-h/templ"

	"github.com/yspoof/templstack/ui/gen"
)

func init() { gen.RegisterScript("abab", "[]") }

// Card is a component of the library.
func Card() templ.Component { return templ.Raw("card") }

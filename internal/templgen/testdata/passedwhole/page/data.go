// Package page has components that read the result of a resource and hand
// it whole to a callee the generator cannot read: a Go function, a
// component value, a component of a package that does not generate.
package page

import "github.com/yspoof/templstack/ui"

// Each case has a struct type of its own: what a file reads of a type
// counts for every use of it.
type (
	GoDoc     struct{ Title, Body string }
	ValueDoc  struct{ Title, Body string }
	BrokenDoc struct{ Title, Body string }
	Control   struct{ Title, Body string }
)

var (
	goDoc     = ui.NewResource0("passedwhole.goDoc", func(cx *ui.Cx) (GoDoc, error) { return GoDoc{}, nil })
	valueDoc  = ui.NewResource0("passedwhole.valueDoc", func(cx *ui.Cx) (ValueDoc, error) { return ValueDoc{}, nil })
	brokenDoc = ui.NewResource0("passedwhole.brokenDoc", func(cx *ui.Cx) (BrokenDoc, error) { return BrokenDoc{}, nil })
	control   = ui.NewResource0("passedwhole.control", func(cx *ui.Cx) (Control, error) { return Control{}, nil })
)

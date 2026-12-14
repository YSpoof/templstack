// Package codes takes a type of a package of the tree without pages.
package codes

import (
	"github.com/yspoof/templstack/internal/routes/testdata/golden/linked/shared"
	"github.com/yspoof/templstack/internal/routes/testdata/templ"
)

// Code takes an optional code.
//
//templstack:page
func Code(c *shared.Code) templ.Component {
	if c == nil {
		return templ.Text("codes.Code nil")
	}
	return templ.Text("codes.Code " + string(*c))
}

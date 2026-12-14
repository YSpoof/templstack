// Package colors takes a type of a package outside the tree.
package colors

import (
	"github.com/yspoof/templstack/internal/routes/testdata/kinds"
	"github.com/yspoof/templstack/internal/routes/testdata/templ"
)

// Shade takes it optional.
//
//templstack:page
func Shade(c *kinds.Color) templ.Component {
	if c == nil {
		return templ.Text("colors.Shade nil")
	}
	return templ.Text("colors.Shade " + string(*c))
}

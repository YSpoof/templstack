// Package colors takes a type of another package, optional too.
package colors

import (
	"github.com/yspoof/templstack/internal/routes/testdata/kinds"
	"github.com/yspoof/templstack/internal/routes/testdata/templ"
)

//templstack:page
func Shade(c *kinds.Color) templ.Component {
	if c == nil {
		return templ.Text("colors.Shade nil")
	}
	return templ.Text("colors.Shade " + string(*c))
}

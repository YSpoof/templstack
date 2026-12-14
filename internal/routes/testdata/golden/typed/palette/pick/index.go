// Package pick is a directory parameter of a type of another package,
// which its layout and its error page's layouts take.
package pick

import (
	"strconv"

	"github.com/yspoof/templstack/internal/routes/testdata/kinds"
	"github.com/yspoof/templstack/internal/routes/testdata/templ"
)

//templstack:param c kinds.Color

//templstack:layout
func Layout(c kinds.Color) templ.Component { return templ.Layout("pick.Layout(" + string(c) + ")") }

//templstack:page
func Index(c kinds.Color) templ.Component { return templ.Text("pick.Index " + string(c)) }

//templstack:error
func Oops(status int) templ.Component { return templ.Text("pick.Oops " + strconv.Itoa(status)) }

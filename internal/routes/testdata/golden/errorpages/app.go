// Package errorpages has error pages at several depths.
package errorpages

import (
	"strconv"

	"github.com/yspoof/templstack/internal/routes/testdata/templ"
)

//templstack:layout
func Layout() templ.Component { return templ.Layout("app.Layout") }

//templstack:page
func Home() templ.Component { return templ.Text("app.Home") }

// Oops is the error page of the whole tree.
//
//templstack:error
func Oops(status int) templ.Component { return templ.Text("app.Oops " + strconv.Itoa(status)) }

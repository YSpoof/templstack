// Package fallback has an error page whose layout fails, below an error
// page that renders.
package fallback

import (
	"strconv"

	"github.com/yspoof/templstack/internal/routes/testdata/templ"
)

//templstack:layout
func Layout() templ.Component { return templ.Layout("app.Layout") }

//templstack:page
func Home() templ.Component { return templ.Text("app.Home") }

//templstack:error
func Oops(status int) templ.Component { return templ.Text("app.Oops " + strconv.Itoa(status)) }

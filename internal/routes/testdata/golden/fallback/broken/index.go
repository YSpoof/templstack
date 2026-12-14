// Package broken has a layout that fails, around its error page too.
package broken

import (
	"strconv"

	"github.com/yspoof/templstack/internal/routes/testdata/templ"
)

//templstack:layout
func Layout() templ.Component { return templ.Panic("layout") }

//templstack:error
func Oops(status int) templ.Component { return templ.Text("broken.Oops " + strconv.Itoa(status)) }

//templstack:page
func Index() templ.Component { return templ.Text("broken.Index") }

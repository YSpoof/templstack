// Package shop has its own layout and error page.
package shop

import (
	"strconv"

	"github.com/yspoof/templstack/internal/routes/testdata/templ"
)

//templstack:layout
func Layout() templ.Component { return templ.Layout("shop.Layout") }

//templstack:page
func Index() templ.Component { return templ.Text("shop.Index") }

//templstack:error
func Oops(status int) templ.Component { return templ.Text("shop.Oops " + strconv.Itoa(status)) }

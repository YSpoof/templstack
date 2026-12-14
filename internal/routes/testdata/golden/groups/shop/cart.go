// Package shop is a group with a layout and an error page.
//
//templstack:group
package shop

import (
	"strconv"

	"github.com/yspoof/templstack/internal/routes/testdata/templ"
)

//templstack:layout
func Layout() templ.Component { return templ.Layout("shop.Layout") }

//templstack:error
func Oops(status int) templ.Component { return templ.Text("shop.Oops " + strconv.Itoa(status)) }

//templstack:page
func Cart() templ.Component { return templ.Text("shop.Cart") }

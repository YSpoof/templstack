// Package admin is guarded in its layout, which fails with 401 for every
// visitor, around its own error page too: the root's error page renders.
package admin

import (
	"strconv"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/ui"
)

//templstack:layout
func Layout() templ.Component { return ui.Fail(401) }

//templstack:page
func Index() templ.Component { return templ.Raw("room") }

//templstack:error
func Oops(status int) templ.Component { return templ.Raw("admin oops " + strconv.Itoa(status)) }

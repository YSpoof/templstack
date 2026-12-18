// Package tools is a group below admin, its pages at admin's URL, with
// middleware, a layout and an error page of its own.
//
//templstack:group
package tools

import (
	"net/http"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/internal/routes/testdata/golden/realerrorpage/kit"
)

//templstack:middleware
func Guard(next http.Handler) http.Handler { return kit.Guard("tools", next) }

//templstack:layout
func Layout() templ.Component { return kit.Layout("tools") }

//templstack:error
func Oops(status int) templ.Component { return kit.Oops("tools", status) }

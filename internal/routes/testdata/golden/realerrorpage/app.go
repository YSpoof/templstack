// Package realerrorpage is generated with the default configuration: templ
// and the real github.com/yspoof/templstack/ui. Its directories' middleware
// answer with ui.ErrorPage: the root, admin below it, the group admin/tools
// (its pages at /admin), each with a layout and an error page, and
// admin/reports with a layout and an error page and no middleware.
package realerrorpage

import (
	"net/http"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/internal/routes/testdata/golden/realerrorpage/kit"
)

//templstack:middleware
func Guard(next http.Handler) http.Handler { return kit.Guard("root", next) }

//templstack:layout
func Layout() templ.Component { return kit.Layout("root") }

//templstack:page
func Home() templ.Component { return kit.Text("home") }

//templstack:error
func Oops(status int) templ.Component { return kit.Oops("root", status) }

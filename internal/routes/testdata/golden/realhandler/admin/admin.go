// Package admin is behind its own middleware, with a layout and an error
// page.
package admin

import (
	"net/http"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/internal/routes/testdata/golden/realerrorpage/kit"
)

//templstack:middleware
func Guard(next http.Handler) http.Handler { return kit.Guard("admin", next) }

//templstack:layout
func Layout() templ.Component { return kit.Layout("admin") }

//templstack:error
func Oops(status int) templ.Component { return kit.Oops("admin", status) }

// Package reports has a layout and an error page and no middleware: a
// refusal by admin's middleware shows neither.
package reports

import (
	"github.com/a-h/templ"

	"github.com/yspoof/templstack/internal/routes/testdata/golden/realerrorpage/kit"
)

//templstack:layout
func Layout() templ.Component { return kit.Layout("reports") }

//templstack:error
func Oops(status int) templ.Component { return kit.Oops("reports", status) }

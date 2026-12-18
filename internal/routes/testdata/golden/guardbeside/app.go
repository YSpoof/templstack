// Package guardbeside has a guarded directory, admin, whose parameter
// directory {user} shares its URLs with a directory beside the guard,
// {team}/reports, which has middleware of its own: /admin/reports/x is below
// both. An unknown path there is admin's, as the mux prefers the literal
// segment, for its error page and for its middleware alike.
package guardbeside

import (
	"strconv"

	"github.com/yspoof/templstack/internal/routes/testdata/templ"
)

//templstack:page
func Home() templ.Component { return templ.Text("app.Home") }

//templstack:error
func Oops(status int) templ.Component { return templ.Text("app.Oops " + strconv.Itoa(status)) }

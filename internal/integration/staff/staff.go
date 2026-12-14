// Package staff is the part of the application that answers with statuses it
// chooses: the layout of /staff/admin fails with 401 or 403 for a visitor
// who may not enter, and the procedure join refuses a name already on the
// team with 409. The error page of staff switches on the status.
package staff

import (
	"net/http"
	"slices"

	"github.com/yspoof/templstack/ui"
)

// team is who is on the staff; grace leads it (see package admin).
var team = []string{"ada", "grace"}

// join refuses a name already on the team with 409 Conflict: the browser
// stops the handler and join.Failed() shows "status 409". The application
// keeps the team as it is; a real application would add the name.
var join = ui.NewProc1("staff.join", func(cx *ui.Cx, name string) bool {
	if slices.Contains(team, name) {
		cx.Fail(http.StatusConflict)
	}
	return true
})

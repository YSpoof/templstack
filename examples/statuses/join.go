package main

import (
	"net/http"
	"slices"

	"github.com/yspoof/templstack/ui"
)

// team is who is on the staff.
var team = []string{"ada", "grace"}

// join refuses a name already on the team with 409 Conflict: the browser
// stops the handler and join.Failed() shows "status 409". No message travels
// with a status; a message for the visitor is a result.
var join = ui.NewProc1("statuses.join", func(cx *ui.Cx, name string) bool {
	if slices.Contains(team, name) {
		cx.Fail(http.StatusConflict)
	}
	return true
})

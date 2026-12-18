package integration

import (
	"github.com/a-h/templ"

	"github.com/yspoof/templstack/ui"
)

// profile is a page that moved for good: a Go page function that returns
// the redirect, 308 to /account.
//
//templstack:page
//templstack:server fixture: a Go page that answers with ui.Moved
func profile() templ.Component { return ui.Moved("/account") }

package integration

import (
	"github.com/a-h/templ"

	"github.com/yspoof/templstack/ui"
)

// profile is a page that moved for good: a Go page function that returns
// the redirect, 308 to /account.
//
//templstack:page
func profile() templ.Component { return ui.Moved("/account") }

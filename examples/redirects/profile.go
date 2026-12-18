package main

import (
	"github.com/a-h/templ"

	"github.com/yspoof/templstack/ui"
)

// profile is a page that moved for good: a Go page function that returns
// the redirect, 308 to /account.
//
//templstack:page
//templstack:server answers with ui.Moved, a decision of the server
func profile() templ.Component { return ui.Moved("/account") }

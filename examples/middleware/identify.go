package main

import (
	"time"

	"github.com/yspoof/templstack/ui"
)

// identify keeps the name the visitor claims in a cookie and goes to /admin;
// the empty name forgets it and goes to the home page. A claim
// anyone can write is no sign-in: this stands for one so that the middleware
// has someone to look for. examples/sessions makes a real one.
//
// The procedure is created in the root package, which has no middleware, so
// anyone may call it.
var identify = ui.NewProc1("middleware.identify", func(cx *ui.Cx, name string) bool {
	if name == "" {
		ui.SetCookie(cx, "user", "", -1)
		cx.Redirect("/")
		return true
	}
	if name != "ada" {
		return false
	}
	ui.SetCookie(cx, "user", name, 24*time.Hour)
	cx.Redirect("/admin")
	return true
})

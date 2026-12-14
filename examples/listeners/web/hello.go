package web

import (
	"time"

	"github.com/yspoof/templstack/ui"
)

// hello belongs to the tree of web: the LAN listener answers 404 for it.
var hello = ui.NewProc0("web.hello", func(*ui.Cx) string { return "Hello from the site." })

// signIn starts a session on the site. Cookies ignore the port: the LAN
// listener of the same host name reads it too (its page says so), which is
// why each listener needs a host name of its own.
var signIn = ui.NewProc0("web.signin", func(cx *ui.Cx) string {
	ui.StartSession(cx, time.Hour)
	return "Session started."
})

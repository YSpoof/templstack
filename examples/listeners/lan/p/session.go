package p

import (
	"context"
	"time"

	"github.com/yspoof/templstack/ui"
)

// signIn starts a session on the LAN listener: ui.PlainHTTP keeps its
// cookie over plain HTTP, where a Secure one would be dropped.
var signIn = ui.NewProc0("lan.signin", func(cx *ui.Cx) string {
	ui.StartSession(cx, time.Hour)
	return "Session started: reload the page."
})

// sessionState says whether the request carries a session: in development
// mode one the site started on the same host name is read here too,
// whatever the port. A real application looks the id up in its store: a
// cookie alone proves nothing.
func sessionState(ctx context.Context) string {
	if ui.Session(ctx) != "" {
		return "A session is here."
	}
	return "No session."
}

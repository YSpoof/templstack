// Package admin is the directory /admin, behind the middleware RequireUser:
// it runs before the pages of the directory and below it, the paths below it
// that name no page, and the procedure and the shard this package creates.
package admin

import (
	"context"
	"net/http"

	"github.com/yspoof/templstack/ui"
)

type userKey struct{}

// User returns the user RequireUser handed on, or "" outside /admin.
func User(ctx context.Context) string {
	user, _ := ctx.Value(userKey{}).(string)
	return user
}

// RequireUser sends a visitor who named no one to the home page, which is
// outside /admin; anyone else goes on with their name in the request's
// context, where every component, procedure and shard of the directory finds
// it. It reads the cookie from the request's context: the route handler puts
// the request's record there before any middleware runs. It decides by the
// visitor, not by the path: a procedure call or a shard request has the path
// of the browser files. The runtime follows the redirect for a link, a
// procedure and a shard alike.
//
//templstack:middleware
func RequireUser(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user := ui.Cookie(r.Context(), "user")
		if user == "" {
			http.Redirect(w, r, "/", http.StatusSeeOther)
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), userKey{}, user)))
	})
}

// user is a resource of this package, so it is read behind RequireUser: the
// page shows the user through it, and the browser asks it the same way.
var user = ui.NewResource0("middleware.user", func(cx *ui.Cx) (string, error) {
	return User(cx), nil
})

// purge is a procedure of this package, so it is served behind RequireUser:
// cx carries the request it handed on.
var purge = ui.NewProc0("middleware.purge", func(cx *ui.Cx) string {
	return "purged by " + User(cx.Context())
})

// stats is a shard of this package, rendered again behind RequireUser
// whenever its signal changes.
var stats = ui.NewShard1("middleware.stats", Stats)

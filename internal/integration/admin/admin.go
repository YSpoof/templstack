// Package admin is the part of the application behind middleware, under
// /admin: RequireAdmin runs before its pages, its endpoint, any path below
// it that names no page, and the procedure and shard its code creates.
package admin

import (
	"context"
	"net/http"
	"strings"

	"github.com/yspoof/templstack/internal/integration/account"
	"github.com/yspoof/templstack/ui"
)

type userKey struct{}

// User returns the user RequireAdmin handed on, or "" outside /admin.
func User(ctx context.Context) string {
	u, _ := ctx.Value(userKey{}).(string)
	return u
}

// RequireAdmin sends a visitor who is not signed in to the sign-in page,
// which is outside /admin, with the page to return to; anyone else goes on
// with their name in the request's context. It reads the session from the
// request's context: the route handler puts the request record there before
// any middleware runs. A procedure call or a shard request has the path of the
// browser files, which is no page to return to, so they return to /admin.
// The runtime follows the redirect for a link, a procedure and a shard
// alike.
//
// A test fixture: it admits any signed-in name. Real code looks the session's
// id up in its store, checks that it is current and that its user holds the
// admin role, and answers 403 to a signed-in visitor who does not.
//
//templstack:middleware
func RequireAdmin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		name := account.SignedIn(r.Context())
		if name == "" {
			back := account.ReturnTo(r)
			if strings.HasPrefix(r.URL.Path, ui.AssetsPath) {
				back = "/admin"
			}
			http.Redirect(w, r, account.SignInLink(back), http.StatusSeeOther)
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), userKey{}, name)))
	})
}

// purge is a procedure of this package, so it is served behind
// RequireAdmin: cx carries the request it handed on.
var purge = ui.NewProc0("admin.purge", func(cx *ui.Cx) string {
	return "purged by " + User(cx.Context())
})

// stats is a shard of this package, rendered again behind RequireAdmin
// whenever its signal changes.
var stats = ui.NewShard1("admin.stats", Stats)

// Package admin is behind RequireAdmin, which hands on the user in the
// request's context.
package admin

import (
	"context"
	"net/http"

	"github.com/yspoof/templstack/ui"
)

type userKey struct{}

// User returns the user RequireAdmin handed on, or "".
func User(ctx context.Context) string {
	u, _ := ctx.Value(userKey{}).(string)
	return u
}

// RequireAdmin refuses X-Admin: blocked with 403, redirects a request
// without the header X-Admin and without a session to /signin, remembering the path in the cookie next; a session
// signs in the user "session". The generated handler installs the request
// record before the middleware, so it reads the session and sets cookies.
//
//templstack:middleware
func RequireAdmin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		u := r.Header.Get("X-Admin")
		if u == "" && ui.Session(r.Context()) != "" {
			u = "session"
		}
		if u == "blocked" {
			http.Error(w, "403 forbidden", http.StatusForbidden)
			return
		}
		if u == "" {
			ui.SetCookie(r.Context(), "next", r.URL.Path, 0)
			http.Redirect(w, r, "/signin", http.StatusSeeOther)
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), userKey{}, u)))
	})
}

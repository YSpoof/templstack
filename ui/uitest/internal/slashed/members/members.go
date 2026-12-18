// Package members is behind a guard that exempts its sign-in page by its
// address as sent, as a guard may: a page data request or a view
// navigation to that page must still not read what the guard keeps.
package members

import (
	"net/http"

	"github.com/yspoof/templstack/ui"
)

// Guard refuses, with 403, a visitor whose cookie role is not member, but
// on the sign-in page /members/login/.
//
//templstack:middleware
func Guard(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/members/login/" && ui.Cookie(r.Context(), "role") != "member" {
			http.Error(w, "403 forbidden", http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// Secret is what only members read.
var Secret = ui.NewResource0("slashed.secret", func(cx *ui.Cx) (string, error) {
	return "the slashed members' secret", nil
})

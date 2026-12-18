// Package guarded is behind a middleware that exempts its sign-in page by
// path, as a guard may: a page data request to that page must still not
// read what the guard keeps.
package guarded

import (
	"net/http"

	"github.com/yspoof/templstack/ui"
)

// Guard refuses, with 403, a visitor without the cookie member=1, but on
// the sign-in page /data/guarded/login.
//
//templstack:middleware
func Guard(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/data/guarded/login" && ui.Cookie(r.Context(), "member") != "1" {
			http.Error(w, "403 forbidden", http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// Secret is what only members read.
var Secret = ui.NewResource0("guarded.secret", func(cx *ui.Cx) (string, error) {
	return "the members' secret", nil
})

// Tally is a live resource of the members: the guard keeps it from a
// visitor it refuses, on the live connection too.
var Tally = ui.NewResource0("guarded.tally", func(cx *ui.Cx) (int, error) { return 7, nil }, ui.Live())

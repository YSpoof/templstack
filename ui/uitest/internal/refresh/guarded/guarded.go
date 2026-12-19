// Package guarded is hidden from anonymous visitors.
package guarded

import (
	"net/http"
	"sync/atomic"

	"github.com/yspoof/templstack/ui"
)

// Ran counts the runs of the directory's endpoints.
var Ran atomic.Int64

// Guard answers a visitor without the cookie user as a path that names no
// page: ui.ErrorPage with 404.
//
//templstack:middleware
func Guard(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, err := r.Cookie("user"); err != nil {
			ui.ErrorPage(w, r, http.StatusNotFound)
			return
		}
		next.ServeHTTP(w, r)
	})
}

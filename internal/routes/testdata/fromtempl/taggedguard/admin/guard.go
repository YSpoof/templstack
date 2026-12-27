//go:build production

package admin

import "net/http"

// Guard is the middleware of admin, in a file that only a build with the
// tag production includes: go build -tags production compiles it.
//
//templstack:middleware
func Guard(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { http.Error(w, "no", http.StatusForbidden) })
}

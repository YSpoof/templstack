// Package admin is behind RequireAdmin, inside the root's middleware.
package admin

import "net/http"

// RequireAdmin answers 303 to /signin unless the request carries the
// header X-Admin.
//
//templstack:middleware
func RequireAdmin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Admin") == "" {
			http.Redirect(w, r, "/signin", http.StatusSeeOther)
			return
		}
		w.Header().Add("X-Chain", "admin")
		next.ServeHTTP(w, r)
	})
}

// Package admin is behind RequireAdmin, inside the root's middleware.
package admin

import "net/http"

// RequireAdmin answers 403 unless the request carries the header X-Admin.
//
//templstack:middleware
func RequireAdmin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Admin") == "" {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// Package staff is a group with middleware: its pages are at the root's
// URLs, behind StaffOnly.
//
//templstack:group
package staff

import "net/http"

//templstack:middleware
func StaffOnly(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Staff") == "" {
			http.Error(w, "staff only", http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}

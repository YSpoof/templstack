// Package admin is behind RequireAdmin, inside members.
package admin

import (
	"net/http"

	"github.com/yspoof/templstack/internal/routes/testdata/templ"
)

// RequireAdmin answers 404 unless the request carries the header X-Admin.
//
//templstack:middleware
func RequireAdmin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Admin") == "" {
			http.NotFound(w, r)
			return
		}
		next.ServeHTTP(w, r)
	})
}

//templstack:page
func Index() templ.Component { return templ.Text("admin.Index") }

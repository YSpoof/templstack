// Package admin is behind RequireAdmin.
package admin

import (
	"net/http"

	"github.com/yspoof/templstack/internal/routes/testdata/templ"
)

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

//templstack:page
func Index() templ.Component { return templ.Text("admin.Index") }

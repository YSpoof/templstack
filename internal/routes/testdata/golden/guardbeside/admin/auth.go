// Package admin is behind RequireAdmin, with a layout and an error page
// that only a request the middleware passed may see.
package admin

import (
	"net/http"
	"strconv"

	"github.com/yspoof/templstack/internal/routes/testdata/templ"
)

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

//templstack:layout
func Layout() templ.Component { return templ.Layout("admin.Layout") }

//templstack:error
func Oops(status int) templ.Component { return templ.Text("admin.Oops " + strconv.Itoa(status)) }

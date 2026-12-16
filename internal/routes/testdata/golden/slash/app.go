// Package slash ends the addresses of its pages in a slash: every kind of
// route, file-like ones, and neighbours that the form step must tell apart.
//
//templstack:slash
package slash

import (
	"net/http"
	"strconv"

	"github.com/yspoof/templstack/internal/routes/testdata/templ"
)

// record shows what every page and endpoint sees: the path as the request
// carries it.
//
//templstack:middleware
func record(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Path", r.URL.EscapedPath())
		next.ServeHTTP(w, r)
	})
}

//templstack:layout
func Layout() templ.Component { return templ.Layout("slash.Layout") }

//templstack:page
func Home() templ.Component { return templ.Text("slash.Home") }

//templstack:error
func Missing(status int) templ.Component { return templ.Text("slash.Missing " + strconv.Itoa(status)) }

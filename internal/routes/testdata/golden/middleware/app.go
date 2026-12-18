// Package middleware has middleware at the root, in a directory, in a group
// and in a parameter directory, an error page and endpoints.
package middleware

import (
	"net/http"
	"strconv"

	"github.com/yspoof/templstack/internal/routes/testdata/templ"
)

// logRequests is the root's middleware: it runs first for every page,
// endpoint and unknown path of the tree, and tells in X-Seen the method,
// the pattern and the path values id and team it saw.
//
//templstack:middleware
func logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Add("X-Chain", "log")
		w.Header().Set("X-Seen", r.Method+" "+r.Pattern+" "+r.PathValue("id")+r.PathValue("team"))
		next.ServeHTTP(w, r)
	})
}

//templstack:layout
func Layout() templ.Component { return templ.Layout("app.Layout") }

//templstack:page
func Home() templ.Component { return templ.Text("app.Home") }

//templstack:error
func Oops(status int) templ.Component { return templ.Text("app.Oops " + strconv.Itoa(status)) }

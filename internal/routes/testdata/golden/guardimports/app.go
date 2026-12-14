// Package guardimports has middleware at the root and, below a guarded
// directory, packages the root cannot import: an internal one, a command,
// one whose only file a build constraint excludes, and two that import the
// root, directly and through another. The handler registers a chain for
// each by its import path and imports none of them.
package guardimports

import (
	"net/http"

	"github.com/yspoof/templstack/internal/routes/testdata/templ"
)

// logRequests is the root's middleware.
//
//templstack:middleware
func logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Add("X-Chain", "log")
		next.ServeHTTP(w, r)
	})
}

//templstack:page
func Home() templ.Component { return templ.Text("app.Home") }

// Name is what the packages below read from the root.
const Name = "guardimports"

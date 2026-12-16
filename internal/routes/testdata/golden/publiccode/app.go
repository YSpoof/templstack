// Package publiccode has middleware at the root that guards no browser
// code (//templstack:middleware publiccode), a helper package below it, a
// section with its own publiccode middleware, and a guarded section with a
// guarded section inside it.
package publiccode

import (
	"net/http"

	"github.com/yspoof/templstack/internal/routes/testdata/templ"
)

// resolveVisitor runs first for every page, endpoint and unknown path of
// the tree, and for the code modules of the guarded sections; the code of
// the root, kit and news stays in exprs.js.
//
//templstack:middleware publiccode
func resolveVisitor(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Add("X-Chain", "resolve")
		next.ServeHTTP(w, r)
	})
}

//templstack:page
func Home() templ.Component { return templ.Text("app.Home") }

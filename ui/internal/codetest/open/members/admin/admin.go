// Package admin is the directory /members/admin of open, behind
// RequireAdmin inside the middleware of members.
package admin

import (
	"net/http"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/rx/ref"
	"github.com/yspoof/templstack/ui/gen"
)

// RequireAdmin lets X-User: admin through and answers 404 without a body
// to anyone else.
func RequireAdmin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-User") != "admin" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// Constant is the string that only the handler of this package's table
// holds.
const Constant = "openAdminConstant0d5e"

func init() {
	gen.RegisterScript("c0000004", `[[() => () => { $.go("/`+Constant+`", false); }, []], [() => "admin", []]]`)
}

// Badge writes a marker of the package's table.
func Badge() templ.Component { return ref.TextRef("c0000004.1", "admin") }

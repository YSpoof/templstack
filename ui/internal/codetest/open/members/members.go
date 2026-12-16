// Package members is the directory /members of open, behind RequireMember
// inside the root's Resolve.
package members

import (
	"net/http"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/rx/ref"
	"github.com/yspoof/templstack/ui/gen"
)

// RequireMember answers 401 without a body to a visitor without an X-User
// header; anyone else goes on.
func RequireMember(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-User") == "" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// Constant is the string that only the handler of this package's table
// holds.
const Constant = "openMembersConstant44fa"

func init() {
	gen.RegisterScript("c0000003", `[[() => () => { $.go("/`+Constant+`", false); }, []], [() => "members", []]]`)
}

// Badge writes a marker of the package's table.
func Badge() templ.Component { return ref.TextRef("c0000003.1", "members") }

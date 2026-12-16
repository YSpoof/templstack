// Package staff is the directory /staff, behind RequireStaff.
package staff

import (
	"net/http"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/rx/ref"
	"github.com/yspoof/templstack/ui/gen"
)

// RequireStaff lets X-User: staff through, its answers marked
// Cache-Control: private, no-store as a middleware that reads the session
// would; anyone else gets 403.
func RequireStaff(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-User") != "staff" {
			http.Error(w, "staff only", http.StatusForbidden)
			return
		}
		w.Header().Set("Cache-Control", "Private, No-Store")
		next.ServeHTTP(w, r)
	})
}

// Constant is the string that only the handler of this package's table
// holds.
const Constant = "staffOnlyConstant9c41"

func init() {
	gen.RegisterScript("a0000005", `[[() => () => { $.go("/`+Constant+`", false); }, []], [() => "staff", []]]`)
}

// Badge writes a marker of the package's table.
func Badge() templ.Component { return ref.TextRef("a0000005.1", "staff") }

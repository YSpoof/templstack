// Package account is the directory /account, behind RequireUser.
package account

import (
	"net/http"
	"strings"
	"sync/atomic"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/rx/ref"
	"github.com/yspoof/templstack/ui"
	"github.com/yspoof/templstack/ui/gen"
)

// Runs counts the runs of RequireUser.
var Runs atomic.Int64

// RequireUser sends a visitor without an X-User header to /signin with 303;
// anyone else goes on.
func RequireUser(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		Runs.Add(1)
		if r.Header.Get("X-User") == "" {
			http.Redirect(w, r, "/signin", http.StatusSeeOther)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// Constant is the string that only the handler of this package's table
// holds.
const Constant = "accountOnlyConstant5e1c"

// The third entry makes the module long enough to be sent compressed.
func init() {
	gen.RegisterScript("a0000002", `[[() => () => { $.go("/`+Constant+`", false); }, []], [() => "account", []], [() => "`+strings.Repeat("account ", 64)+`", []]]`)
}

// Badge writes a marker of the package's table.
func Badge() templ.Component { return ref.TextRef("a0000002.1", "account") }

// Panel is a shard of the package, served behind RequireUser.
var Panel = ui.NewShard0("account.panel", Badge)

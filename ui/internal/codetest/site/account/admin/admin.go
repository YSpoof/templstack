// Package admin is the directory /account/admin, behind RequireAdmin inside
// the middleware of account.
package admin

import (
	"net/http"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/rx/ref"
	"github.com/yspoof/templstack/ui"
	"github.com/yspoof/templstack/ui/gen"
	"github.com/yspoof/templstack/ui/internal/codetest"
	"github.com/yspoof/templstack/ui/internal/codetest/site/account"
)

// RequireAdmin lets X-User: admin through. Anyone else gets a refusal page
// rendered here, with the badge of account, whose middleware they passed,
// and with X-Refusal: own also this package's badge.
func RequireAdmin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-User") != "admin" {
			refusal.ServeHTTP(w, r)
			return
		}
		next.ServeHTTP(w, r)
	})
}

var refusal = ui.Page(func(r *http.Request) templ.Component {
	if r.Header.Get("X-Refusal") == "own" {
		return codetest.Document(account.Badge(), Badge())
	}
	return codetest.Document(account.Badge())
})

// Constant is the string that only the handler of this package's table
// holds.
const Constant = "adminOnlyConstant7f3a"

func init() {
	gen.RegisterScript("a0000004", `[[() => () => { $.go("/`+Constant+`", false); }, []], [() => "admin", []]]`)
}

// Badge writes a marker of the package's table.
func Badge() templ.Component { return ref.TextRef("a0000004.1", "admin") }

// Icon is a static component of the file that registers the package's
// first table: no marker, so no code.
func Icon() templ.Component { return templ.Raw(`<svg class="icon"></svg>`) }

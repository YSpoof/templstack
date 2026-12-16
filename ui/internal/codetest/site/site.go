// Package site is the root of the tree, without middleware, written as its
// generated routes_templstack.go would be.
package site

import (
	"net/http"
	"strings"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/rx/ref"
	"github.com/yspoof/templstack/ui/gen"
	"github.com/yspoof/templstack/ui/internal/codetest"
	"github.com/yspoof/templstack/ui/internal/codetest/site/account"
	"github.com/yspoof/templstack/ui/internal/codetest/site/account/admin"
	"github.com/yspoof/templstack/ui/internal/codetest/site/account/users"
	"github.com/yspoof/templstack/ui/internal/codetest/site/kit"
	"github.com/yspoof/templstack/ui/internal/codetest/site/staff"
)

// Path is the import path of the root.
const Path = codetest.Path + "/site"

var (
	accountChain = gen.Chain(nil, Path+"/account", account.RequireUser)
	adminChain   = gen.Chain(accountChain, Path+"/account/admin", admin.RequireAdmin)
	usersChain   = gen.Chain(accountChain, Path+"/account/users")
	staffChain   = gen.Chain(nil, Path+"/staff", staff.RequireStaff)
)

var tree = gen.Tree(gen.TreeSpec{
	Name: Path, Path: Path, Package: "site",
	Pages: []string{"/", "/account", "/account/admin", "/account/users", "/account/users/leak/{}", "/leak/{}", "/staff", "/staff/leak/{}"},
})

// Constant is the string that only the handler of the root's table holds:
// public code.
const Constant = "rootPublicConstant1d2e"

func init() {
	gen.RegisterScript("a0000001", `[[() => () => { $.go("/`+Constant+`", false); }, []], [() => "root", []]]`)
	gen.RegisterStyles("body { margin: 0 }")
}

// Badge writes a marker of the root's table.
func Badge() templ.Component { return ref.TextRef("a0000001.1", "root") }

// Badges are the badges /leak/NAME and its siblings in the sections
// render, by NAME.
var Badges = map[string]func() templ.Component{
	"root": Badge, "account": account.Badge, "accountBlock": account.Block, "users": users.Badge, "admin": admin.Badge, "staff": staff.Badge,
	"kit": kit.Badge, "adminIcon": admin.Icon, "adminLogo": admin.Logo, "adminOther": admin.Other,
}

func leak(r *http.Request) templ.Component {
	badge := Badges[r.PathValue("name")]
	if badge == nil {
		return gen.NoPage()
	}
	return codetest.Document(badge())
}

func fixed(c templ.Component) func(*http.Request) templ.Component {
	return func(*http.Request) templ.Component { return c }
}

// errorPages is the error page of every status: the root's badge.
func errorPages(*http.Request, int) []func() templ.Component {
	return []func() templ.Component{func() templ.Component { return codetest.Document(Badge()) }}
}

// Handler serves the pages of the tree and the browser files.
func Handler() http.Handler {
	mux := http.NewServeMux()
	page := func(pattern string, m *gen.Middleware, c func(*http.Request) templ.Component) {
		mux.Handle("GET "+pattern, gen.Behind(m, gen.Route(c, errorPages)))
	}
	page("/{$}", nil, fixed(codetest.Document(Badge(), kit.Badge())))
	page("/leak/{name}", nil, leak)
	page("/account", accountChain, fixed(codetest.Document(Badge(), account.Badge(), kit.Badge())))
	page("/account/admin", adminChain, fixed(codetest.Document(Badge(), account.Badge(), admin.Badge())))
	page("/account/users", usersChain, fixed(codetest.Document(users.Badge())))
	page("/account/users/leak/{name}", usersChain, leak)
	page("/staff", staffChain, fixed(codetest.Document(staff.Badge())))
	page("/staff/leak/{name}", staffChain, leak)
	mux.Handle("/", gen.RouteNotFound(errorPages))
	assets := gen.Assets()
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if gen.RefuseDevHost(w, r) {
			return
		}
		w, r = gen.Install(w, r)
		r = gen.InTree(r, tree)
		if strings.HasPrefix(r.URL.Path, gen.AssetsPath) {
			assets.ServeHTTP(w, r)
			return
		}
		mux.ServeHTTP(w, r)
	})
}

// ServiceWorker returns next with the service worker of the tree.
func ServiceWorker(next http.Handler) http.Handler {
	return gen.TreeWorker(tree, next, gen.Worker{})
}

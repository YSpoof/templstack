// Package open is the root of a third tree, written as its generated
// routes_templstack.go would be, whose root middleware is marked
// //templstack:middleware publiccode: Resolve runs before every request of
// the tree, as a middleware that resolves the visitor does, and guards no
// code, so the code of the root and of kit is in exprs.js; members, behind
// RequireMember, and members/admin, behind RequireAdmin inside it, keep
// theirs in modules served through the whole chain from Resolve. Handler
// registers the chains, with Resolve or, for the comparison of the
// package's own test, without any middleware at the root.
package open

import (
	"net/http"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/rx/ref"
	"github.com/yspoof/templstack/ui"
	"github.com/yspoof/templstack/ui/gen"
	"github.com/yspoof/templstack/ui/internal/codetest"
	"github.com/yspoof/templstack/ui/internal/codetest/open/kit"
	"github.com/yspoof/templstack/ui/internal/codetest/open/members"
	"github.com/yspoof/templstack/ui/internal/codetest/open/members/admin"
)

// Path is the import path of the root.
const Path = codetest.Path + "/open"

var tree = gen.Tree(gen.TreeSpec{
	Name: Path, Path: Path, Package: "open",
	Pages: []string{"/", "/leak/{}", "/members", "/members/admin"},
})

// Runs counts the runs of Resolve.
var Runs atomic.Int64

// Sight is what Resolve saw of a request: its pattern, path, method,
// Sec-Fetch-Dest header, the path value name, and ui.CodeRequest.
type Sight struct {
	Pattern, Path, Method, Dest, Name string
	Code                              bool
}

var seen struct {
	sync.Mutex
	list []Sight
}

// Seen returns what Resolve saw of each request since the last call.
func Seen() []Sight {
	seen.Lock()
	defer seen.Unlock()
	list := seen.list
	seen.list = nil
	return list
}

// Resolve is the root's middleware: it records what it sees of the
// request and lets every request through, as a middleware that resolves
// the visitor does.
func Resolve(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		Runs.Add(1)
		seen.Lock()
		seen.list = append(seen.list, Sight{r.Pattern, r.URL.Path, r.Method, r.Header.Get("Sec-Fetch-Dest"), r.PathValue("name"), ui.CodeRequest(r)})
		seen.Unlock()
		next.ServeHTTP(w, r)
	})
}

// Constant is the string that only the handler of the root's table holds.
const Constant = "openRootConstant3b7d"

func init() {
	gen.RegisterScript("c0000001", `[[() => () => { $.go("/`+Constant+`", false); }, []], [() => "open", []]]`)
}

// Badge writes a marker of the root's table.
func Badge() templ.Component { return ref.TextRef("c0000001.1", "open") }

// badges are the badges /leak/NAME renders, by NAME.
var badges = map[string]func() templ.Component{
	"root": Badge, "kit": kit.Badge, "members": members.Badge, "admin": admin.Badge,
}

// Handler registers the tree's chains, Resolve at the root marked
// publiccode when publicCodeRoot is set and no middleware at the root
// otherwise, and serves the pages of the tree and the browser files. A
// program calls it once.
func Handler(publicCodeRoot bool) http.Handler {
	var root *gen.Middleware
	if publicCodeRoot {
		root = gen.PublicCodeChain(nil, Path, Resolve)
		gen.Chain(root, Path+"/kit")
	}
	membersChain := gen.Chain(root, Path+"/members", members.RequireMember)
	adminChain := gen.Chain(membersChain, Path+"/members/admin", admin.RequireAdmin)
	mux := http.NewServeMux()
	page := func(pattern string, m *gen.Middleware, c func(*http.Request) templ.Component) {
		mux.Handle("GET "+pattern, gen.Behind(m, gen.Route(c, nil)))
	}
	fixed := func(c ...templ.Component) func(*http.Request) templ.Component {
		return func(*http.Request) templ.Component { return codetest.Document(c...) }
	}
	page("/{$}", root, fixed(Badge(), kit.Badge()))
	page("/leak/{name}", root, func(r *http.Request) templ.Component {
		if badge := badges[r.PathValue("name")]; badge != nil {
			return codetest.Document(badge())
		}
		return gen.NoPage()
	})
	page("/members", membersChain, fixed(Badge(), kit.Badge(), members.Badge()))
	page("/members/admin", adminChain, fixed(members.Badge(), admin.Badge()))
	assets := gen.Assets()
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w, r = gen.Install(w, r)
		r = gen.InTree(r, tree)
		if strings.HasPrefix(r.URL.Path, gen.AssetsPath) {
			assets.ServeHTTP(w, r)
			return
		}
		mux.ServeHTTP(w, r)
	})
}

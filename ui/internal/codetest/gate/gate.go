// Package gate is the root of a second tree, with middleware at its root: a
// gate that sends every request outside the framework's path to /setup,
// as a first-run or sign-in gate does, so every package of the tree is
// behind it.
package gate

import (
	"net/http"
	"strings"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/rx/ref"
	"github.com/yspoof/templstack/ui/gen"
	"github.com/yspoof/templstack/ui/internal/codetest"
	"github.com/yspoof/templstack/ui/internal/codetest/gate/parts"
)

// Path is the import path of the root.
const Path = codetest.Path + "/gate"

// Gate lets through the framework's requests, /setup, and a visitor with an
// X-User header; anyone else goes to /setup with 303.
func Gate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.URL.Path, "/_templstack/") && r.URL.Path != "/setup" && r.Header.Get("X-User") == "" {
			http.Redirect(w, r, "/setup", http.StatusSeeOther)
			return
		}
		next.ServeHTTP(w, r)
	})
}

var (
	rootChain  = gen.Chain(nil, Path, Gate)
	partsChain = gen.Chain(rootChain, Path+"/parts")
)

var tree = gen.Tree(gen.TreeSpec{Name: Path, Path: Path, Package: "gate", Pages: []string{"/", "/setup"}})

// Constant is the string that only the handler of the root's table holds.
const Constant = "gateRootConstant6f1a"

func init() {
	gen.RegisterScript("b0000001", `[[() => () => { $.go("/`+Constant+`", false); }, []], [() => "gate", []]]`)
}

// Badge writes a marker of the root's table.
func Badge() templ.Component { return ref.TextRef("b0000001.1", "gate") }

// Handler serves the pages of the tree and the browser files.
func Handler() http.Handler {
	mux := http.NewServeMux()
	page := func(pattern string, c templ.Component) {
		mux.Handle("GET "+pattern, gen.Behind(rootChain, gen.Route(func(*http.Request) templ.Component { return c }, nil)))
	}
	page("/{$}", codetest.Document(Badge()))
	page("/setup", codetest.Document(Badge(), parts.Badge()))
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

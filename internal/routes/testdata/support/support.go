// Package support stands in for the support package of the generated
// handler in the tests: it renders the recording components of the templ
// stand-in as plain text.
package support

import (
	"io"
	"net/http"
	"runtime"
	"slices"
	"strings"

	"github.com/yspoof/templstack/internal/routes/testdata/templ"
)

// AssetsPath is where Assets is mounted.
const AssetsPath = "/_templstack/"

// Assets answers with the word assets and the path.
func Assets() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, "assets "+r.URL.Path)
	})
}

// Page serves the text of the component render returns, with status 404
// when it is a NotFound component. A panic gives a plain 500.
func Page(render func(*http.Request) templ.Component) http.Handler {
	return Route(render, nil)
}

// Route serves the text of the page's component. When the page panics,
// or returns NoPage, the error pages are tried in turn with status 500 or
// 404, and the text of the first that renders is served with that status;
// when none does, the answer is the plain "internal error" or
// "404 page not found".
func Route(render func(*http.Request) templ.Component, errorPages func(*http.Request, int) []func() templ.Component) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c, ok := build(func() templ.Component { return render(r) })
		status := http.StatusInternalServerError
		if _, missing := c.(noPageComponent); ok && missing {
			status, ok = http.StatusNotFound, false
		}
		text := ""
		if ok {
			text, ok = renderText(c)
		}
		if ok {
			if _, nf := c.(notFoundComponent); nf {
				w.WriteHeader(http.StatusNotFound)
			}
			_, _ = io.WriteString(w, text)
			return
		}
		if errorPages != nil {
			for _, page := range errorPages(r, status) {
				c, ok := build(page)
				if !ok || c == nil {
					continue
				}
				if text, ok := renderText(c); ok {
					w.WriteHeader(status)
					_, _ = io.WriteString(w, text)
					return
				}
			}
		}
		if status == http.StatusNotFound {
			http.NotFound(w, r)
			return
		}
		http.Error(w, "internal error", http.StatusInternalServerError)
	})
}

// RouteNotFound serves the first error page that renders, with 404.
func RouteNotFound(errorPages func(*http.Request, int) []func() templ.Component) http.Handler {
	return Route(func(*http.Request) templ.Component { return noPage }, errorPages)
}

// NoPage is what a page function returns when the path names no page.
func NoPage() templ.Component { return noPage }

// noPageComponent is the type of noPage, comparable unlike templ.Func.
type noPageComponent struct{}

func (noPageComponent) Render(templ.Component) string { return "" }

var noPage templ.Component = noPageComponent{}

// build calls f, and reports false for a panic.
func build(f func() templ.Component) (c templ.Component, ok bool) {
	defer func() {
		if recover() != nil {
			c, ok = nil, false
		}
	}()
	return f(), true
}

// renderText renders c, and reports false for nil or a panic.
func renderText(c templ.Component) (text string, ok bool) {
	defer func() {
		if recover() != nil {
			text, ok = "", false
		}
	}()
	if c == nil {
		return "", false
	}
	return c.Render(nil), true
}

// Wrap renders outer with inner as its children.
func Wrap(outer, inner templ.Component) templ.Component {
	return templ.Func(func(templ.Component) string { return outer.Render(inner) })
}

// PageRegion renders page as it is.
func PageRegion(page templ.Component) templ.Component { return page }

type notFoundComponent struct{ c templ.Component }

func (n notFoundComponent) Render(templ.Component) string {
	if n.c == nil {
		return ""
	}
	return n.c.Render(nil)
}

// NotFound renders c, and makes Page answer 404.
func NotFound(c templ.Component) templ.Component { return notFoundComponent{c} }

// registered holds the patterns of each RegisterPages call, by the file of
// the caller, so a test binary with several route trees can tell their
// lists apart.
var registered = map[string][]string{}

// RegisterPages records patterns under the file of its caller.
func RegisterPages(patterns ...string) {
	_, file, _, _ := runtime.Caller(1)
	registered[file] = append(registered[file], patterns...)
}

// Pages returns the patterns registered from files whose path contains
// part, in the order they were registered.
func Pages(part string) []string {
	var out []string
	for file, patterns := range registered {
		if strings.Contains(file, part) {
			out = append(out, patterns...)
		}
	}
	return out
}

// FormPost answers a POST without the query parameter _form with 405, as
// the real one does, and serves any other with h.
func FormPost(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("_form") == "" {
			w.Header().Set("Allow", "GET, HEAD")
			http.Error(w, "405 method not allowed", http.StatusMethodNotAllowed)
			return
		}
		h.ServeHTTP(w, r)
	})
}

// RouteRedirect answers a redirect of the generated handler's path step,
// as the real one does: for a GET or HEAD of the runtime's navigation in
// place, 204 with the destination in X-Templstack-Redirect; for any other
// request, status with Location.
func RouteRedirect(w http.ResponseWriter, r *http.Request, to string, status int) {
	w.Header().Add("Vary", "X-Templstack-Navigate")
	if (r.Method == http.MethodGet || r.Method == http.MethodHead) && r.Header.Get("X-Templstack-Navigate") == "1" {
		w.Header().Set("X-Templstack-Redirect", to)
		w.WriteHeader(http.StatusNoContent)
		return
	}
	http.Redirect(w, r, to, status)
}

// RefuseDevHost refuses nothing: the stand-in has no development mode.
func RefuseDevHost(w http.ResponseWriter, r *http.Request) bool { return false }

// RootPackage proves nothing: the stand-in attributes nothing.
func RootPackage(name, path string) {}

// TreeSpec describes a route tree, as the real one does.
type TreeSpec struct {
	Name, Path, Package string
	Pages, Imports      []string
	Slash               bool
}

// RouteTree is a registered tree.
type RouteTree struct{ Spec TreeSpec }

// Tree records the tree's pages under the file of its caller, as
// RegisterPages does, and returns the tree.
func Tree(spec TreeSpec) *RouteTree {
	_, file, _, _ := runtime.Caller(1)
	registered[file] = append(registered[file], spec.Pages...)
	return &RouteTree{Spec: spec}
}

// InTree returns r: the stand-in serves no procedures.
func InTree(r *http.Request, t *RouteTree) *http.Request { return r }

// Worker configures TreeWorker.
type Worker struct {
	PublicFiles []string
	Source      string
}

// TreeWorker returns next: the stand-in has no service worker.
func TreeWorker(t *RouteTree, next http.Handler, w Worker) http.Handler { return next }

// Attach attaches nothing: the stand-in attributes nothing.
func Attach(t *RouteTree, m *Middleware, pkg string) {}

// Install returns w and r: the stand-in keeps no request record.
func Install(w http.ResponseWriter, r *http.Request) (http.ResponseWriter, *http.Request) {
	return w, r
}

// RouteProtect is the cross-origin protection of the standard library, as
// the real one is.
func RouteProtect(h http.Handler) http.Handler { return http.NewCrossOriginProtection().Handler(h) }

// Middleware is a chain of middleware, as Chain builds it.
type Middleware struct {
	parent *Middleware
	pkg    string
	own    []func(http.Handler) http.Handler
}

// Chain returns the chain of parent followed by middleware, for the
// directory of package pkg.
func Chain(parent *Middleware, pkg string, middleware ...func(http.Handler) http.Handler) *Middleware {
	return &Middleware{parent: parent, pkg: pkg, own: middleware}
}

// PublicCodeChain is Chain for a directory whose middleware guards no
// browser code: the stand-in serves no code, so it is Chain.
func PublicCodeChain(parent *Middleware, pkg string, middleware ...func(http.Handler) http.Handler) *Middleware {
	return Chain(parent, pkg, middleware...)
}

// Behind returns h behind m's middleware, outermost first; for nil m, h.
func Behind(m *Middleware, h http.Handler) http.Handler {
	for ; m != nil; m = m.parent {
		for _, mw := range slices.Backward(m.own) {
			h = mw(h)
		}
	}
	return h
}

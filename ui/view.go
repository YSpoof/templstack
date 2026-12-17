package ui

import (
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"unicode/utf8"

	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/ui/internal/link"
)

// Page views (stage a of client pages): the body of a page that passed the
// generator's page check as one browser function, which the generated file
// registers from init (gen.RegisterView). In this stage a view serves the
// development check on first load only: Assets serves it in development
// mode, at view-X.js in the runtime directory, X named by the module's
// content, behind the middleware that groups its package's code (code.go);
// in production it answers 404, and nothing of a view reaches exprs.js,
// pages.js, the build or a page.

// dataServed reports that the page data request is served: set by
// ServerNavigation(false), read by isData (pagedata.go).
var dataServed atomic.Bool

// ServerNavigation sets whether navigations are the server's only: true,
// the default, or false to turn on, for experiments and measurements, what
// the browser would need to render pages from data. Experimental: in this
// stage false turns on the page data request alone (a POST to a page's URL
// with X-Templstack-Data: 1, docs/pageviews.md); while true that header is
// ignored, and such a POST is answered as without it. Views and their
// development check do not depend on it.
//
// Call it at start-up, before the handler serves; it is safe to call while
// serving too. Middleware wrapped around a tree's Handler(), outside the
// chains the framework runs, sees a data request at the page's URL and
// never in the form of the resource endpoint, as the tree's own middleware
// does: a wrapper that decides by path must apply to such a POST the rule
// it applies to /_templstack/resource/ before this is set to false.
func ServerNavigation(only bool) { dataServed.Store(!only) }

// viewKind is the kind of a page view among the items of the chains
// (middleware.go), beside scriptKind.
const viewKind = "view"

// view is a registered page view: its key, the page component's qualified
// name, its source, [FUNCTION, TYPES], and the packages of the code that
// registered it, which give its route tree (viewServed).
type view struct {
	key, source string
	pkgs, inits []string
	// module is the module text as a file, built on first use.
	module func() *asset
}

// views holds the registered views by key, and by module name once a
// development request or render asked for one.
var views struct {
	sync.Mutex
	byKey  map[string]*view
	byName map[string]*view
}

func init() {
	link.RegisterView = registerView
	link.HasView = trees.hasView
	render.ViewFile = viewName
}

// registerView adds the page view key with source; generated code calls it
// from init as gen.RegisterView. A key registered twice with another source
// panics, as an expression table's does.
func registerView(key, source string) {
	if !utf8.ValidString(key) {
		panic(fmt.Sprintf("ui/gen: RegisterView: key %q is not valid UTF-8", key))
	}
	pkgs, inits, _ := callerOrigin()
	views.Lock()
	defer views.Unlock()
	if old, ok := views.byKey[key]; ok {
		if old.source != source {
			panic(fmt.Sprintf("ui/gen: RegisterView: key %q registered twice with different source", key))
		}
		return
	}
	// Its chain, as an expression table's: a view is code of its package.
	guardItem(item{viewKind, key}, pkgs)
	if views.byKey == nil {
		views.byKey = map[string]*view{}
	}
	v := &view{key: key, source: source, pkgs: pkgs, inits: inits}
	v.module = sync.OnceValue(func() *asset {
		return newAsset([]byte("import * as $ from \"./expr.js\";\nexport default " + source + ";\n"))
	})
	views.byKey[key] = v
	views.byName = nil
}

// name returns the module's name: view-, the first 12 bytes in hexadecimal
// of the SHA-256 of its text, .js.
func (v *view) name() string { return "view-" + strings.Trim(v.module().etag, `"`)[:24] + ".js" }

// viewName returns the module name of the view key, "" for none: the
// file of member v of a development render's table (render.ViewFile).
func viewName(key string) string {
	views.Lock()
	v := views.byKey[key]
	views.Unlock()
	if v == nil {
		return ""
	}
	return v.name()
}

// viewNamed returns the view whose module is name, or nil.
func viewNamed(name string) *view {
	views.Lock()
	defer views.Unlock()
	if views.byName == nil {
		views.byName = map[string]*view{}
		for _, v := range views.byKey {
			views.byName[v.name()] = v
		}
	}
	return views.byName[name]
}

// viewAddress returns the name of the view module the path of u addresses,
// and whether it addresses one: AssetsPath, the runtime directory,
// view-X.js, spelled without escapes.
func viewAddress(u *url.URL) (string, bool) {
	name, ok := strings.CutPrefix(u.Path, AssetsPath+runtimeDir()+"/")
	return name, ok && render.ViewModuleName.MatchString(name) && u.EscapedPath() == u.Path
}

// serveView answers the request for the view module name: in development
// mode only, a view of the route tree whose handler serves the request,
// through the whole chain of the group of its package as a code module is
// served (serveCode), private and revalidated; anything else is an
// unknown file (404, no-store).
func serveView(rw http.ResponseWriter, r *http.Request, name string) {
	var v *view
	if render.Dev {
		v = viewNamed(name)
	}
	if v == nil || !trees.servesView(treeOf(r.Context()), v) {
		notFound(rw, r)
		return
	}
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		methodNotAllowed(rw, "GET, HEAD")
		return
	}
	serve := func(rw http.ResponseWriter, r *http.Request) {
		cache := "private, no-cache"
		if set := strings.Join(rw.Header().Values("Cache-Control"), ", "); strings.Contains(strings.ToLower(set), "no-store") {
			cache = set
		}
		serveFile(rw, r, name, v.module(), "text/javascript; charset=utf-8", cache)
	}
	if group := codeGroupOf(chainOf(viewKind, v.key)); group != nil {
		serveChain(rw, r, group, serve)
		return
	}
	serve(rw, r)
}

// servesView reports whether the handler of tree t serves the view v: t is
// a registered tree, and the one of the packages that registered v, found
// as for a procedure (resolve); without a tree, only a program without
// trees serves it.
func (s *treeSet) servesView(t *link.Tree, v *view) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if t == nil {
		return len(s.list) == 0
	}
	m := &member{pkgs: v.pkgs, inits: v.inits}
	s.resolve(item{viewKind, v.key}, m)
	return s.registered(t) && m.tree == t
}

// hasView reports whether a tree of s has a page of pattern, a route's
// pattern without its method (/posts/{id}), and whether that page, the
// first tree's that has it, has a registered view (uitest.HasView).
// Parameters match whatever their names, as for the mux.
func (s *treeSet) hasView(pattern string) (page, has bool) {
	pattern = pageForm(pattern)
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, t := range s.list {
		for p, key := range t.Spec.Views {
			if pageForm(p) == pattern {
				views.Lock()
				has = views.byKey[key] != nil
				views.Unlock()
			}
		}
		if has || slices.Contains(t.Spec.Pages, pattern) {
			return true, has
		}
	}
	return false, false
}

// paramName matches a parameter of a route's pattern, {NAME} or
// {NAME...}.
var paramName = regexp.MustCompile(`\{[^{}/]*?(\.\.\.)?\}`)

// pageForm returns a route's pattern as the page list writes it
// (RegisterPages): /posts/{id} as /posts/{}, /files/{rest...} as
// /files/{...}, the root page's /{$} as /.
func pageForm(pattern string) string {
	return paramName.ReplaceAllString(strings.TrimSuffix(pattern, "{$}"), "{$1}")
}

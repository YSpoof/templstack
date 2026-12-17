package ui

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"maps"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"unicode/utf8"

	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/ui/internal/link"
)

// Page views (stage a of client pages): the body of a page that passed the
// generator's page check as one browser function, which the generated file
// registers from init (gen.RegisterView), with the handles it reads (the
// resources and procedures after its parameters). A view serves the
// development check on first load: Assets serves it in development mode,
// at view-X.js in the runtime directory, behind the middleware that groups
// its package's code (code.go), X named by the module's content, or for a
// guarded view by its group and key (name). Once
// ServerNavigation(false) turned it on (an experiment: navigations the
// browser renders, viewnav.go), a view is served in production too, under
// the rules of code modules, and pages.js names the views of a tree's
// pages; with the default, a view answers 404 in production, and nothing
// of it reaches exprs.js, pages.js, the build or a page.

// dataServed reports that the page data request is served, and views with
// it: set by ServerNavigation(false), read by isData (pagedata.go), the
// serving of views and pages.js.
var dataServed atomic.Bool

// ServerNavigation sets whether navigations are the server's only: true,
// the default, or false to turn on, for experiments and measurements, what
// the browser needs to render pages from data. Experimental: false turns on
// the page data request (a POST to a page's URL with X-Templstack-Data: 1,
// docs/pageviews.md), its form for a navigation (X-Templstack-Navigate and
// X-Templstack-Frame beside it, answered with the page's layouts around an
// empty page region, viewnav.go), the views' modules in production, and
// the views export of pages.js, which names them, so pages.js changes its
// name; while true that header is ignored, such a POST is answered as
// without it, and every file and page is the same as without views. The
// development check does not depend on it.
//
// Call it at start-up, before the handler serves; it is safe to call while
// serving too, but the pages open in browsers then name another build.
// Middleware wrapped around a tree's Handler(), outside the chains the
// framework runs, sees a data request at the page's URL and never in the
// form of the resource endpoint, as the tree's own middleware does: a
// wrapper that decides by path must apply to such a POST the rule it
// applies to /_templstack/resource/ before this is set to false.
func ServerNavigation(only bool) { dataServed.Store(!only) }

// viewKind is the kind of a page view among the items of the chains
// (middleware.go), beside scriptKind.
const viewKind = "view"

// view is a registered page view: its key, the page component's qualified
// name, its source, [FUNCTION, TYPES], its reads (a function, or null for
// a view that navigates through the server), the payload of its handles
// (the captures after its parameters, render.Payload), and the packages of
// the code that registered it, which give its route tree (viewServed).
type view struct {
	key, source, reads, handles string
	pkgs, inits                 []string
	// module is the module text as a file, built on first use.
	module func() *asset
}

// views holds the registered views by key, and by module name once a
// request or render asked for one, under the chains of chains (a guarded
// view's name follows its group); version counts the registrations.
var views struct {
	sync.Mutex
	byKey   map[string]*view
	byName  map[string]*view
	chains  uint64
	version int
}

func init() {
	link.RegisterView = registerView
	link.HasView = trees.hasView
	link.RendersInBrowser = trees.rendersInBrowser
	render.ViewFile = viewName
}

// registerView adds the page view key with source, reads and handles;
// generated code calls it from init as gen.RegisterView. A key registered
// twice with another source or reads panics, as an expression table's
// does, and so does a handle the wire format cannot write.
func registerView(key, source, reads string, handles []any) {
	if !utf8.ValidString(key) {
		panic(fmt.Sprintf("ui/gen: RegisterView: key %q is not valid UTF-8", key))
	}
	payload, err := render.Payload(handles)
	if err != nil {
		panic(fmt.Sprintf("ui/gen: RegisterView: key %q: %v", key, err))
	}
	pkgs, inits, _ := callerOrigin()
	views.Lock()
	defer views.Unlock()
	if old, ok := views.byKey[key]; ok {
		if old.source != source || old.reads != reads {
			panic(fmt.Sprintf("ui/gen: RegisterView: key %q registered twice with different source", key))
		}
		return
	}
	// Its chain, as an expression table's: a view is code of its package.
	guardItem(item{viewKind, key}, pkgs)
	if views.byKey == nil {
		views.byKey = map[string]*view{}
	}
	v := &view{key: key, source: source, reads: reads, handles: payload, pkgs: pkgs, inits: inits}
	v.module = sync.OnceValue(v.text)
	views.byKey[key] = v
	views.byName = nil
	views.version++
}

// text returns the module of v, built once its chain is known: the view
// as its default export; handles, the payloads of its handles; code, the
// code module its markers need, its group's (codeName), or null for a
// package of no group and for a group without an expression table, which
// has no module (buildCode); reads, the function of the page's parameters
// that lists the reads of its first render, or null:
//
//	import * as $ from "./expr.js";
//	export default [FUNCTION, TYPES];
//	export const handles = ["posts.list"];
//	export const code = "code-0123456789abcdef01234567.js";
//	export const reads = (c0) => {
//	return [[1, [c0]]];
//	};
func (v *view) text() *asset {
	code := "null"
	if group := codeGroupOf(chainOf(viewKind, v.key)); group != nil && groupHasCode(group.Package) {
		code = `"` + codeName(group.Package) + `"` // code-HEX.js: nothing to escape
	}
	return newAsset([]byte("import * as $ from \"./expr.js\";\nexport default " + v.source + ";\nexport const handles = " + v.handles + ";\nexport const code = " + code + ";\nexport const reads = " + v.reads + ";\n"))
}

// groupHasCode reports whether a registered expression table belongs to
// the code group of the package pkg: only then is that group's code module
// served (buildCode).
func groupHasCode(pkg string) bool {
	registry.Lock()
	keys := slices.Collect(maps.Keys(registry.sources))
	registry.Unlock()
	return slices.ContainsFunc(keys, func(key string) bool {
		group := codeGroupOf(chainOf(scriptKind, key))
		return group != nil && group.Package == pkg
	})
}

// name returns the module's name: view-, 12 bytes in hexadecimal, .js. A
// view of no code group, public and immutable once served for navigation
// (serveView), takes the first 12 bytes of the SHA-256 of its text, so a
// name never names other bytes. A guarded view takes, as a code module
// does (codeName), those of the SHA-256 of its group's package and its
// key: pages.js is public, and a name made of the text would confirm a
// guess of it. Its address stays across changes of its text: it is
// revalidated by its ETag, and its text goes into the build value
// (guardedViews).
func (v *view) name() string {
	if group := codeGroupOf(chainOf(viewKind, v.key)); group != nil {
		sum := sha256.Sum256([]byte(group.Package + "\x00" + v.key))
		return "view-" + hex.EncodeToString(sum[:12]) + ".js"
	}
	return "view-" + strings.Trim(v.module().etag, `"`)[:24] + ".js"
}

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
	chains := chainsVersion.Load()
	views.Lock()
	defer views.Unlock()
	if views.byName == nil || views.chains != chains {
		views.byName, views.chains = map[string]*view{}, chains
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

// serveView answers the request for the view module name, a view of the
// route tree whose handler serves the request: once ServerNavigation(false)
// turned views on, as a code module: public and immutable for a package of
// no code group, else through the whole chain of its group as serveCode
// serves one, private and revalidated; with the default, in development
// mode only, always the latter. Anything else is an unknown file (404,
// no-store).
func serveView(rw http.ResponseWriter, r *http.Request, name string) {
	var v *view
	served := dataServed.Load()
	if render.Dev || served {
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
	group := codeGroupOf(chainOf(viewKind, v.key))
	if served && group == nil {
		serveFile(rw, r, name, v.module(), "text/javascript; charset=utf-8", immutableCache)
		return
	}
	serve := func(rw http.ResponseWriter, r *http.Request) {
		cache := "private, no-cache"
		if set := strings.Join(rw.Header().Values("Cache-Control"), ", "); strings.Contains(strings.ToLower(set), "no-store") {
			cache = set
		}
		serveFile(rw, r, name, v.module(), "text/javascript; charset=utf-8", cache)
	}
	if group != nil {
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
	t, v := s.pageView(pageForm(pattern))
	return t != nil, v != nil
}

// pageView returns the first tree of s that has a page of pattern, in the
// form the page list writes it, and that page's registered view, or nil.
func (s *treeSet) pageView(pattern string) (*link.Tree, *view) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, t := range s.list {
		for p, key := range t.Spec.Views {
			views.Lock()
			v := views.byKey[key]
			views.Unlock()
			if pageForm(p) == pattern && v != nil {
				return t, v
			}
		}
		if slices.Contains(t.Spec.Pages, pattern) {
			return t, nil
		}
	}
	return nil, nil
}

// wideInts reports that int is 64 bits wide, as the browser reads an int
// parameter (int64's range): elsewhere pages.js names no view. A variable
// for the tests.
var wideInts = strconv.IntSize == 64

// viewsFile is a tree's pages.js with views, and the registrations of
// views (views.version) and chains (chainsVersion) it was built after.
type viewsFile struct {
	version int
	chains  uint64
	file    *asset
}

// viewPages returns pages, the pages.js of t, with the export views: the
// module name of the registered view of each page of t whose reads are
// known before rendering, by the page's pattern as the list writes it
// (pageForm), sorted:
//
//	export default ["/","/posts/{}"];
//	export const views = {"/posts/{}":"view-0123456789abcdef01234567.js"};
//
// It is pages itself, byte for byte, for a tree without such a page, for a
// tree whose addresses end in a slash (TreeSpec.Slash) and where int is
// narrower than 64 bits (wideInts). Built on first use, once the views'
// chains are known, and again after a view or a chain is registered.
func (s *treeSet) viewPages(t *link.Tree, pages *asset) *asset {
	chains := chainsVersion.Load()
	views.Lock()
	version := views.version
	views.Unlock()
	s.mu.RLock()
	cached := s.withViews[t]
	s.mu.RUnlock()
	if cached.file != nil && cached.version == version && cached.chains == chains {
		return cached.file
	}
	file := pages
	if names := viewNames(t); len(names) > 0 {
		body, err := json.Marshal(names, json.Deterministic(true), jsontext.EscapeForJS(true))
		if err != nil {
			panic(err) // patterns and module names are valid UTF-8
		}
		file = newAsset(append(slices.Clone(pages.body), "export const views = "+string(body)+";\n"...))
	}
	s.mu.Lock()
	if s.withViews == nil {
		s.withViews = map[*link.Tree]viewsFile{}
	}
	s.withViews[t] = viewsFile{version, chains, file}
	s.mu.Unlock()
	return file
}

// navigableViews returns the registered views of t's pages whose reads are
// known before rendering, by page pattern as the list writes it, nil for
// none: a view whose reads are null navigates through the server.
func navigableViews(t *link.Tree) map[string]*view {
	var found map[string]*view
	for pattern, key := range t.Spec.Views {
		views.Lock()
		v := views.byKey[key]
		views.Unlock()
		if !navigable(t, v) {
			continue
		}
		if found == nil {
			found = map[string]*view{}
		}
		found[pageForm(pattern)] = v
	}
	return found
}

// navigable reports whether pages.js of the tree t names v, a registered
// view or nil: t's addresses end without a slash (TreeSpec.Slash), int is
// 64 bits wide (wideInts) and v's reads are known before rendering. Only
// this package's tests ask without a tree (routeView).
func navigable(t *link.Tree, v *view) bool {
	return v != nil && v.reads != "null" && wideInts && (t == nil || !t.Spec.Slash)
}

// viewNames returns the module names of navigableViews(t), by page pattern
// (viewPages), nil for none.
func viewNames(t *link.Tree) map[string]string {
	var names map[string]string
	for pattern, v := range navigableViews(t) {
		if names == nil {
			names = map[string]string{}
		}
		names[pattern] = v.name()
	}
	return names
}

// guardedViews returns, once ServerNavigation(false) turned views on, the
// content hash of the modules of t's guarded views that pages.js names, ""
// for none: their names do not change with their text (name), so the build
// value takes their content from here, as it takes the code modules'.
func guardedViews(t *link.Tree) string {
	if !dataServed.Load() {
		return ""
	}
	files := map[string]*asset{}
	for _, v := range navigableViews(t) {
		if codeGroupOf(chainOf(viewKind, v.key)) != nil {
			files[v.name()] = v.module()
		}
	}
	if len(files) == 0 {
		return ""
	}
	return contentHash(files, func(a *asset) string { return a.etag })
}

// rendersInBrowser reports whether a tree of s has a page of pattern, a
// route's pattern without its method, and whether the pages.js of the
// first tree that has it names its view (uitest.RendersInBrowser).
func (s *treeSet) rendersInBrowser(pattern string) (page, renders bool) {
	t, v := s.pageView(pageForm(pattern))
	return t != nil, dataServed.Load() && navigable(t, v)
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

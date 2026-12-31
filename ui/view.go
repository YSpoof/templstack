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

// Page views: the body of a page that passed the generator's page check as
// one browser function, which the generated file registers from init
// (gen.RegisterView), with the handles it reads (the resources and
// procedures after its parameters). A view serves the development check on
// first load: Assets serves it in development mode, at view-X.js in the
// runtime directory, behind the middleware that groups its package's code
// (code.go), X named by the module's content, or for a guarded view by its
// group and key (name). In production a view is served, under the rules of
// code modules, and named in its tree's pages.js, in two cases: the view
// of an ssr=false page (pagemode.go), which the browser renders at a
// document load, and every view once ServerNavigation(false) turned on
// the navigations the browser renders (an experiment, viewnav.go). Any
// other view answers 404 in production, and nothing of it reaches
// exprs.js, pages.js, the build or a page.

// dataServed reports that the page data request is served for every page
// with a view, and every view with it: set by ServerNavigation(false),
// read by isData (pagedata.go), the serving of views and pages.js.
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
// without it, and every file and page is the same as without views, but
// for the pages marked ssr=false, which the browser renders in either
// case: their data request, view navigation and view modules are served,
// and pages.js names their views. The development check does not depend on
// it.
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
	key, source, reads string
	pkgs, inits        []string
	// handles are the payload of its handles and the names of the forms
	// among them, read and written at first use (viewHandles): a generated
	// init registers the view before the inits of the package's later
	// files have assigned what the handles' declarations read.
	handles func() (viewHandleSet, error)
	// module is the module text as a file, built on first use.
	module func() *asset
}

// viewHandleSet is what a view's handles give: their payload and the
// forms among them, by name, sorted.
type viewHandleSet struct {
	payload string
	forms   []string
}

// views holds the registered views by key, and by module name once a
// request or render asked for one (views of equal text share a name),
// under the chains of chains (a guarded view's name follows its group);
// version counts the registrations.
var views struct {
	sync.Mutex
	byKey   map[string]*view
	byName  map[string][]*view
	chains  uint64
	version int
}

func init() {
	link.RegisterView = addView
	link.HasView = trees.hasView
	link.RendersInBrowser = trees.rendersInBrowser
	render.ViewFile = viewName
}

// addView adds the page view key with source, reads and the handles
// handles gives, named names (nil for unnamed); generated code calls it
// from init as gen.RegisterView. A key registered twice with another
// source or reads panics, as an expression table's does. The handles are
// read at first use, a declaration still invalid then, at start-up
// (checkViews).
func addView(key, source, reads string, names []string, handles func() []any) {
	if !utf8.ValidString(key) {
		panic(fmt.Sprintf("ui/gen: RegisterView: key %q is not valid UTF-8", key))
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
	v := &view{key: key, source: source, reads: reads, pkgs: pkgs, inits: inits}
	v.handles = sync.OnceValues(func() (viewHandleSet, error) { return viewHandles(key, names, handles) })
	v.module = sync.OnceValue(v.text)
	views.byKey[key] = v
	views.byName = nil
	views.version++
}

// checkViews panics, naming the view and the handle, for a registered view
// whose handles are not what a view may carry once every package's init
// ran: a handle never created, one the wire format cannot write (handles
// are read at first use, so that a generated init reads no package-level
// value). Assets calls it, when a tree's Handler builds its parts.
func checkViews() {
	views.Lock()
	list := slices.SortedFunc(maps.Values(views.byKey), func(a, b *view) int { return strings.Compare(a.key, b.key) })
	views.Unlock()
	for _, v := range list {
		if _, err := v.handles(); err != nil {
			panic(err.Error())
		}
	}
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
	set, err := v.handles()
	if err != nil {
		panic(err.Error()) // checkViews panicked at start-up with it
	}
	code := "null"
	if group := v.group(); group != nil && groupHasCode(group.Package) {
		code = `"` + codeName(group.Package) + `"` // code-HEX.js: nothing to escape
	}
	return newAsset([]byte("import * as $ from \"./expr.js\";\n" + builderImports(v.source) + "export default " + withFiles(v.source) + ";\nexport const handles = " + set.payload + ";\nexport const code = " + code + ";\nexport const reads = " + v.reads + ";\n"))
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
	if group := v.group(); group != nil {
		sum := sha256.Sum256([]byte(group.Package + "\x00" + v.key))
		return "view-" + hex.EncodeToString(sum[:12]) + ".js"
	}
	return contentName("view", v.module())
}

// viewOf returns the registered view key, or nil.
func viewOf(key string) *view {
	views.Lock()
	defer views.Unlock()
	return views.byKey[key]
}

// group returns the code group of v: the chain of the innermost directory
// whose middleware guards its package's code (codeGroupOf), nil for none.
func (v *view) group() *link.Middleware { return codeGroupOf(chainOf(viewKind, v.key)) }

// viewName returns the module name of the view key, "" for none: the
// file of member v of a development render's table (render.ViewFile).
func viewName(key string) string {
	v := viewOf(key)
	if v == nil {
		return ""
	}
	return v.name()
}

// viewsNamed returns the views whose module is name: more than one when
// views of no code group have the same text, two static pages' say, of
// one route tree or of several, so the same content name; each tree
// serves its own (viewNamed). A guarded view never shares its name, which
// hashes its group's package and its key (name).
func viewsNamed(name string) []*view {
	chains := chainsVersion.Load()
	views.Lock()
	defer views.Unlock()
	if views.byName == nil || views.chains != chains {
		views.byName, views.chains = map[string][]*view{}, chains
		for _, v := range views.byKey {
			views.byName[v.name()] = append(views.byName[v.name()], v)
		}
	}
	return views.byName[name]
}

// viewNamed returns the view whose module is name that the handler of
// tree t serves (servesView), or nil: of two views of t with equal text,
// which share the name, the one of an ssr=false page (browserRenders),
// whose module is served whatever ServerNavigation says (serveView), so
// the order of the registry never decides whether a module answers.
func (s *treeSet) viewNamed(t *link.Tree, name string) *view {
	var found *view
	for _, v := range viewsNamed(name) {
		switch {
		case !s.servesView(t, v):
		case browserRenders(t, v):
			return v
		case found == nil:
			found = v
		}
	}
	return found
}

// viewAddress returns the name of the view module the path of u addresses,
// and whether it addresses one: view-X.js in the runtime directory
// (runtimeFile).
func viewAddress(u *url.URL) (string, bool) {
	return runtimeFile(u, render.ViewModuleName)
}

// serveView answers the request for the view module name, a view of the
// route tree whose handler serves the request: once ServerNavigation(false)
// turned views on, or for the view of an ssr=false page of the tree
// (browserRenders), as a code module: public and immutable for a package of
// no code group, else through the whole chain of its group as serveCode
// serves one, private and revalidated; with the default, in development
// mode only, always the latter. Anything else, any method but GET and
// HEAD included, is an unknown file (404, no-store), answered before the
// lookup, so no answer before the chain tells an existing view.
func serveView(rw http.ResponseWriter, r *http.Request, name string) {
	if !isGetOrHead(r) {
		answerNotFound(rw, r)
		return
	}
	t := treeOf(r.Context())
	v := trees.viewNamed(t, name)
	served := v != nil && (dataServed.Load() || browserRenders(t, v))
	if v == nil || !render.Dev && !served {
		answerNotFound(rw, r)
		return
	}
	group := v.group()
	if served && group == nil {
		serveFile(rw, r, name, v.module(), "text/javascript; charset=utf-8", immutableCache)
		return
	}
	serve := func(rw http.ResponseWriter, r *http.Request) { servePrivate(rw, r, name, v.module()) }
	if group != nil {
		serveGuarded(rw, r, group, serve)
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

// hasView returns how many trees of s, only alone unless nil, have a page
// of pattern, a route's pattern without its method (/posts/{id}), and
// whether that page, the last such tree's, has a registered view
// (uitest.HasView). Parameters match whatever their names, as for the
// mux.
func (s *treeSet) hasView(only *link.Tree, pattern string) (trees int, has bool) {
	trees, _, v := s.pageView(only, pageForm(pattern))
	return trees, v != nil
}

// pageView returns how many trees of s, only alone unless nil, have a page
// of pattern, in the form the page list writes it, the last of them, and
// that tree's registered view of the page, or nil.
func (s *treeSet) pageView(only *link.Tree, pattern string) (trees int, t *link.Tree, v *view) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, each := range s.list {
		if only != nil && each != only {
			continue
		}
		if page, found := treePage(each, pattern); page {
			trees, t, v = trees+1, each, found
		}
	}
	return trees, t, v
}

// treePage reports whether t has a page of pattern, in the form the page
// list writes it, and returns that page's registered view, or nil.
func treePage(t *link.Tree, pattern string) (bool, *view) {
	for p, key := range t.Spec.Views {
		if v := viewOf(key); pageForm(p) == pattern && v != nil {
			return true, v
		}
	}
	return slices.Contains(t.Spec.Pages, pattern), nil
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
	all     bool // views on: every navigable page's (served)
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
// For a tree whose addresses end in a slash (TreeSpec.Slash) the export
// slash says so after views, for the browser to send a navigation to the
// address the server answers (navigateView.js):
//
//	export const slash = true;
//
// It is pages itself, byte for byte, for a tree without such a page and
// where int is narrower than 64 bits (wideInts). With the default ServerNavigation(true)
// it names the views of the tree's ssr=false pages alone, and none for a
// tree without one. The export csr, after views, lists the patterns of the
// tree's ssr=false pages, whose views the browser renders at a document
// load, sorted, and is absent without one:
//
//	export const csr = ["/report"];
//
// Built on first use, once the views' chains are known, and again after a
// view or a chain is registered.
func (s *treeSet) viewPages(t *link.Tree, pages *asset) *asset {
	chains := chainsVersion.Load()
	views.Lock()
	version := views.version
	views.Unlock()
	s.mu.RLock()
	cached := s.withViews[t]
	s.mu.RUnlock()
	all := dataServed.Load()
	if cached.file != nil && cached.version == version && cached.chains == chains && cached.all == all {
		return cached.file
	}
	file := pages
	if names := viewNames(t); len(names) > 0 {
		body, err := json.Marshal(names, json.Deterministic(true), jsontext.EscapeForJS(true))
		if err != nil {
			panic(err) // patterns and module names are valid UTF-8
		}
		text := "export const views = " + string(body) + ";\n"
		if t.Spec.Slash {
			text += "export const slash = true;\n"
		}
		file = newAsset(append(slices.Clone(pages.body), text...))
	}
	if csr := slices.Sorted(maps.Keys(navigableViews(t, false))); len(csr) > 0 {
		body, err := json.Marshal(csr, jsontext.EscapeForJS(true))
		if err != nil {
			panic(err)
		}
		file = newAsset(append(slices.Clone(file.body), "export const csr = "+string(body)+";\n"...))
	}
	s.mu.Lock()
	if s.withViews == nil {
		s.withViews = map[*link.Tree]viewsFile{}
	}
	s.withViews[t] = viewsFile{version, chains, all, file}
	s.mu.Unlock()
	return file
}

// navigableViews returns the registered views of t's pages whose reads are
// known before rendering, by page pattern as the list writes it: a view
// whose reads are null navigates through the server, and a csr=false page
// has no view the browser could render. Without all, only the views of
// ssr=false pages.
func navigableViews(t *link.Tree, all bool) map[string]*view {
	found := map[string]*view{}
	for pattern, key := range t.Spec.Views {
		v := viewOf(key)
		if navigable(v) && t.Spec.Modes[pattern] != link.CSROff && (all || t.Spec.Modes[pattern] == link.SSROff) {
			found[pageForm(pattern)] = v
		}
	}
	return found
}

// navigable reports whether pages.js names v, a registered view or nil,
// for its page: int is 64 bits wide (wideInts) and v's reads are known
// before rendering.
func navigable(v *view) bool {
	return v != nil && v.reads != "null" && wideInts
}

// viewNames returns the module names of the views pages.js names, by page
// pattern (viewPages): every navigable page's once ServerNavigation(false)
// turned views on, else the ssr=false pages'.
func viewNames(t *link.Tree) map[string]string {
	names := map[string]string{}
	for pattern, v := range navigableViews(t, dataServed.Load()) {
		names[pattern] = v.name()
	}
	return names
}

// guardedViews returns the content hash of the modules of t's guarded views
// that pages.js names (viewNames), "" for none: their names do not change
// with their text (name), so the build value takes their content from here,
// as it takes the code modules'.
func guardedViews(t *link.Tree) string {
	files := map[string]*asset{}
	for _, v := range navigableViews(t, dataServed.Load()) {
		if v.group() != nil {
			files[v.name()] = v.module()
		}
	}
	if len(files) == 0 {
		return ""
	}
	return contentHash(files, func(a *asset) string { return a.etag })
}

// rendersInBrowser returns how many trees of s, only alone unless nil,
// have a page of pattern, a route's pattern without its method, and
// whether the pages.js of the last such tree names its view
// (uitest.RendersInBrowser).
func (s *treeSet) rendersInBrowser(only *link.Tree, pattern string) (trees int, renders bool) {
	trees, t, v := s.pageView(only, pageForm(pattern))
	return trees, (dataServed.Load() || browserRenders(t, v)) && navigable(v)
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

package ui

import (
	"net/http"
	"strings"
	"sync"
	"testing"

	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/ui/internal/link"
)

// The views of these tests behind middleware, by key: one whose package's
// middleware guards code, one marked public-code.
const (
	viewGuarded     = "uiViewTest.Guarded"
	viewGuardedCode = "uiViewTest.GuardedCode"
	viewPublic      = "uiViewTest.Public"
	viewServer      = "uiViewTest.Server"
)

// withViewChain puts the view key, registered, behind the chain of mw, below no other,
// for the rest of the test; public marks the chain public-code. It returns
// how many times mw ran, which refuses a request with X-Test: refuse.
func withViewChain(t *testing.T, key string, public bool) *int {
	t.Helper()
	runs := new(int)
	mw := func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
			*runs++
			if r.Header.Get("X-Test") == "refuse" {
				http.Error(rw, "403 forbidden", http.StatusForbidden)
				return
			}
			next.ServeHTTP(rw, r)
		})
	}
	m := &link.Middleware{Package: "test " + key, Own: []func(http.Handler) http.Handler{mw}, PublicCode: public}
	guards.Lock()
	it := item{viewKind, key}
	old := guards.items[it]
	guards.items[it] = &origin{chain: m}
	guards.Unlock()
	chainsVersion.Add(1)
	t.Cleanup(func() {
		guards.Lock()
		defer guards.Unlock()
		restoreItem(it, old)
		chainsVersion.Add(1)
	})
	return runs
}

// A guarded view is named as a code module is, by its group's package and
// its key: another text under the same key keeps the name, which is no
// hash of the text, so pages.js, which lists it, confirms no guess of its
// markup; it is revalidated by its ETag, and its content goes into the
// build value instead. A view of no group stays named by its content and
// immutable.
func TestViewGuardedName(t *testing.T) {
	setDev(t, false)
	withPageData(t)
	registerView(viewGuarded, `[() => (b) => "guarded", []]`, "() => []", nil)
	registerView(viewPublic, `[() => (b) => "public", []]`, "() => []", nil)
	withViewChain(t, viewGuarded, false)
	withViewChain(t, viewPublic, true)
	other := &view{key: viewGuarded, source: `[() => (b) => "other", []]`, reads: "() => []", handles: func() (viewHandleSet, error) { return viewHandleSet{payload: "[]"}, nil }}
	other.module = sync.OnceValue(other.text)
	guarded := viewName(viewGuarded)
	contentName := func(a *asset) string { return "view-" + strings.Trim(a.etag, `"`)[:24] + ".js" }
	if !render.ViewModuleName.MatchString(guarded) || other.name() != guarded {
		t.Errorf("guarded names %q and %q", guarded, other.name())
	}
	if guarded == contentName(viewsNamed(guarded)[0].module()) || guarded == contentName(other.module()) {
		t.Errorf("guarded name %q is the hash of the text", guarded)
	}
	public := viewName(viewPublic)
	if public != contentName(viewsNamed(public)[0].module()) {
		t.Errorf("public name %q is not its content's", public)
	}
	rw := getView(http.MethodGet, guarded, nil)
	if rw.Code != http.StatusOK || rw.Header().Get("Cache-Control") != "private, no-cache" || rw.Header().Get("ETag") == "" {
		t.Errorf("guarded: %d %v", rw.Code, rw.Header())
	}
	if rw := getView(http.MethodGet, public, nil); rw.Code != http.StatusOK || rw.Header().Get("Cache-Control") != immutableCache {
		t.Errorf("public: %d %v", rw.Code, rw.Header())
	}
	var s treeSet
	spec := treeSpec(webRoot)
	spec.Pages = []string{"/g", "/p"}
	spec.Views = map[string]string{"/g": viewGuarded, "/p": viewPublic}
	tree := s.addTree(spec)
	if got := pagesText(&s, tree); !strings.Contains(got, `"/g":"`+guarded+`"`) || !strings.Contains(got, `"/p":"`+public+`"`) {
		t.Errorf("pages.js: %q", got)
	}
	if code := s.treeFiles()[0].code; code == "" {
		t.Error("the build value leaves out the guarded view's content")
	}
	ServerNavigation(true)
	if code := s.treeFiles()[0].code; code != "" {
		t.Errorf("with the default, the build value takes views: %q", code)
	}
}

// A view's module exports its function and capture types (default), the
// payloads of its handles, the captures after its parameters (handles),
// and the code module its markers need (code): its group's, or null for a
// package whose code is public or whose group has no expression table.
func TestViewModuleExports(t *testing.T) {
	want := "import * as $ from \"./expr.js\";\nexport default " + viewSource + ";\nexport const handles = [\"uiResourceTest.rows\",\"uiCallTest.none\"];\nexport const code = null;\nexport const reads = " + viewReads + ";\n"
	if got := string(viewsNamed(viewName(viewIndex))[0].module().body); got != want {
		t.Errorf("module:\n%s\nwant:\n%s", got, want)
	}
	// A guarded package without an expression table has no code module:
	// its view names none, which the browser would fail to load.
	registerView(viewGuarded, `[() => (b) => "guarded", []]`, "() => []", nil)
	withViewChain(t, viewGuarded, false)
	want = "import * as $ from \"./expr.js\";\nexport default [() => (b) => \"guarded\", []];\nexport const handles = [];\nexport const code = null;\nexport const reads = () => [];\n"
	if got := string(viewsNamed(viewName(viewGuarded))[0].module().body); got != want {
		t.Errorf("guarded module without code:\n%s\nwant:\n%s", got, want)
	}
	registerView(viewGuardedCode, `[() => (b) => "x", []]`, "() => []", nil)
	withViewChain(t, viewGuardedCode, false)
	registerScript(viewGuardedCode, "[]")
	guards.Lock()
	tableItem := item{scriptKind, viewGuardedCode}
	oldTable := guards.items[tableItem]
	guards.items[tableItem] = guards.items[item{viewKind, viewGuardedCode}]
	guards.Unlock()
	t.Cleanup(func() {
		guards.Lock()
		defer guards.Unlock()
		restoreItem(tableItem, oldTable)
	})
	want = "import * as $ from \"./expr.js\";\nexport default [() => (b) => \"x\", []];\nexport const handles = [];\nexport const code = \"" + codeName("test "+viewGuardedCode) + "\";\nexport const reads = () => [];\n"
	if got := string(viewsNamed(viewName(viewGuardedCode))[0].module().body); got != want {
		t.Errorf("guarded module:\n%s\nwant:\n%s", got, want)
	}
}

// Scenario "Views served for navigation": once ServerNavigation(false)
// turned them on, a view is served in production as a code module is: one
// of no code group (a public-code chain's included) public and immutable,
// without its chain running; a guarded one behind its group's whole chain,
// whose refusal is the answer, private and revalidated. With the default,
// production answers 404 again.
func TestViewServedForNavigation(t *testing.T) {
	setDev(t, false)
	withPageData(t)
	registerView(viewPublic, `[() => (b) => "public", []]`, "() => []", nil)
	registerView(viewGuarded, `[() => (b) => "guarded", []]`, "() => []", nil)
	publicRuns := withViewChain(t, viewPublic, true)
	guardedRuns := withViewChain(t, viewGuarded, false)
	for _, key := range []string{viewIndex, viewPublic} {
		name := viewName(key)
		rw := getView(http.MethodGet, name, nil)
		if rw.Code != http.StatusOK || rw.Body.String() != string(viewsNamed(name)[0].module().body) ||
			rw.Header().Get("Cache-Control") != immutableCache || rw.Header().Get("Content-Type") != "text/javascript; charset=utf-8" {
			t.Errorf("%s: %d %v %q", key, rw.Code, rw.Header(), rw.Body)
		}
	}
	if *publicRuns != 0 {
		t.Errorf("the public-code chain ran %d times", *publicRuns)
	}
	guarded := viewName(viewGuarded)
	if rw := getView(http.MethodGet, guarded, nil); rw.Code != http.StatusOK || rw.Header().Get("Cache-Control") != "private, no-cache" || *guardedRuns != 1 {
		t.Errorf("guarded: %d %v, %d runs", rw.Code, rw.Header(), *guardedRuns)
	}
	refused := getView(http.MethodGet, guarded, func(r *http.Request) { r.Header.Set("X-Test", "refuse") })
	if refused.Code != http.StatusForbidden || strings.Contains(refused.Body.String(), "export") {
		t.Errorf("refused: %d %q", refused.Code, refused.Body)
	}
	if rw := getView(http.MethodPost, viewName(viewIndex), nil); rw.Code != http.StatusNotFound || rw.Header().Get("Allow") != "" {
		t.Errorf("POST: %d %v", rw.Code, rw.Header())
	}
	if rw := getView(http.MethodGet, "view-000000000000000000000000.js", nil); rw.Code != http.StatusNotFound {
		t.Errorf("unknown: %d", rw.Code)
	}
	ServerNavigation(true)
	for _, key := range []string{viewIndex, viewPublic, viewGuarded} {
		if rw := getView(http.MethodGet, viewName(key), nil); rw.Code != http.StatusNotFound || rw.Header().Get("Cache-Control") != "no-store" {
			t.Errorf("%s with the default: %d %v", key, rw.Code, rw.Header())
		}
	}
}

// pagesText returns the body of the pages.js s serves for t.
func pagesText(s *treeSet, t *link.Tree) string { return string(s.pagesOf(t).body) }

// pages.js names, once ServerNavigation(false) turned views on, the view
// module of each page of the tree that has a registered view whose reads
// are known before rendering (not null), by the page's pattern as the
// list writes it, and says so after them for a tree whose addresses end in
// a slash; with the default, for a tree without such a page and where int
// is narrower than the browser's, it is the list alone, byte for byte.
func TestViewPagesList(t *testing.T) {
	var s treeSet
	spec := treeSpec(webRoot)
	spec.Pages = []string{"/", "/plain", "/posts/{}", "/server"}
	spec.Views = map[string]string{"/posts/{id}": viewIndex, "/{$}": "uiViewTest.unregistered", "/plain": viewPublic, "/server": viewServer}
	registerView(viewPublic, `[() => (b) => "public", []]`, "() => []", nil)
	registerView(viewServer, `[() => (b) => "server", []]`, "null", nil)
	slash := treeSpec(lanRoot)
	slash.Pages, slash.Views, slash.Slash = spec.Pages, spec.Views, true
	plain := treeSpec(webRoot + "plain")
	plain.Pages = spec.Pages
	web, lan, none := s.addTree(spec), s.addTree(slash), s.addTree(plain)
	list := "export default [\"/\",\"/plain\",\"/posts/{}\",\"/server\"];\n"
	today := s.pagesOf(web)
	for _, tree := range []*link.Tree{web, lan, none} {
		if got := pagesText(&s, tree); got != list {
			t.Errorf("%s with the default: %q", tree.Spec.Path, got)
		}
	}
	withPageData(t)
	want := list + "export const views = {\"/plain\":\"" + viewName(viewPublic) + "\",\"/posts/{}\":\"" + viewName(viewIndex) + "\"};\n"
	if got := pagesText(&s, web); got != want {
		t.Errorf("views:\n%s\nwant:\n%s", got, want)
	}
	if s.pagesOf(web) != s.pagesOf(web) {
		t.Error("pages.js is built again for each use")
	}
	if got := pagesText(&s, lan); got != want+"export const slash = true;\n" {
		t.Errorf("a slash tree:\n%s\nwant:\n%s", got, want)
	}
	if got := pagesText(&s, none); got != list {
		t.Errorf("%s: %q", none.Spec.Path, got)
	}
	wideInts = false
	t.Cleanup(func() { wideInts = true })
	var narrow treeSet
	if got := pagesText(&narrow, narrow.addTree(spec)); got != list {
		t.Errorf("narrow int: %q", got)
	}
	wideInts = true
	ServerNavigation(true)
	if s.pagesOf(web) != today {
		t.Error("with the default, pages.js is another file")
	}
}

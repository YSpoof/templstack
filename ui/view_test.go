package ui

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/rx/ref"
	"github.com/yspoof/templstack/ui/internal/link"
)

// The views of these tests, by key, and their sources.
const (
	viewIndex  = "uiViewTest.Index"
	viewSource = `[(c0, c1) => (b) => "<p>" + b.esc(c0) + "</p>", ["t", "q"]]`
	viewReads  = "(c0) => {\nreturn [[1, [c0]]];\n}"
)

func init() { registerView(viewIndex, viewSource, viewReads, []any{resourceRows, callNone}) }

// getView serves a request for the view module name with method; edit
// changes the request first.
func getView(method, name string, edit func(r *http.Request)) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, AssetsPath+runtimeDir()+"/"+name, nil)
	if edit != nil {
		edit(r)
	}
	rw := httptest.NewRecorder()
	Assets().ServeHTTP(rw, r)
	return rw
}

// A view's module is its source as a module of the runtime directory,
// named by its content; a key registered again with the same source is
// kept, with another it panics.
func TestViewRegistry(t *testing.T) {
	name := viewName(viewIndex)
	if !render.ViewModuleName.MatchString(name) {
		t.Fatalf("name %q", name)
	}
	named := viewsNamed(name)
	if !slices.ContainsFunc(named, func(v *view) bool { return v.key == viewIndex }) || !strings.HasPrefix(string(named[0].module().body), "import * as $ from \"./expr.js\";\nexport default "+viewSource+";\n") {
		t.Fatalf("modules %v", named)
	}
	registerView(viewIndex, viewSource, viewReads, []any{resourceRows, callNone})
	mustPanic(t, "another source", func() { registerView(viewIndex, "[]", viewReads, nil) }, viewIndex, "registered twice")
	if got := viewName("uiViewTest.none"); got != "" {
		t.Errorf("unknown key: %q", got)
	}
	if viewsNamed("view-000000000000000000000000.js") != nil {
		t.Error("an unknown name names a view")
	}
}

// Scenario "Views in development only": Assets serves a view in
// development mode, private and revalidated; in production, and for a name
// of no view, a name spelled with escapes or another method, it answers as
// for an unknown file.
func TestViewServing(t *testing.T) {
	name := viewName(viewIndex)
	setDev(t, false)
	for _, method := range []string{http.MethodGet, http.MethodHead} {
		if rw := getView(method, name, nil); rw.Code != http.StatusNotFound || rw.Header().Get("Cache-Control") != "no-store" {
			t.Errorf("production %s: %d %v", method, rw.Code, rw.Header())
		}
	}
	setDev(t, true)
	local := func(r *http.Request) { r.Host = "localhost" }
	rw := getView(http.MethodGet, name, local)
	if rw.Code != http.StatusOK || rw.Body.String() != string(viewsNamed(name)[0].module().body) ||
		rw.Header().Get("Content-Type") != "text/javascript; charset=utf-8" || rw.Header().Get("Cache-Control") != "private, no-cache" {
		t.Errorf("development: %d %v %q", rw.Code, rw.Header(), rw.Body)
	}
	for _, c := range []struct {
		what, method, name string
		status             int
	}{
		{"unknown", http.MethodGet, "view-000000000000000000000000.js", http.StatusNotFound},
		{"escaped", http.MethodGet, strings.Replace(name, "w", "%77", 1), http.StatusNotFound},
		{"POST", http.MethodPost, name, http.StatusMethodNotAllowed},
	} {
		if rw := getView(c.method, c.name, local); rw.Code != c.status {
			t.Errorf("%s: %d %v", c.what, rw.Code, rw.Header())
		}
	}
}

// A view is code of its package: served through the chain of the group of
// its package, whose refusal is the answer.
func TestViewBehindMiddleware(t *testing.T) {
	setDev(t, true)
	runs := withViewChain(t, viewIndex, false)
	name := viewName(viewIndex)
	local := func(r *http.Request) { r.Host = "localhost" }
	if rw := getView(http.MethodGet, name, local); rw.Code != http.StatusOK || *runs != 1 {
		t.Errorf("handed on: %d, %d runs", rw.Code, *runs)
	}
	refused := getView(http.MethodGet, name, func(r *http.Request) {
		local(r)
		r.Header.Set("X-Test", "refuse")
	})
	if refused.Code != http.StatusForbidden || strings.Contains(refused.Body.String(), "export") {
		t.Errorf("refused: %d %q", refused.Code, refused.Body)
	}
}

// A view belongs to the route tree of the packages that registered it
// during package initialization, as a procedure does; HasView finds a
// tree's page by pattern.
func TestViewTrees(t *testing.T) {
	var s treeSet
	if !s.servesView(nil, &view{key: "x"}) {
		t.Error("a program without trees serves every view")
	}
	spec := treeSpec(webRoot)
	spec.Pages = []string{"/", "/posts/{}", "/plain", "/files/{...}"}
	spec.Views = map[string]string{"/posts/{id}": viewIndex, "/": "uiViewTest.unregistered"}
	lanSpec := treeSpec(lanRoot)
	lanSpec.Pages = []string{"/", "/posts/{}"}
	web, lan := s.addTree(spec), s.addTree(lanSpec)
	posts := &view{key: viewIndex, pkgs: []string{uiPkg, webRoot + "/posts", "runtime"}, inits: []string{webRoot + "/posts"}}
	late := &view{key: viewIndex, pkgs: posts.pkgs}
	for _, c := range []struct {
		what string
		t    *link.Tree
		v    *view
		want bool
	}{
		{"its tree", web, posts, true},
		{"another tree", lan, posts, false},
		{"no tree, in a program with trees", nil, posts, false},
		{"registered outside package initialization", web, late, false},
	} {
		if got := s.servesView(c.t, c.v); got != c.want {
			t.Errorf("%s: %v", c.what, got)
		}
	}
	// The web tree's pages, and the lan tree's, which has / and /posts/{}
	// too, without a view: each tree answers for its own.
	for _, c := range []struct {
		tree    *link.Tree
		pattern string
		trees   int
		has     bool
	}{
		{web, "/posts/{id}", 1, true},
		{web, "/posts/{slug}", 1, true},
		{web, "/files/{path...}", 1, false},
		{web, "/", 1, false},
		{web, "/plain", 1, false},
		{web, "/nowhere", 0, false},
		{lan, "/posts/{id}", 1, false},
		{lan, "/plain", 0, false},
		{nil, "/posts/{id}", 2, false},
		{nil, "/plain", 1, false},
	} {
		if trees, has := s.hasView(c.tree, c.pattern); trees != c.trees || has != c.has {
			t.Errorf("%v %s: %d %v", c.tree, c.pattern, trees, has)
		}
	}
}

// Views of two route trees whose texts are equal, a static page's, share
// their content name: the module of that name is served to each tree as
// its own view, never as the other tree's, which it would refuse (404).
func TestViewSameTextTwoTrees(t *testing.T) {
	var s treeSet
	web, lan := s.addTree(treeSpec(webRoot)), s.addTree(treeSpec(lanRoot))
	viewOf := func(key, pkg string) *view {
		v := &view{key: key, source: `[() => (b) => "<h1>Home</h1>", []]`, reads: "() => []", handles: func() (viewHandleSet, error) { return viewHandleSet{payload: "[]"}, nil }, pkgs: []string{uiPkg, pkg, "runtime"}, inits: []string{pkg}}
		v.module = sync.OnceValue(v.text)
		return v
	}
	webHome, lanHome := viewOf("uiViewTest.WebHome", webRoot+"/home"), viewOf("uiViewTest.LanHome", lanRoot+"/home")
	setViews := func(add bool) {
		views.Lock()
		defer views.Unlock()
		for _, v := range []*view{webHome, lanHome} {
			if add {
				views.byKey[v.key] = v
			} else {
				delete(views.byKey, v.key)
			}
		}
		views.byName = nil
	}
	setViews(true)
	t.Cleanup(func() { setViews(false) })
	name := webHome.name()
	if lanHome.name() != name || len(viewsNamed(name)) != 2 {
		t.Fatalf("names %q and %q, %d views", name, lanHome.name(), len(viewsNamed(name)))
	}
	for _, c := range []struct {
		tree *link.Tree
		want *view
	}{{web, webHome}, {lan, lanHome}} {
		if got := s.viewNamed(c.tree, name); got != c.want {
			t.Errorf("tree %s: view %v", c.tree.Spec.Path, got)
		}
	}
}

// viewPage is a page in a layout whose region renders the text of
// resource rows for 1, and that records the view viewIndex first when
// record is set.
func viewPage(record bool) http.Handler {
	region := templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		if record {
			if err := ref.PageView(ctx, viewIndex, "3", resourceRows, callNone); err != nil {
				return err
			}
		}
		_, err := io.WriteString(w, fmt.Sprintf("<p>%d</p>", len(resourceRows.Get(ctx, 1))))
		return err
	})
	return Page(func(*http.Request) templ.Component { return Wrap(layoutOf(shownFrame), PageRegion(region)) })
}

// withoutToken returns the page of rw with its render's token replaced.
func withoutToken(rw *httptest.ResponseRecorder) string {
	body := rw.Body.String()
	return strings.ReplaceAll(body, render.PageToken(body), "TOKEN")
}

// Scenario "Production unchanged": outside development mode a page that
// records its view writes the same bytes as without, and a registered view
// changes neither exprs.js, pages.js nor the build; in development mode its
// table carries member v: the view's module, the captures and the region's
// reads.
func TestProductionUnchanged(t *testing.T) {
	setDev(t, false)
	withRouteView(t, viewIndex)
	with, without := getPage(viewPage(true), "/", nil), getPage(viewPage(false), "/", nil)
	if with.Code != http.StatusOK || withoutToken(with) != withoutToken(without) || strings.Contains(with.Body.String(), "view") {
		t.Errorf("production:\n%s\nwithout the record:\n%s", with.Body, without.Body)
	}
	exprs, pages, build := exprsAsset().body, pagesAsset().body, currentBuild()
	registerView("uiViewTest.Late", `[() => (b) => "", []]`, "() => []", nil)
	if string(exprsAsset().body) != string(exprs) || string(pagesAsset().body) != string(pages) || currentBuild() != build {
		t.Error("a registered view changed exprs.js, pages.js or the build")
	}
	// With the default (ServerNavigation(true)), a tree whose pages have
	// views serves its page list alone, and no view's module.
	var s treeSet
	spec := treeSpec(webRoot)
	spec.Pages, spec.Views = []string{"/"}, map[string]string{"/{$}": viewIndex}
	if tree := s.addTree(spec); string(s.pagesOf(tree).body) != string(pageListAsset(spec.Pages).body) {
		t.Errorf("a tree's pages.js: %s", s.pagesOf(tree).body)
	}
	if rw := getView(http.MethodGet, viewName(viewIndex), nil); rw.Code != http.StatusNotFound {
		t.Errorf("the view's module: %d", rw.Code)
	}

	setDev(t, true)
	dev := getPage(viewPage(true), "/", func(r *http.Request) { r.Host = "localhost" }).Body.String()
	want := render.CommentEscaper.Replace(`"v":["`+viewName(viewIndex)+`",["3","uiResourceTest.rows","uiCallTest.none"],[["uiResourceTest.rows",["1"],"[{ID:i,Title:t}]",[{"ID":"1","Title":"row 1 <-->"}]]]]`) + "}-->"
	if !strings.Contains(dev, want) {
		t.Errorf("development: no %s in\n%s", want, dev)
	}
	// uitest's Clean drops the table, v included.
	if clean := render.StripFramework(dev, render.PageToken(dev)); strings.Contains(clean, "view") || !strings.Contains(clean, "<p>1</p>") {
		t.Errorf("cleaned:\n%s", clean)
	}
	if plain := getPage(viewPage(false), "/", func(r *http.Request) { r.Host = "localhost" }).Body.String(); strings.Contains(plain, `"v":`) {
		t.Errorf("development without a record:\n%s", plain)
	}
}

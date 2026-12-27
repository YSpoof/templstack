package ui

import (
	"context"
	"maps"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/ui/internal/link"
)

// alikeCodeKey is the expression table that example.com/alike/hidden,
// behind alikeChain, creates in alikeCodeAnswers' tree.
const alikeCodeKey = "a11ce0de"

// moduleAnswers is what Assets answers to one request for a module name
// no module has (unknown) and for an existing guarded module whose guard
// refuses it with ErrorPage(404) (page), refuses it with http.NotFound
// (plain), or hands it on (passed).
type moduleAnswers struct{ unknown, page, plain, passed *httptest.ResponseRecorder }

// moduleMethods are the methods the module pairs are asked with: a
// lowercase get, which is no GET, and a method net/http does not name too.
var moduleMethods = []string{http.MethodGet, http.MethodHead, http.MethodPost, http.MethodPut, http.MethodDelete, http.MethodOptions, http.MethodPatch, "get", "PROPFIND"}

// sendModules returns the moduleAnswers of the request method, edited by
// edit when not nil, to the unknown name and to the existing one, sent to
// Assets in the runtime directory as prepare makes them; a GET the guard
// hands on must load the module, or the test fails at once.
func sendModules(t *testing.T, method, unknown, name string, prepare, edit func(*http.Request)) moduleAnswers {
	t.Helper()
	send := func(name, refuse string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, AssetsPath+runtimeDir()+"/"+name, nil)
		prepare(r)
		if edit != nil {
			edit(r)
		}
		if refuse != "" {
			r.Header.Set("X-Refuse", refuse)
		}
		rw := httptest.NewRecorder()
		Assets().ServeHTTP(rw, r)
		return rw
	}
	a := moduleAnswers{send(unknown, ""), send(name, "page"), send(name, "plain"), send(name, "")}
	if method == http.MethodGet && edit == nil && a.passed.Code != http.StatusOK {
		t.Fatalf("GET %s, let through: %d %v", name, a.passed.Code, a.passed.Header())
	}
	return a
}

// alikeCodeAnswers returns the moduleAnswers of method, edited by edit,
// for a code name no module has and for the module of
// example.com/alike/hidden behind alikeGuard, in a route tree
// example.com/alike that the program registers for these requests only (a
// registered tree stops the views of no tree).
func alikeCodeAnswers(t *testing.T, method string, edit func(*http.Request)) moduleAnswers {
	t.Helper()
	const root = "example.com/alike"
	it := item{scriptKind, alikeCodeKey}
	tree := trees.addTree(link.TreeSpec{Name: root, Path: root})
	trees.add(it, []string{uiPkg + "/gen", alikeChain.Package, "runtime"}, []string{alikeChain.Package})
	registry.Lock()
	if registry.sources == nil {
		registry.sources = map[string]string{}
	}
	registry.sources[alikeCodeKey] = `[[() => "alikeCode", []]]`
	registry.Unlock()
	guards.Lock()
	old := guards.items[it]
	guards.items[it] = &origin{chain: alikeChain}
	guards.Unlock()
	chainsVersion.Add(1)
	defer func() {
		guards.Lock()
		restoreItem(it, old)
		guards.Unlock()
		registry.Lock()
		delete(registry.sources, alikeCodeKey)
		registry.exprs = nil
		registry.Unlock()
		trees.mu.Lock()
		delete(trees.items, it)
		trees.list = slices.DeleteFunc(trees.list, func(l *link.Tree) bool { return l == tree })
		delete(trees.roots, root)
		delete(trees.pages, tree)
		delete(trees.code, tree)
		delete(trees.withViews, tree)
		trees.resolveAll()
		trees.mu.Unlock()
		chainsVersion.Add(1)
	}()
	name := codeName(alikeChain.Package)
	if trees.codeOf(tree).modules[name] == nil {
		t.Fatalf("no module %s", name)
	}
	inTree := func(r *http.Request) { *r = *r.WithContext(context.WithValue(r.Context(), treeKey{}, tree)) }
	return sendModules(t, method, "code-"+strings.Repeat("1", 24)+".js", name, inTree, edit)
}

// alikeViewAnswers returns the moduleAnswers of method, edited by edit,
// for a view name no view has and for a view behind alikeChain: in
// production with views served, or in development mode (dev), where a
// view is served without them, to a local host; the mode is restored on
// return.
func alikeViewAnswers(t *testing.T, method string, dev bool, edit func(*http.Request)) moduleAnswers {
	t.Helper()
	const key = "uiAlikeTest.view"
	defer render.SwitchDev(dev)()
	if !dev {
		ServerNavigation(false)
		defer ServerNavigation(true)
	}
	registerView(key, `[() => (b) => "alikeView", []]`, "() => []", nil)
	forgetView(t, key)
	withGuard(t, viewKind, key, alikeChain)
	local := func(r *http.Request) { r.Host = "localhost" }
	return sendModules(t, method, "view-"+strings.Repeat("0", 24)+".js", viewName(key), local, edit)
}

// modulePairs are the pairs of module answers that must be alike: for
// every method, a code module, a view and a view in development mode
// refused by their guard with ErrorPage(404) beside a name no module has,
// and, for a method other than GET and HEAD, the same module handed on by
// its guard, as no method check may answer before the guard; for GET and
// HEAD, the refusal of a request that revalidates or accepts gzip.
func modulePairs(t *testing.T) []alikePair {
	t.Helper()
	var pairs []alikePair
	add := func(what string, a moduleAnswers, passed bool) {
		pairs = append(pairs, alikePair{what + ": an unknown name and one its guard refuses with 404", a.unknown, a.page})
		if passed {
			pairs = append(pairs, alikePair{what + ": an unknown name and one its guard hands on", a.unknown, a.passed})
		}
	}
	for _, method := range moduleMethods {
		other := method != http.MethodGet && method != http.MethodHead
		add(method+" code module", alikeCodeAnswers(t, method, nil), other)
		add(method+" view module", alikeViewAnswers(t, method, false, nil), other)
		add(method+" view module in development mode", alikeViewAnswers(t, method, true, nil), other)
	}
	for what, edit := range map[string]func(*http.Request){
		"If-None-Match":         func(r *http.Request) { r.Header.Set("If-None-Match", "*") },
		"Accept-Encoding: gzip": func(r *http.Request) { r.Header.Set("Accept-Encoding", "gzip") },
	} {
		for _, method := range []string{http.MethodGet, http.MethodHead} {
			add(method+" code module with "+what, alikeCodeAnswers(t, method, edit), false)
			add(method+" view module with "+what, alikeViewAnswers(t, method, false, edit), false)
		}
	}
	return pairs
}

// A guard that refuses a code module or a view with a bare http.NotFound
// answers as an unknown name too, Cache-Control: no-store included, which
// http.NotFound does not set: the answer a chain writes itself at a
// module's address is never stored (serveGuarded).
func TestModuleRefusedWithHTTPNotFoundAnswersAsUnknown(t *testing.T) {
	captureCallLog(t)
	for _, method := range []string{http.MethodGet, http.MethodHead} {
		for what, a := range map[string]moduleAnswers{
			"code module": alikeCodeAnswers(t, method, nil),
			"view module": alikeViewAnswers(t, method, false, nil),
		} {
			s1, b1, h1 := alikeAnswer(a.unknown)
			s2, b2, h2 := alikeAnswer(a.plain)
			if h2.Get("Cache-Control") != "no-store" {
				t.Errorf("%s %s: Cache-Control %q of the guard's own 404", method, what, h2.Get("Cache-Control"))
			}
			if s1 != s2 || b1 != b2 || !maps.EqualFunc(h1, h2, slices.Equal) {
				t.Errorf("%s %s:\n%d %q %v\n%d %q %v", method, what, s1, b1, h1, s2, b2, h2)
			}
		}
	}
}

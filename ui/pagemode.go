package ui

import (
	"context"
	"fmt"
	"maps"
	"net/http"
	"slices"
	"strings"

	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/ui/internal/link"
)

// Page modes: a route marked csr=false renders on the server alone, with no
// browser runtime (link.CSROff); one marked ssr=false answers a document
// load with its layouts around an empty page region, which the runtime
// fills (link.SSROff). A route tree lists the marked routes by pattern
// (TreeSpec.Modes); servePage reads the route's mode into the context of
// its page render, and the error pages it falls back to do not carry it.

// modeKey is the key of a page render's context that holds the link.PageMode
// of the route it answers, "" for the default.
type modeKey struct{}

// routeOf returns the route tree that serves r and the pattern of r's
// route without its method (/posts/{id}), as the tree lists it; nil and ""
// for a request outside a tree or one that matched no route.
func routeOf(r *http.Request) (*link.Tree, string) {
	_, pattern, _ := strings.Cut(r.Pattern, " ")
	return treeOf(r.Context()), pattern
}

// routeMode returns the page mode of the route of r, a request of a route
// tree's page, "" for the default: the tree lists the mode of its route
// (TreeSpec.Modes). A variable so that the tests of this package, which
// serve no route tree, can stand in for a tree's marked page.
var routeMode = func(r *http.Request) link.PageMode {
	t, pattern := routeOf(r)
	if t == nil {
		return ""
	}
	return t.Spec.Modes[pattern]
}

// withMode returns r for the render of its route's page: the route's mode
// in its context (pageMode).
func withMode(r *http.Request, mode link.PageMode) *http.Request {
	return r.WithContext(context.WithValue(r.Context(), modeKey{}, mode))
}

// pageMode returns the mode of the route whose page the render of ctx
// shows, "" for the default and for an error page.
func pageMode(ctx context.Context) link.PageMode {
	mode, _ := ctx.Value(modeKey{}).(link.PageMode)
	return mode
}

// noRuntime reports that the render of ctx is of a csr=false page: nothing
// of the browser runtime is written.
func noRuntime(ctx context.Context) bool { return pageMode(ctx) == link.CSROff }

// emptyRegion reports whether the page render of r, of a route of mode, is
// a document load whose page region stays empty: the route is ssr=false,
// the request is a GET or HEAD the runtime did not send (a navigation, a
// prefetch or a view navigation gets the page whole), the route has a view
// the browser renders, and every form of the view is placed (viewFormsPlaced:
// else the page is rendered whole, as the server fails it today). Never
// an empty region without a view to fill it.
func emptyRegion(r *http.Request, mode link.PageMode) bool {
	if mode != link.SSROff || navigates(r) || r.Method != http.MethodGet && r.Method != http.MethodHead {
		return false
	}
	return navigable(viewOf(routeView(r))) && viewFormsPlaced(r)
}

// viewLink returns the modulepreload link of the view module of the
// ssr=false page the render of ctx shows with an empty region, so that the
// browser fetches it while it reads the page, with nonce, the attribute or
// ""; elsewhere "". A guarded view is private: its link is written only for
// a request that passed the whole chain of its group, as useCode records
// the code modules of a table.
func viewLink(ctx context.Context, nonce string) string {
	rc := render.From(ctx)
	if rc == nil || pageMode(ctx) != link.SSROff || ctx.Value(viewSlotKey{}) == nil {
		return ""
	}
	v := viewOf(rc.RouteView)
	if v == nil {
		return ""
	}
	if group := v.group(); group != nil && !startsWith(passedOf(ctx), flatten(group)) {
		return ""
	}
	return modulePreload(v.name(), nonce)
}

func init() { link.CheckModes = checkModes }

// checkModes panics, naming the route, for an ssr=false page of the tree t
// that the browser could not render: its view is not registered, navigates
// through the server (its reads are not known before rendering), or int
// is narrower than 64 bits, so that pages.js names no view. Served as it is, the page would stay empty for
// ever. The route handler calls it once at start (gen.CheckModes), when
// every package has registered its views.
func checkModes(t *link.Tree) {
	for _, pattern := range slices.Sorted(maps.Keys(t.Spec.Modes)) {
		if t.Spec.Modes[pattern] != link.SSROff {
			continue
		}
		v := viewOf(t.Spec.Views[pattern])
		var why string
		switch {
		case v == nil:
			why = "it has no registered view"
		case v.reads == "null":
			why = "its view navigates through the server: its reads are not known before it renders"
		case !wideInts:
			why = "int is narrower than 64 bits here, so the browser cannot read its parameters"
		default:
			continue
		}
		panic(fmt.Sprintf("ui: route %s of tree %s is ssr=false, but %s: nothing would fill its page region", pattern, t.Spec.Path, why))
	}
}

// browserRenders reports whether the tree t lists an ssr=false page whose
// view is v: the browser renders that page at a document load, so the
// view's module is served and named in pages.js, and the page's data and
// view navigation answered, whatever ServerNavigation says.
func browserRenders(t *link.Tree, v *view) bool {
	if t == nil || v == nil {
		return false
	}
	for pattern, mode := range t.Spec.Modes {
		if mode == link.SSROff && t.Spec.Views[pattern] == v.key {
			return true
		}
	}
	return false
}

// hasBrowserPages reports whether the tree t lists an ssr=false page.
func hasBrowserPages(t *link.Tree) bool {
	return slices.Contains(slices.Collect(maps.Values(t.Spec.Modes)), link.SSROff)
}

package routes

import (
	"net/http"
	"testing"
)

// TestConflictsAsServeMux registers every pair of patterns of the forms a
// route tree gives in a fresh http.ServeMux, which panics on a conflict, and
// compares with muxConflict.
func TestConflictsAsServeMux(t *testing.T) {
	paths := []string{"/a", "/b", "/{p}", "/{p...}", "/{$}", "/a/b", "/a/{p}", "/{p}/b", "/a/{p...}", "/{p}/{q}", "/{p}/{q...}"}
	methods := []string{"", "GET ", "HEAD ", "POST "}
	var patterns []string
	for _, m := range methods {
		for _, p := range paths {
			patterns = append(patterns, m+p)
		}
	}
	nop := http.HandlerFunc(func(http.ResponseWriter, *http.Request) {})
	refused := func(a, b string) (panicked bool) {
		defer func() { panicked = recover() != nil }()
		mux := http.NewServeMux()
		mux.Handle(a, nop)
		mux.Handle(b, nop)
		return false
	}
	checked := 0
	for _, a := range patterns {
		for _, b := range patterns {
			checked++
			if got, want := muxConflict(a, b), refused(a, b); got != want {
				t.Errorf("%q beside %q: muxConflict %v, ServeMux refuses %v", a, b, got, want)
			}
		}
	}
	if checked != len(patterns)*len(patterns) {
		t.Fatal("not every pair was checked")
	}
}

// TestRouteConflictsAsServeMux checks the conflict rule of two routes, a
// page beside a page and a page beside a handler, against a fresh
// http.ServeMux holding the patterns of both: a pair is refused when the
// mux refuses it, and also when a page and a handler share a URL.
func TestRouteConflictsAsServeMux(t *testing.T) {
	paths := []string{"/a", "/{p}", "/{p...}", "/{$}", "/a/b", "/a/{p}", "/{p}/b", "/a/{p...}"}
	nop := http.HandlerFunc(func(http.ResponseWriter, *http.Request) {})
	refused := func(patterns []string) (panicked bool) {
		defer func() { panicked = recover() != nil }()
		mux := http.NewServeMux()
		for _, p := range patterns {
			mux.Handle(p, nop)
		}
		return false
	}
	newRoute := func(k kind, methods []string, path string) *route {
		return &route{page: &fn{kind: k, name: "F", methods: methods, where: "f.go:1"}, segments: muxSegments(path)}
	}
	tr := &tree{}
	for _, other := range []struct {
		kind    kind
		methods []string
	}{{pageKind, nil}, {handlerKind, nil}, {handlerKind, []string{"GET"}}, {handlerKind, []string{"POST"}}, {handlerKind, []string{"HEAD"}}} {
		for _, a := range paths {
			for _, b := range paths {
				page, r := newRoute(pageKind, nil, a), newRoute(other.kind, other.methods, b)
				// A page registers GET and, for its forms, POST.
				want := refused(append(page.registered(false), r.registered(false)...)) ||
					other.kind == handlerKind && comparePaths(page.segments, r.segments) == equivalent
				if got := tr.conflict(r, false, page, false) != ""; got != want {
					t.Errorf("%v %v %s beside page %s: conflict %v, want %v", other.kind, other.methods, b, a, got, want)
				}
			}
		}
	}
}

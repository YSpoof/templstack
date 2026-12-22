package ui

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"sync/atomic"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/ui/internal/link"
)

// ErrorPage, called by a directory's middleware instead of handing the
// request on, answers r with the error page the route tree shows for
// status, from 400 to 599, at the middleware's directory: the error page of
// the innermost directory that has one at or above it, inside the layouts
// of the directories above that one, never a layout or error page of a
// directory below, whose middleware has not run. The answer is the one of
// a page there that fails with status (Fail): the whole document for a
// document load, the page shown in place for a navigation in place and for
// a view navigation (IsViewNavigation), which runs none of the page's
// reads, and for a page data request shaped as one where no view is, a
// path that names no page included; the plain answer of status, as http.Error writes it, when no
// error page renders. A request that expects no page, a document load whose
// Accept names no HTML or that has none (refusesPage), a page data request
// without navigation, a form submission, and every request of a
// resource, procedure, shard or stream's chain, gets the plain answer of
// status too: no HTML where the client reads data. Cookies set before the
// call go out with the answer; the error hook is not told, as for Fail.
//
// Called from a handler behind no chain (a route's handler with no
// middleware above it, or a middleware wrapped around Handler() inside
// another handler that serves the request), the root directory's error page
// renders. A request the framework does not serve, as a unit test builds
// it with httptest.NewRequest, gets the plain answer of status, the same
// bytes as where no page is read, and the first one of the process logs at
// WARN that it is not served by a route tree's Handler, the mistake of a
// middleware wrapped outside Handler(): the error page itself is seen only
// through a served request (ui/uitest). A chain built by
// a handler generated before ErrorPage existed has no error pages: the
// answer is the plain status, and the first such call of the process logs
// that the tree is to be generated again. A status outside 400 to 599
// panics.
//
// ErrorPage is the middleware's whole answer: call it once, before the
// middleware writes a header or a body, and return. As with http.Error, what
// was written before stays, and the page follows it. A second call for the
// same request does nothing and logs a warning.
func ErrorPage(w http.ResponseWriter, r *http.Request, status int) {
	if status < 400 || status > 599 {
		panic(fmt.Sprintf("ui.ErrorPage: status %d is not from 400 to 599", status))
	}
	if render.RequestFrom(r.Context()) == nil {
		// A request built by hand, or one a middleware wrapped outside
		// Handler() passes: the second is a mistake, told once.
		if !unservedTold.Swap(true) {
			slog.WarnContext(r.Context(), "ui.ErrorPage: the request is not served by a route tree's Handler, so the plain status is answered", "path", r.URL.Path)
		}
		plainFailure(w, status)
		return
	}
	if answered(r.Context()) {
		slog.WarnContext(r.Context(), "ui.ErrorPage: called again for a request it already answered", "path", r.URL.Path)
		return
	}
	errorPages, page := callerErrorPages(r)
	if !page {
		plainFailure(w, status)
		return
	}
	AnswerWithPage(r.Context()) // a view navigation: the page, no read
	answerStatus(w, r, func(*http.Request) templ.Component { return Fail(status) }, status, errorPages)
}

// answerStatus answers r with page, which fails with status, inside its
// error pages, as ErrorPage does and a path that names no page does: the
// page for a request that reads one (answersPage), in place, as a view
// navigation gets it (serveViewNavigation), for a page data request shaped
// as one, whether its route has a view or not, so the answer tells no
// page; the plain answer of status for any other.
func answerStatus(w http.ResponseWriter, r *http.Request, page func(*http.Request) templ.Component, status int, errorPages link.ErrorPages) {
	switch {
	case !answersPage(w.Header(), r):
		plainFailure(w, status)
	case IsDataRequest(r):
		w.Header().Set("Cache-Control", "no-store")
		answerPage(w, asNavigation(r), page, errorPages)
	default:
		servePage(page, errorPages).ServeHTTP(w, r)
	}
}

// plainFailure writes the plain answer of status, as every plain answer
// of an endpoint, a form post or a page data request, also for a path that
// names no page, which no check ran before: one never kept, the same for a
// name hidden and unknown.
func plainFailure(w http.ResponseWriter, status int) {
	if w.Header().Get("Cache-Control") == "" {
		w.Header().Set("Cache-Control", "no-store")
	}
	answerFailure(w, status)
}

// answeredKey is the key of the value kept for a request (OncePerRequest)
// that ErrorPage sets when it answers.
type answeredKey struct{}

// answered reports whether ErrorPage already answered the request of ctx,
// and marks it answered.
func answered(ctx context.Context) bool {
	v, _ := record(ctx, "ui.ErrorPage").Once(answeredKey{}, func() any { return new(atomic.Bool) })
	return v.(*atomic.Bool).Swap(true)
}

// answersPage reports whether the failure of r is answered with an error
// page, as servePage tells: a view navigation, or a GET or HEAD that is no
// page data request and asks for a page (refusesPage). A page data request
// with the headers of a view navigation is answered with one wherever its
// route has no view, a path that names no page included. A form post and
// any other method get the plain answer. Every error answer of a route
// tree asks it, a path that names no page's (answerStatus) and a page's
// failure (answerPage), so a name a guard hides and one nothing declares
// answer alike; h, the answer's header, gets refusesPage's Vary.
func answersPage(h http.Header, r *http.Request) bool {
	if IsDataRequest(r) {
		return navigates(r) && r.Header.Values(frameHeader) != nil
	}
	return isGetOrHead(r) && !refusesPage(h, r)
}

// refusesPage reports whether r, a GET or HEAD that is no page data
// request, asks for no HTML in Accept, or sends none (acceptsHTML): its
// failure gets the plain answer, as fetch, curl, Go's http.Client and API
// clients read it, not the error page.
// The runtime's navigation in place asks with Accept: text/html
// (browser/navigateFetch.js pageHeaders).
// For every such request it adds Vary: Accept to h, once: the error page
// may be kept by the browser's cache (privateCache), so both forms name
// what chose between them.
func refusesPage(h http.Header, r *http.Request) bool {
	if !isGetOrHead(r) || IsDataRequest(r) {
		return false
	}
	if !varies(h, "Accept") {
		h.Add("Vary", "Accept")
	}
	return !acceptsHTML(r.Header)
}

// varies reports whether the Vary lines of h name name, in any case, among
// the comma-separated names of each.
func varies(h http.Header, name string) bool {
	for _, line := range h.Values("Vary") {
		for v := range strings.SplitSeq(line, ",") {
			if strings.EqualFold(strings.TrimSpace(v), name) {
				return true
			}
		}
	}
	return false
}

// callerErrorPages returns the error pages of the directory whose
// middleware is running for r (callingLink), and whether r is a route's
// request, answered with a page: behind a route's chain, or behind none in
// a route tree, which gets the root's error pages. The stand-in of a test
// client past the guards (link.StandInKey) runs for the whole chain: the
// innermost directory with middleware is the calling one. A chain whose
// links carry none, of an old generated handler, gives none and logs once.
func callerErrorPages(r *http.Request) (link.ErrorPages, bool) {
	t, ok := r.Context().Value(targetKey{}).(*target)
	if !ok {
		tree := treeOf(r.Context())
		if tree == nil {
			return nil, false
		}
		return tree.Spec.ErrorPages, true
	}
	if !t.route {
		return nil, false
	}
	passed := len(passedOf(r.Context()))
	if r.Context().Value(link.StandInKey{}) != nil {
		passed = len(flatten(t.chain)) - 1 // a test client's stand-in stands for the chain's last middleware
	}
	for l := callingLink(t.chain, passed); l != nil; l = l.Parent {
		if l.ErrorPages != nil {
			return l.ErrorPages, true
		}
	}
	if !oldChainTold.Swap(true) {
		slog.WarnContext(r.Context(), "ui.ErrorPage: the route tree's handler was generated before ui.ErrorPage, so its middleware answer the plain status: run templstack generate again",
			"path", r.URL.Path)
	}
	return nil, false
}

// unservedTold is set once ErrorPage logged a request the framework does
// not serve.
var unservedTold atomic.Bool

// oldChainTold is set once ErrorPage logged a chain of an old generated
// handler.
var oldChainTold atomic.Bool

// callingLink returns the link of m whose own middleware is the one that
// runs after passed of m's middleware, outermost first: the directory of
// the middleware that runs; m itself once all of them ran.
func callingLink(m *link.Middleware, passed int) *link.Middleware {
	var links []*link.Middleware
	for l := m; l != nil; l = l.Parent {
		links = append([]*link.Middleware{l}, links...)
	}
	for _, l := range links {
		if passed -= len(l.Own); passed < 0 {
			return l
		}
	}
	return m
}

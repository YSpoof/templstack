package routes

import (
	"go/token"
	"strings"
)

// The form step of the generated handler: a page's address ends in a slash
// in a tree with //templstack:slash (slash mode) and has none in any other
// tree; the step answers the other form of a page's address with a 308 to
// the tree's form. The mux patterns do not change: the step asks the mux
// for the path, or the path without its final slash, and finds the route a
// pattern matches marked by the type templstackForms, around the handler
// of every route whose address has two forms. A mux handler of its own (a
// redirect to a cleaned path or to a path with a final slash) and a route
// left unmarked fail the type assertion.

// slashMode reports whether the tree's page addresses end in a slash.
func (t *tree) slashMode() bool { return t.slash != token.NoPos }

// fileLike reports whether r's address ends in a name with a dot, as
// robots.txt or feed.xml: in slash mode such an address keeps its one
// form, without a final slash. A route with a tail is never file-like.
func (r *route) fileLike() bool {
	n := len(r.segments)
	return r.tail == nil && n > 0 && !isParam(r.segments[n-1]) && strings.Contains(r.segments[n-1], ".")
}

// slashed reports whether the address of r, a route of the tree, ends in a
// slash: in slash mode, every route but the root's and file-like ones.
func (t *tree) slashed(r *route) bool {
	return t.slashMode() && !r.fileLike() && (len(r.segments) > 0 || r.tail != nil)
}

// marked reports whether the handler of r is marked for the form step,
// whose address has two forms: every page outside slash mode (its slash
// form is redirected), and in slash mode every page and endpoint that is
// not file-like (a page's form without the slash is redirected, an
// endpoint answers both).
func (e *emitter) marked(r *route) bool {
	if !e.t.slashMode() {
		return r.page.kind != handlerKind
	}
	return !r.fileLike()
}

// formStep declares the form step: templstackForm and the mark of the
// routes, templstackForms.
const formStep = `// templstackForm returns p, a canonical escaped path, in the form of the
// tree's page addresses, the path the mux serves it under, and the route a
// pattern of mux matches there, or nil. templstackForms marks the routes
// whose address has two forms. A path with a final slash whose form
// without it is a marked route is that route's: with templstackSlash served
// without the slash, else redirected to that form when it is a page. With
// templstackSlash, a marked page's address without the final slash is
// redirected to the form with it. The route is looked up under method
// first, so an endpoint of another method beside a page is never taken for
// the page. A path that holds an encoded slash or dot, which the canonical
// spelling keeps as data, is never redirected, and the root and the browser
// files keep their own form.
func templstackForm(mux *http.ServeMux, method, p string) (form, served string, route http.Handler) {
	if templstackAsset(p) {
		return p, p, nil
	}
	data := strings.Contains(p, "%2F") || strings.Contains(p, "%2E")
	if trimmed, slashed := strings.CutSuffix(p, "/"); slashed && trimmed != "" {
		if f, ok := templstackMatch(mux, method, trimmed).(templstackForms); ok {
			switch {
			case templstackSlash:
				return p, trimmed, f
			case f.page && !data:
				return trimmed, trimmed, f
			}
		}
	}
	route = templstackMatch(mux, method, p)
	if f, ok := route.(templstackForms); ok && templstackSlash && f.page && !data && !strings.HasSuffix(p, "/") {
		return p + "/", p, route
	}
	return p, p, route
}

// templstackForms marks the handler of a route whose address has two
// forms: a page, whose other form is redirected, or, with templstackSlash,
// an endpoint, which answers both. Handler serves the slash form of a route
// through a copy of the request without the slash; ServeHTTP puts the
// address as sent back before the route's middleware, so every reader sees
// it, with the path values of the match.
type templstackForms struct {
	http.Handler
	page bool
}

func (f templstackForms) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if sent, ok := r.Context().Value(templstackSent{}).(*url.URL); ok {
		r = r.WithContext(templstackctx.WithValue(r.Context(), templstackSent{}, nil))
		r.URL = sent
	}
	f.Handler.ServeHTTP(w, r)
}

// templstackSent is the context key of the address as sent of a request
// that Handler serves without its final slash.
type templstackSent struct{}

`

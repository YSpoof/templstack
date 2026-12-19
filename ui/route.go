package ui

import (
	"context"
	"errors"
	"io"
	"net/http"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/ui/internal/link"
)

// route serves a page of a route tree; generated code calls it as
// gen.Route. page returns the page's component, or noPage when the path
// names no page, as for a parameter that does not parse. When the page
// fails (its component returns an error or panics) the failure is logged
// and the answer is an error page with status 500; for noPage it is one
// with status 404. errorPages, which may be nil, gives the error pages to
// try for that status, nearest first, each inside its layouts: the first
// that renders is sent, with the page header like any rendered page; when
// none renders, each failure is logged and the answer is the plain 500 or
// 404. A function that returns nil, because the layouts cannot take the
// path's parameters, is passed over.
func route(page func(r *http.Request) templ.Component, errorPages link.ErrorPages) http.Handler {
	return routed{Handler: answering(servePage(page, errorPages))}
}

// routeNotFound serves a path that names no page of a route tree as a
// guard's ErrorPage with 404 answers it (answerStatus): an error page of
// errorPages for a request that reads a page, the plain 404 for one that
// reads none, so a page a guard refuses and a path that names no page
// answer alike, also where they are behind different chains, as a group's
// page and a path beside it. The checks before a chain run first, unless
// behind ran them (screenRoute).
func routeNotFound(errorPages link.ErrorPages) http.Handler {
	noPages := func(*http.Request) templ.Component { return noPage }
	return routed{Handler: answering(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		if _, screened := r.Context().Value(screenedKey{}).(bool); !screened {
			if r = screenRoute(rw, r, true, false, false); r == nil {
				return
			}
		}
		answerStatus(rw, r, noPages, http.StatusNotFound, errorPages)
	})), missing: true}
}

// routed is the handler of a route tree's page (route), or of a path that
// names no page (routeNotFound, missing), which behind serves after the
// checks of a page's POST (screen).
type routed struct {
	http.Handler
	missing bool
}

// answerKey is the key of the request context that holds the answer of the
// route handler (routeAnswer).
type answerKey struct{}

// routeAnswerOf is the answer of the route handler a request carries: the
// handler that writes it, and the method the request was sent with.
type routeAnswerOf struct {
	h      http.Handler
	method string
}

// routeAnswer returns r marked to be answered with h once the chain of its
// route handed it on (answering), with r's method: the route handler may
// look the route up under another (sentMethod).
func routeAnswer(r *http.Request, h http.Handler) *http.Request {
	return r.WithContext(context.WithValue(r.Context(), answerKey{}, routeAnswerOf{h, r.Method}))
}

// sentMethod returns r with the method it was sent with, when the route
// handler marked it with an answer (routeAnswer).
func sentMethod(r *http.Request) *http.Request {
	a, ok := r.Context().Value(answerKey{}).(routeAnswerOf)
	if !ok || a.method == r.Method {
		return r
	}
	r = r.WithContext(r.Context())
	r.Method = a.method
	return r
}

// answering returns h, which serves a request that carries no answer of the
// route handler; one that carries one gets that answer, a redirect of it
// written as it is (redirectWriter).
func answering(h http.Handler) http.Handler {
	return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		a, ok := r.Context().Value(answerKey{}).(routeAnswerOf)
		if !ok {
			h.ServeHTTP(rw, r)
			return
		}
		if t, ok := r.Context().Value(targetKey{}).(*target); ok {
			t.answered.Store(true)
		}
		a.h.ServeHTTP(rw, r)
	})
}

// noPage and skipped are markers that servePage recognizes by identity.
var (
	noPage     templ.Component = marker("no page")
	skipped    templ.Component = marker("skipped")
	errSkipped                 = errors.New("ui: error page passed over")
)

// marker is a component that renders nothing.
type marker string

// Render writes nothing.
func (marker) Render(context.Context, io.Writer) error { return nil }

// routeProtect returns h behind the cross-origin protection of procedure
// calls (refuseCrossOrigin), marked protected for behind, which runs the
// same check before the chain: an endpoint without the mark, of the
// generated code, is one marked open or one of safe methods only.
func routeProtect(h http.Handler) http.Handler {
	return protected{http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		if !refuseCrossOrigin(rw, r, true) {
			h.ServeHTTP(rw, r)
		}
	})}
}

// untrusted is the cross-origin protection without TrustOrigin's origins.
var untrusted = http.NewCrossOriginProtection()

// protected is the handler of an endpoint routeProtect returns.
type protected struct{ http.Handler }

// refuseCrossOrigin answers 403 to a request with an unsafe method that a
// browser marks as coming from another site, or whose Origin differs from
// its Host when the browser sends no Sec-Fetch-Site, unless TrustOrigin
// admitted its origin, and reports whether it answered: the check of
// http.CrossOriginProtection, with its answer. Unless trusted is set, as
// for an endpoint, TrustOrigin does not admit a request the browser marks
// cross-site, as for a form post: the check without the trusted origins
// (untrusted) answers it. Requests with a safe method (GET, HEAD,
// OPTIONS), and requests without Sec-Fetch-Site and Origin, as from
// programs other than browsers, pass.
func refuseCrossOrigin(rw http.ResponseWriter, r *http.Request, trusted bool) bool {
	err := crossOrigin.Check(r)
	if err == nil && !trusted && crossSite(r) {
		err = untrusted.Check(r)
	}
	if err != nil {
		http.Error(rw, err.Error(), http.StatusForbidden)
	}
	return err != nil
}

// The functions of ui/gen, which generated code calls.
func init() {
	link.RegisterScript = registerScript
	link.Route = route
	link.RouteNotFound = routeNotFound
	link.RouteAnswer = routeAnswer
	link.NoPage = noPage
	link.Protect = routeProtect
}

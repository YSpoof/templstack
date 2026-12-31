package ui

import (
	"bufio"
	"context"
	"net"
	"net/http"
	"slices"
	"sync/atomic"

	"github.com/yspoof/templstack/ui/internal/link"
)

// What happens before and around a route's chain: the checks before it
// (screenRoute), the route handler's own answers, the body bound, and the
// redirect a middleware answers to a request of the runtime.

// behind returns h behind the middleware of m, outermost first, which
// generated code calls as gen.Behind for pages and endpoints; nil m for
// none. A request the route handler marked with its own answer
// (routeAnswer) runs the chain with the method it was sent with, then gets
// that answer instead of h. Every route and unknown path behind m shares
// m's one composition. For an address fetched for navigation in place, a
// view navigation included, whether it names a page or not, and for a form
// submission of the runtime, a middleware's redirect becomes the redirect
// answer; an endpoint's answer carries the Cache-Control the chain and the
// endpoint set, a refusal of the chain screen's (cacheWriter). A path
// that names no page and an endpoint, with a chain or none, get the checks
// of a page's POST first (screenRoute), as a page's POST does in formPost,
// so they tell neither from a page; then every address the cross-origin
// check (refuseCrossOrigin), so a browser's request with an unsafe method
// from another site reaches no middleware, but at an endpoint marked open,
// which serves it. A form submission whose form m does not guard
// (formElsewhere) answers as an unknown name before any middleware.
func behind(m *link.Middleware, h http.Handler) http.Handler {
	page, route := h.(routed)
	screens := !route || page.missing // an endpoint or a path that names no page: formPost screens a page's POST
	_, guarded := h.(protected)
	open := !route && !guarded // generated without RouteProtect: open, or of safe methods only
	if !route {
		h = endpointCache(h)
	}
	h = answering(h)
	return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		if r = screenRoute(rw, sentMethod(r), screens, !route, open); r == nil {
			return
		}
		if m != nil && formElsewhere(r, m) {
			answerNotFound(rw, r)
			return
		}
		if c, ok := r.Context().Value(screenedCacheKey{}).(*screenedCache); ok {
			rw = &cacheWriter{ResponseWriter: rw, c: c}
		}
		if m == nil {
			h.ServeHTTP(rw, r)
			return
		}
		// The body of a page's request, a path's that names no page, or one
		// the route handler answers itself, bounded for the chain as a form
		// post's and a page data request's are (screen).
		_, form := r.Context().Value(checkedKey{}).(*form)
		_, data := r.Context().Value(dataKey{}).(*http.Request)
		if _, answer := r.Context().Value(answerKey{}).(routeAnswerOf); (route || answer) && !form && !data && r.Body != nil {
			r.Body = http.MaxBytesReader(rw, r.Body, maxBody)
		}
		r, report := collectFailures(r)
		defer report()
		t := &target{serve: h.ServeHTTP, chain: m, route: true}
		switch {
		case (isGetOrHead(r) || data && viewNavigationShaped(r)) && navigates(r):
			// A view navigation (viewnav.go), checked by screen, is a
			// page's; whether the address names a page is not asked, so a
			// guard's redirect answers a page as it answers no page.
			rw = &redirectWriter{ResponseWriter: rw, r: r, page: true, t: t}
		case r.Method == http.MethodPost && r.Header.Get(requestHeader) == "1": // a form submission of the runtime
			rw = &redirectWriter{ResponseWriter: rw, r: r, t: t}
		}
		runChain(rw, r, t)
	})
}

// screenRoute returns r through screen when screens is set and screen did
// not run for r yet, then through refuseCrossOrigin, or nil once either
// answered. For an endpoint the Cache-Control screen set is taken back
// once r passed, and kept in the context for a refusal of the chain
// (cacheWriter). Only an endpoint admits a request from another site, for
// a method it takes (not for one the route handler answers, routeAnswer):
// an open one any site's, a protected one a trusted origin's; every other
// address refuses one its browser marks cross-site (refuseCrossOrigin).
func screenRoute(rw http.ResponseWriter, r *http.Request, screens, endpoint, open bool) *http.Request {
	if _, screened := r.Context().Value(screenedKey{}).(bool); screens && !screened {
		kept := slices.Clone(rw.Header().Values("Cache-Control"))
		if r = screen(rw, r); r == nil {
			return nil
		}
		if endpoint {
			c := &screenedCache{set: slices.Clone(rw.Header().Values("Cache-Control"))}
			rw.Header().Del("Cache-Control")
			if kept != nil {
				rw.Header()["Cache-Control"] = kept
			}
			r = r.WithContext(context.WithValue(r.Context(), screenedCacheKey{}, c))
		}
	}
	_, answer := r.Context().Value(answerKey{}).(routeAnswerOf)
	if (!open || answer) && refuseCrossOrigin(rw, r, endpoint && !answer) {
		return nil
	}
	return r
}

// screenedCacheKey is the key of the request context that holds the
// *screenedCache of an endpoint's request screen passed.
type screenedCacheKey struct{}

// screenedCache is the Cache-Control screen set for an endpoint's request
// (set), and whether the chain handed the request on to the endpoint.
type screenedCache struct {
	set     []string
	reached atomic.Bool
}

// endpointCache returns h, an endpoint, which records that the chain
// handed a request screen passed on to it.
func endpointCache(h http.Handler) http.Handler {
	return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		if c, ok := r.Context().Value(screenedCacheKey{}).(*screenedCache); ok {
			c.reached.Store(true)
		}
		h.ServeHTTP(rw, r)
	})
}

// cacheWriter is the writer of an endpoint's request screen passed. An
// answer the chain writes without reaching the endpoint, a guard's
// refusal, gets the Cache-Control screen set unless it has one, as at a
// path that names no page, where screen's stays; the endpoint's own answer
// carries exactly what the chain and the endpoint set. A code module and a
// guarded view are served through it too, with no-store for the chain's
// own answer (serveGuarded).
type cacheWriter struct {
	http.ResponseWriter
	c       *screenedCache
	decided bool
}

func (w *cacheWriter) WriteHeader(status int) {
	if status >= 200 {
		w.decide()
	}
	w.ResponseWriter.WriteHeader(status)
}

func (w *cacheWriter) Write(b []byte) (int, error) {
	w.decide()
	return w.ResponseWriter.Write(b)
}

// FlushError decides as a write does, since a flush sends the header when
// it is not written yet, and flushes the writer underneath;
// http.ResponseController calls it.
func (w *cacheWriter) FlushError() error {
	w.decide()
	return http.NewResponseController(w.ResponseWriter).Flush()
}

// Flush is FlushError for a chain that asserts http.Flusher, which the
// writer underneath is (cookieWriter).
func (w *cacheWriter) Flush() { _ = w.FlushError() }

// Hijack hands the connection over through the writer underneath, for a
// chain that asserts http.Hijacker, which the writer underneath is: the
// answer is then the chain's own bytes, with no header of ours.
func (w *cacheWriter) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	return http.NewResponseController(w.ResponseWriter).Hijack()
}

// Unwrap returns the writer underneath, for http.ResponseController.
func (w *cacheWriter) Unwrap() http.ResponseWriter { return w.ResponseWriter }

// decide sets screen's Cache-Control on an answer of the chain itself,
// once, when the answer has none.
func (w *cacheWriter) decide() {
	if w.decided {
		return
	}
	w.decided = true
	if !w.c.reached.Load() && w.Header().Values("Cache-Control") == nil && w.c.set != nil {
		w.Header()["Cache-Control"] = slices.Clone(w.c.set)
	}
}

// formElsewhere reports whether r is a form submission or upload hook,
// checked by formPost, posted at a page behind m whose chain does not
// start with the chain of the form's directory: the form's guard would not
// run, so the page's middleware may not either, which would tell the form
// from a name nothing declares (formPlaced refuses it after the chain).
func formElsewhere(r *http.Request, m *link.Middleware) bool {
	if _, form := r.Context().Value(checkedKey{}).(*form); !form {
		return false
	}
	need := chainOf(formEndpoint.key, r.URL.Query().Get(formQuery))
	return need != nil && !startsWith(flatten(m), flatten(need))
}

// target is what a request behind a chain serves once the chain handed it
// on: serve, behind chain; route is set for a route's handler (behind), a
// page, an endpoint or an unknown path, where ErrorPage renders a page.
// used is set by the first run; answered once the route handler's own
// answer (answering) is written, which redirectWriter passes as written.
type target struct {
	serve          http.HandlerFunc
	chain          *link.Middleware
	route          bool
	used, answered atomic.Bool
}

// redirectWriter turns a redirect that a middleware answers to a request
// of the runtime, a 3xx status with Location, into the redirect answer
// that the runtime follows: fetch would follow a 3xx blindly or hide it.
// The destination rule applies; a refused one is a 500, logged. Any other
// answer passes unchanged. Document loads never get one. The handlers
// inside never write a 3xx to a request of the runtime, so only a
// middleware's answer is translated; but the route handler's own redirect
// to the other form of a page's address (answering), which passes as written.
type redirectWriter struct {
	http.ResponseWriter
	r *http.Request
	// page is set for a page fetched for navigation in place, whose answer
	// carries the page header; unset for a procedure call or a shard
	// request.
	page bool
	// t is the target of a route's chain (behind), nil for an endpoint's.
	t *target
	// decided is set once the status is written; replaced once the
	// answer is the translation, whose body the middleware may not add to.
	decided, replaced bool
}

func (w *redirectWriter) WriteHeader(status int) {
	if w.decided {
		w.ResponseWriter.WriteHeader(status) // superfluous: net/http logs it
		return
	}
	if status >= 100 && status < 200 && status != http.StatusSwitchingProtocols {
		w.ResponseWriter.WriteHeader(status) // informational, as 103 Early Hints: the answer comes after
		return
	}
	w.decided = true
	h := w.Header()
	to := h.Get("Location")
	if status < 300 || status > 399 || to == "" || w.t != nil && w.t.answered.Load() {
		w.ResponseWriter.WriteHeader(status)
		return
	}
	w.replaced = true
	for _, name := range []string{"Location", "Content-Type", "Content-Length"} {
		h.Del(name)
	}
	h.Set("Cache-Control", "no-store")
	if !redirectAllowed(to) {
		refuseRedirect(w.ResponseWriter, w.r, to, "status", status)
		return
	}
	build := ""
	if w.page {
		h.Add("Vary", navigateHeader)
		build = currentBuild()
	}
	writeRedirectAnswer(w.ResponseWriter, to, build)
}

func (w *redirectWriter) Write(b []byte) (int, error) {
	if !w.decided {
		w.WriteHeader(http.StatusOK)
	}
	if w.replaced {
		return len(b), nil
	}
	return w.ResponseWriter.Write(b)
}

// Unwrap returns the writer underneath, for http.ResponseController.
func (w *redirectWriter) Unwrap() http.ResponseWriter { return w.ResponseWriter }

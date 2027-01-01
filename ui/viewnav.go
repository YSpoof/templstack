package ui

import (
	"cmp"
	"context"
	"encoding/json/jsontext"
	"errors"
	"log/slog"
	"net/http"
	"reflect"
	"slices"
	"sync"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/ui/internal/link"
)

// The view navigation (experimental, on with ServerNavigation(false)): a
// navigation in place to a page the browser renders from its view. The
// runtime sends the page data request of the page's reads (pagedata.go)
// with X-Templstack-Navigate: 1 and, of the page on screen, its frame
// digest in X-Templstack-Frame and its visitor's tag in
// X-Templstack-Visitor ("" for none):
//
//	POST /posts/3
//	X-Templstack-Data: 1
//	X-Templstack-Navigate: 1
//	X-Templstack-Frame: 3f2a...
//	X-Templstack-Visitor:
//
//	[["posts.get",["3"]]]
//
// Behind the page's chain the reads run as the data request runs them
// (answerAdmitted), each live resource's generation read behind the
// resource's own chain first (viewLiveGen); then the page renders with its region empty and the
// reads' results in its table, as reads of the region (viewSlot), and its
// frame digest and visitor's tag are compared with the ones sent. Equal,
// that frame document is the answer, with X-Templstack-View: 1: the
// browser renders the view into its region. Anything else (another frame
// or visitor, a read that failed, a flash waiting, a page that fails or
// redirects) gets the page's answer to its GET navigation in the same
// round trip (answerPage), which the browser shows as a server
// navigation's. The frame document holds nothing that answer would not,
// but the reads' results, which the data request answers already.

const (
	// frameHeader carries the frame digest of the page on screen (its
	// script element's data-templstack-frame), "" for none.
	frameHeader = "X-Templstack-Frame"
	// visitorHeader carries the visitor's tag of the page on screen (its
	// data-templstack-visitor), "" for none: on a view navigation, compared
	// with the rendered page's, and on every other request of the runtime for
	// a part of the page, compared with the request's visitor (otherVisitor).
	// On an answer it is the tag the page sends from then on (tellVisitor).
	visitorHeader = "X-Templstack-Visitor"
	// visitorFromHeader carries, on an answer to a page fetch that renewed
	// the session, the tag of the one the request carried (tellVisitor).
	visitorFromHeader = "X-Templstack-Visitor-From"
	// viewHeader, 1, marks the answer that is a frame document.
	viewHeader = "X-Templstack-View"
)

// viewSlotKey is the key of a page render's context that holds the reads
// whose results fill its empty page region (PageRegion).
type viewSlotKey struct{}

// viewNavigation reports whether r, a page data request, is the one of a
// navigation the browser renders: its headers say so (viewNavigationShaped),
// to a page whose view pages.js names (navigable). Any other is the page
// data request alone. IsViewNavigation exports both checks.
func viewNavigation(r *http.Request) bool {
	return viewNavigationShaped(r) && navigable(viewOf(routeView(r)))
}

// viewNavigationShaped reports whether r, a page data request, carries the
// headers of a view navigation, X-Templstack-Navigate: 1 and
// X-Templstack-Frame, whatever its address names.
func viewNavigationShaped(r *http.Request) bool {
	return navigates(r) && r.Header.Values(frameHeader) != nil
}

// serveViewNavigation answers the view navigation r to the page of the
// page function page, with its error pages: 404 unless it reached a route
// tree's page that has a view through formPost, which checked it; the
// page's GET navigation answer, nothing read, for an empty frame digest, a
// flash waiting or a middleware of the page's chain that called
// AnswerWithPage; the body (413, 400; [] for a view that reads nothing);
// then, behind the
// page's chain, the reads in order as the data request runs them, whose
// chain's answer or redirect answer is the answer; then the frame
// document (answerFrame), or the page's GET navigation answer when a read
// failed. Every answer after the body carries the
// program's build in X-Templstack-Page; every one is Cache-Control:
// no-store.
func serveViewNavigation(rw http.ResponseWriter, r *http.Request, page func(r *http.Request) templ.Component, errorPages link.ErrorPages) {
	in := dataEntry(rw, r)
	if in == nil {
		return
	}
	get := asNavigation(r)
	// No frame on screen, which the runtime never sends: nothing to compare,
	// so nothing runs for it; nor when the page's chain asked for the page.
	if flashHeld(r) || r.Header.Get(frameHeader) == "" || pageAsked(r.Context()).Load() {
		answerPage(rw, get, page, errorPages)
		return
	}
	reads, err := bodyReads(rw, r)
	if err != nil && !errors.Is(err, errNoReads) {
		refuseBody(rw, r, err)
		return
	}
	rw.Header().Set(pageHeader, currentBuild())
	// A page, whatever the answer: before any chain runs (answerBatch).
	rw.Header().Set("Content-Type", "text/html; charset=utf-8")
	gens, failed := map[string]uint64{}, false
	answerAdmitted(rw, r, in, reads, func(name string) bool {
		gen, live, err := viewLiveGen(r.Context(), name)
		if failed = err != nil; live && !failed {
			gens[name] = gen
		}
		return !failed
	}, func(items [][]byte, values []reflect.Value) {
		if failed {
			answerPage(rw, get, page, errorPages) // its render fails as the audience does
			return
		}
		results := make([]render.ResourceRead, len(reads))
		for i, read := range reads {
			if !values[i].IsValid() {
				fallback, tellHeld := holdReadFailures(get)
				answerPage(rw, fallback, page, errorPages)
				tellHeld()
				return
			}
			key, _ := setKey(read.args) // decodeReads encoded it already
			results[i] = render.ResourceRead{Name: read.name, Args: jsontext.Value(key), Value: values[i].Interface(), Typed: items[i]}
		}
		answerFrame(rw, get, page, errorPages, results, gens)
	})
}

// heldFailures records the reads the fallback render of a view
// navigation failed on itself (renderReadFailed), by resource: a failure
// carries its resource's name, not its arguments; and how that render
// ended with its context (renderEnded).
type heldFailures struct {
	mu     sync.Mutex
	failed map[string]int
	ended  int // the status told for a failure then, 0 for a render that did not
}

// heldFailuresKey is the key of the context of a fallback render that
// holds its heldFailures.
type heldFailuresKey struct{}

// holdReadFailures holds the failures of resources of r, a view navigation
// whose read failed: the page's render that follows (answerPage), on the
// request it returns, runs the read again and tells the error hook of its
// failure as its GET navigation does. The function it returns, called once
// that render ran, has the hook told, after the render's, of each held
// failure the render did not fail on again (one by one, by resource): a
// read that failed in the batch only, or after the one the render stopped
// at, is told as the batch would have told it, but with the status answered
// when the render ended with its context. Every failure is told once.
func holdReadFailures(r *http.Request) (*http.Request, func()) {
	fs, _ := r.Context().Value(failuresKey{}).(*failures)
	if fs == nil {
		return r, func() {}
	}
	var held []reported
	fs.mu.Lock()
	fs.list = slices.DeleteFunc(fs.list, func(it reported) bool {
		if it.f.Kind == resourceEndpoint.key {
			held = append(held, it)
			return true
		}
		return false
	})
	fs.mu.Unlock()
	h := &heldFailures{failed: map[string]int{}}
	return r.WithContext(context.WithValue(r.Context(), heldFailuresKey{}, h)), func() {
		for _, it := range held {
			h.mu.Lock()
			again := h.failed[it.f.Name] > 0
			if again {
				h.failed[it.f.Name]--
			}
			it.f.Status = cmp.Or(h.ended, it.f.Status)
			h.mu.Unlock()
			if !again && !fs.add(it.r, it.f) {
				tell(it.r, it.f)
			}
		}
	}
}

// renderReadFailed records that the read of the resource name failed in the
// render of ctx, when that render is a view navigation's fallback
// (holdReadFailures).
func renderReadFailed(ctx context.Context, name string) {
	if h, ok := ctx.Value(heldFailuresKey{}).(*heldFailures); ok {
		h.mu.Lock()
		h.failed[name]++
		h.mu.Unlock()
	}
}

// renderEnded records that the render of ctx failed with its context ended,
// which a failure is told of with status, when that render is a view
// navigation's fallback (holdReadFailures).
func renderEnded(ctx context.Context, status int) {
	if h, ok := ctx.Value(heldFailuresKey{}).(*heldFailures); ok {
		h.mu.Lock()
		h.ended = status
		h.mu.Unlock()
	}
}

// viewGensKey is the key of a page render's context that holds the
// generations of the live resources a view navigation's reads ran for
// (viewLiveGen), which the render keeps before it reads anything
// (keepViewGens).
type viewGensKey struct{}

// viewLiveGen returns the generation of the resource name for the audience
// of ctx, the page request's, as a render's read takes it (readLiveGen),
// and whether it is live: read once the resource's chain handed its
// endpoint request on, so no code of the resource's package runs for a
// visitor its middleware refuses, as on the live connection (handsOn), and
// before the resource's reads run, so the frame document never holds a
// generation newer than a result. An audience that fails or panics is the
// error.
func viewLiveGen(ctx context.Context, name string) (gen uint64, live bool, err error) {
	defer recoverPanic(&err)
	return liveGenOf(ctx, name)
}

// keepViewGens records in rc the generations of a view navigation's reads
// that the context of r, the render's request, holds: before any read of
// the render, whose layouts may read another set of the same resource
// after the navigation's reads ran.
func keepViewGens(rc *render.Context, r *http.Request) {
	gens, _ := r.Context().Value(viewGensKey{}).(map[string]uint64)
	for name, gen := range gens {
		rc.KeepLiveGen(name, gen)
	}
}

// asNavigation returns r, a view navigation, as the GET navigation it
// stands for, which the page renders for: its method GET, no body.
func asNavigation(r *http.Request) *http.Request {
	g := r.WithContext(r.Context())
	g.Method, g.Body, g.ContentLength = http.MethodGet, http.NoBody, 0
	return g
}

// answerFrame answers r, a view navigation as asNavigation gives it, with
// the frame document of page: the page rendered with its region empty and
// reads, the results of the reads it sent, in its table as reads of the
// region (keepReads), and gens, the generations of the live ones
// (keepViewGens), with the descriptors of the forms its view reaches
// (member d, render.ViewForms), with X-Templstack-View: 1, when its frame
// digest and its visitor's tag are the ones r sent; else, when the render
// failed or redirected, or when a form of the view is behind middleware
// that did not run for r (viewFormsPlaced), with the page's answer to r
// (answerPage), rendered again whole.
func answerFrame(rw http.ResponseWriter, r *http.Request, page func(r *http.Request) templ.Component, errorPages link.ErrorPages, reads []render.ResourceRead, gens map[string]uint64) {
	build := currentBuild()
	policy := responsePolicy(rw.Header())
	if !viewFormsPlaced(r) {
		answerPage(rw, r, page, errorPages)
		return
	}
	ctx := context.WithValue(withAnswerHeader(r, rw.Header()).Context(), viewSlotKey{}, reads)
	slot := r.WithContext(context.WithValue(ctx, viewGensKey{}, gens))
	out, err := renderPage(page, slot, build, policy)
	if _, failed := errors.AsType[failStatus](err); err != nil && !failed && !errors.Is(err, errNoPage) {
		// The page renders again, and its failure, if any, is logged as
		// the answer's: this one would be lost otherwise.
		slog.WarnContext(r.Context(), "ui: frame render of a view navigation failed", "path", r.URL.Path, "error", err)
	}
	if err != nil || out.redirected || out.frame == "" || out.frame != r.Header.Get(frameHeader) || out.visitor != visitorTagAttribute(r.Header.Get(visitorHeader)) {
		answerPage(rw, r, page, errorPages)
		return
	}
	rw.Header().Set(viewHeader, "1")
	writePage(rw, r, out, build)
}

// keepReads records reads in the render rc, inside its page region, as
// the region's reads would: each a consumer's, carried in member r of the
// table and left out of the frame's (render.FrameTable); one the layouts
// made before keeps their result, which fails the render when it cannot
// travel (render.Context.ConsumeResource).
func keepReads(rc *render.Context, reads []render.ResourceRead) error {
	for _, read := range reads {
		if _, ok := rc.LookupResource(read.Name, read.Args); !ok {
			rc.KeepResource(read)
		}
		if err := rc.ConsumeResource(read.Name, read.Args); err != nil {
			return resourceError(read.Name, err)
		}
	}
	return nil
}

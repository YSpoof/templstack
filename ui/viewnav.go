package ui

import (
	"context"
	"encoding/json/jsontext"
	"errors"
	"log/slog"
	"net/http"
	"reflect"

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
// (answerBatch); then the page renders with its region empty and the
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
	// data-templstack-visitor), "" for none.
	visitorHeader = "X-Templstack-Visitor"
	// viewHeader, 1, marks the answer that is a frame document.
	viewHeader = "X-Templstack-View"
)

// viewSlotKey is the key of a page render's context that holds the reads
// whose results fill its empty page region (PageRegion).
type viewSlotKey struct{}

// viewNavigation reports whether r, a page data request, is the one of a
// navigation the browser renders: it carries X-Templstack-Navigate: 1 and
// X-Templstack-Frame, to a page whose view pages.js names (navigable).
// Any other is the page data request alone.
func viewNavigation(r *http.Request) bool {
	if !navigates(r) || r.Header.Values(frameHeader) == nil {
		return false
	}
	key := routeView(r) // takes views' lock itself
	views.Lock()
	v := views.byKey[key]
	views.Unlock()
	return navigable(treeOf(r.Context()), v)
}

// serveViewNavigation answers the view navigation r to the page of the
// page function page, with its error pages: 404 unless it reached a route
// tree's page that has a view through formPost, which checked it; the
// page's GET navigation answer, nothing read, for an empty frame digest or
// a flash waiting; the body (413, 400; [] for a view that reads nothing);
// then, behind the
// page's chain, the reads in order as the data request runs them, whose
// chain's answer or redirect answer is the answer; then the frame
// document (answerFrame), or the page's GET navigation answer when a read
// failed. Every answer after the body carries the
// program's build in X-Templstack-Page; every one is Cache-Control:
// no-store.
func serveViewNavigation(rw http.ResponseWriter, r *http.Request, page func(r *http.Request) templ.Component, errorPages link.ErrorPages) {
	rw.Header().Set("Cache-Control", "no-store")
	in, _ := r.Context().Value(dataKey{}).(*http.Request)
	if in == nil || routeView(r) == "" {
		http.NotFound(rw, r)
		return
	}
	get := asNavigation(r)
	// No frame on screen, which the runtime never sends: nothing to compare,
	// so nothing runs for it.
	if flashHeld(r) || r.Header.Get(frameHeader) == "" {
		answerPage(rw, get, page, errorPages)
		return
	}
	reads, err := decodeReads(http.MaxBytesReader(rw, r.Body, maxBody), "reads", "read", func(dec *jsontext.Decoder) (resourceRead, error) {
		return readOne(r.Context(), dec)
	})
	if err != nil && !errors.Is(err, errNoReads) {
		refuseBody(rw, err)
		return
	}
	rw.Header().Set(pageHeader, currentBuild())
	// A page, whatever the answer: before any chain runs (answerBatch).
	rw.Header().Set("Content-Type", "text/html; charset=utf-8")
	answerBatch(rw, r, in, reads, func(items [][]byte, values []reflect.Value) {
		results := make([]render.ResourceRead, len(reads))
		for i, read := range reads {
			if !values[i].IsValid() {
				answerPage(rw, get, page, errorPages)
				return
			}
			key, _ := setKey(read.args) // decodeReads encoded it already
			results[i] = render.ResourceRead{Name: read.name, Args: jsontext.Value(key), Value: values[i].Interface(), Typed: items[i]}
		}
		answerFrame(rw, get, page, errorPages, results)
	})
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
// region (keepReads), with X-Templstack-View: 1, when its frame digest and
// its visitor's tag are the ones r sent; else, or when the render failed
// or redirected, with the page's answer to r (answerPage), rendered again
// whole.
func answerFrame(rw http.ResponseWriter, r *http.Request, page func(r *http.Request) templ.Component, errorPages link.ErrorPages, reads []render.ResourceRead) {
	build := currentBuild()
	policy := responsePolicy(rw.Header())
	slot := r.WithContext(context.WithValue(withAnswerHeader(r, rw.Header()).Context(), viewSlotKey{}, reads))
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
// made before keeps their result.
func keepReads(rc *render.Context, reads []render.ResourceRead) {
	for _, read := range reads {
		if _, ok := rc.LookupResource(read.Name, read.Args); !ok {
			rc.KeepResource(read)
		}
		rc.ConsumeResource(read.Name, read.Args)
	}
}

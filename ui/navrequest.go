package ui

import (
	"context"
	"net/http"
	"strings"
	"sync/atomic"
)

// IsDataRequest reports whether r is a page data request: a POST to a
// page's URL with X-Templstack-Data: 1, the runtime's request for the
// results of a page's reads, also the one of a navigation the browser
// renders (IsViewNavigation), while ServerNavigation(false) is set or
// for a page marked ssr=false (docs/pageviews.md). It is what the page's
// handler answers as one. A middleware of a page's chain asks it to tell
// that request from a form submission, which is a POST to the same URL,
// never r.Method alone: a guard answers it as it would the page, a login
// step returns to its URL, which is the page's. In a resource's chain run
// for one of its reads it is false: that request is the endpoint's; in
// middleware wrapped around a tree's Handler(), which does not know the
// route yet, it is true only while ServerNavigation(false) is set. It
// reads headers, which any client can send: it never decides access. The
// runtime's GET navigation is IsNavigation, never a data request; a
// document load is none of IsDataRequest, IsViewNavigation and
// IsNavigation.
func IsDataRequest(r *http.Request) bool {
	_, checked := r.Context().Value(dataKey{}).(*http.Request)
	return checked || isData(r)
}

// IsViewNavigation reports whether r is the request of a navigation the
// browser renders (a view navigation, docs/pageviews.md): a page data
// request (IsDataRequest) with X-Templstack-Navigate: 1 and the frame
// digest of the page on screen in X-Templstack-Frame, to a page whose view
// the browser renders. It is what the page's handler answers as one: the
// page's layouts around the view's data, or the whole page as its GET
// navigation would answer. A middleware of a page's chain asks it for
// what it does for a navigation, never r.Method alone, which is POST; its
// URL is the page's. AnswerWithPage asks for the whole page. It is false
// in a resource's chain and in middleware wrapped around a tree's
// Handler(), which does not know the route yet. A view navigation is never
// a navigation (IsNavigation): ask both for every navigation in place.
func IsViewNavigation(r *http.Request) bool { return IsDataRequest(r) && viewNavigation(r) }

// IsNavigation reports whether r is a navigation in place the server
// answers with the page: the GET (or HEAD) the runtime sends with
// X-Templstack-Navigate: 1, its prefetch included, which the page's
// handler answers without the runtime's script links, as the document load
// it stands for. A middleware asks it to treat that request as the
// document load: one that answers a document load with Clear-Site-Data
// withholds it here, where clearing would end the page on screen. A view
// navigation, rendered by the browser, is IsViewNavigation and never
// IsNavigation; a page data request is IsDataRequest alone; a document
// load is none of the three. It reads the method and a header, so it
// answers alike in a page's chain and in middleware wrapped around a
// tree's Handler(); any client can send the header: it proves nothing
// about where the request came from and never decides access.
func IsNavigation(r *http.Request) bool {
	return (r.Method == http.MethodGet || r.Method == http.MethodHead) && navigates(r)
}

// IsPrefetch reports whether r is a request sent ahead of a navigation, that
// no visitor has asked to follow yet: the runtime's fetch of a page on press,
// hover, focus, touch or viewport (docs/navigation.md), a GET or HEAD with
// X-Templstack-Prefetch: 1, which the runtime sends beside
// X-Templstack-Navigate: 1 (IsNavigation too) and which counts without it,
// and the browser's own prefetch or prerender of a link, a
// GET or HEAD with Sec-Purpose: prefetch (possibly followed by
// ";prerender"), which is a document load. Purpose, the older name, is not
// read, and a view navigation (IsViewNavigation) is never one: the browser
// renders its view and sends the request when the visitor navigates. A
// middleware or page asks it to leave out what a GET does beyond answering
// (marking something read, ending a first-run step, counting a view): the
// request may never become a navigation. But the answer to a prefetch is
// shown as the page when the visitor does navigate, within 30 seconds and
// once, without a second request: what was skipped for it does not run at the
// navigation either. A GET must be safe (docs/navigation.md); a change the
// visitor causes is a procedure call or a form submission, which no prefetch
// sends, and IsPrefetch is for the GET that has one anyway. It reads headers,
// which any client can send: it never decides access.
func IsPrefetch(r *http.Request) bool {
	purpose, _, _ := strings.Cut(r.Header.Get("Sec-Purpose"), ";")
	return runtimePrefetch(r) || isGetOrHead(r) && strings.TrimSpace(purpose) == "prefetch"
}

// runtimePrefetch reports whether r is the runtime's prefetch of a page: a
// GET or HEAD with X-Templstack-Prefetch: 1, which the runtime sends beside
// X-Templstack-Navigate: 1, read with it or without.
func runtimePrefetch(r *http.Request) bool {
	return isGetOrHead(r) && r.Header.Get(prefetchHeader) == "1"
}

// isGetOrHead reports whether r is a GET or a HEAD.
func isGetOrHead(r *http.Request) bool {
	return r.Method == http.MethodGet || r.Method == http.MethodHead
}

// AnswerWithPage, called by a middleware of a page's chain before it hands
// the request on, has the view navigation it serves (IsViewNavigation)
// answered with the whole page, as its GET navigation is, with the
// headers and status the answer has when nothing is on screen to compare:
// no read runs behind its resource's chain, the page's render reads each
// with the context the page's chain handed on. A middleware that changes
// the visitor for the rest of the request (a rotated session token) calls
// it, since a resource's chain gets the request as it arrived. It costs a
// server render instead of the data answer. On any other request it does
// nothing: a page's GET, a page data request without navigation, a form
// submission, and a resource's chain, also the one a read of the view
// navigation runs behind, which runs once the page's chain ran: too late.
// ctx is the request's, as for Cookie.
func AnswerWithPage(ctx context.Context) {
	if _, data := ctx.Value(dataKey{}).(*http.Request); data {
		pageAsked(ctx).Store(true)
	}
}

// pageAskedKey is the key of the value kept for a request (OncePerRequest)
// that AnswerWithPage sets.
type pageAskedKey struct{}

// pageAsked returns whether a middleware of the page's chain of the
// request of ctx, a page data request, called AnswerWithPage: a value it
// keeps for the request.
func pageAsked(ctx context.Context) *atomic.Bool {
	v, _ := record(ctx, "ui.AnswerWithPage").Once(pageAskedKey{}, func() any { return new(atomic.Bool) })
	return v.(*atomic.Bool)
}

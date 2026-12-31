package ui

import (
	"bytes"
	"context"
	"encoding/json/jsontext"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"reflect"
	"slices"
	"sync"

	"github.com/yspoof/templstack/ui/internal/link"
)

// The page data request: a POST to a page's URL with X-Templstack-Data: 1,
// whose body names resource reads, [NAME, ARGS] each:
//
//	[["posts.get",["3"]],["posts.comments",["3","1"]]]
//
// The checks of a resource request run first (checkData), before the
// page's middleware in a route tree (formPost); then, behind it, the reads
// run as a batch of resource endpoint calls (answerBatch): each resource
// behind its own chain, run against the endpoint's request, and with that
// request, so a data request never answers a visitor what the endpoint
// would refuse them. The answer is the endpoint's items, one per read
// (serveData, from servePage). No page function, layout or render runs;
// a view navigation, the same request for a navigation, renders the
// layouts (viewnav.go). It is off by default: only ServerNavigation(false)
// (view.go) turns it on, and an ssr=false page's route (pagemode.go) asks
// it of its own; until then the header is ignored (isData).

// dataHeader, set to 1 on a POST to a page's URL, marks a page data
// request.
const dataHeader = "X-Templstack-Data"

// dataKey is the key of the request context that holds, for a page data
// request that passed checkData, the request as it entered the page's
// middleware (entered).
type dataKey struct{}

// entered returns a copy of r, a page data request that passed checkData,
// as it enters the page's middleware (formPost): its context holds only
// what the framework's entries put there (the route tree, the request
// record), and its header, URL and forms are copies, which a middleware
// that changes r's in place does not reach. Each read's endpoint request
// is built from it (endpointRequest), never from the request the page's
// chain handed on: nothing that chain stored from the page's URL reaches
// a resource's chain or function.
func entered(r *http.Request) *http.Request { return r.Clone(r.Context()) }

var dataEndpoint = endpoint{refused: "ui: page data request refused", key: "page"}

// isData reports whether r is a page data request: never while navigations
// are the server's only (ServerNavigation), which ignores the header, but
// for the route of an ssr=false page, whose view the browser renders at a
// document load: its data request is answered whatever ServerNavigation
// says, with the same checks. It runs inside the route (formPost, servePage),
// where the request knows its pattern.
func isData(r *http.Request) bool {
	return r.Method == http.MethodPost && r.Header.Get(dataHeader) == "1" && (dataServed.Load() || routeMode(r) == link.SSROff)
}

// dataScreened reports whether r gets checkData's checks before any
// middleware (screen): a page data request of its route (isData), or a
// POST with the header to any URL of a tree that has an ssr=false page,
// which answers one at that page whatever ServerNavigation says, so that
// the checks tell no page of the tree from another or from a path that
// names none.
func dataScreened(r *http.Request) bool {
	if isData(r) {
		return true
	}
	t := treeOf(r.Context())
	return r.Method == http.MethodPost && r.Header.Get(dataHeader) == "1" && t != nil && hasBrowserPages(t)
}

// checkData answers a page data request that fails a check of a resource
// request (checkPost: 403 without X-Templstack-Request: 1 or from another
// site or origin, 412 for a page of another build, 415 for a body that is
// not JSON) and reports whether r passed. Every answer from here is
// Cache-Control: no-store. A request that passes has its body bounded by
// maxBody: the page's middleware, which runs next, may read it too.
func checkData(rw http.ResponseWriter, r *http.Request) bool {
	rw.Header().Set("Cache-Control", "no-store")
	if !checkPost(rw, r, crossOrigin, dataEndpoint, r.URL.Path) {
		return false
	}
	r.Body = http.MaxBytesReader(rw, r.Body, maxBody)
	return true
}

// serveData answers the page data request r: 404 unless it reached a
// route tree's page that has a view (routeView) through formPost, which
// checked it, so no page function runs for a data request; 204 without a
// body when a flash waits in its cookie, so the page is fetched through
// the server, which shows it; the body (413, 400, nothing run); then each
// read in order as their endpoints run them (answerBatch): the items, a
// chain's own answer, a redirect answer, or 503 for a deadline that
// passed. Every answer after the body carries the program's build in
// X-Templstack-Page.
func serveData(rw http.ResponseWriter, r *http.Request) {
	in := dataEntry(rw, r)
	if in == nil {
		return
	}
	if flashWaiting(r) {
		rw.WriteHeader(http.StatusNoContent)
		return
	}
	reads, err := bodyReads(rw, r)
	if err != nil {
		refuseBody(rw, r, err)
		return
	}
	rw.Header().Set(pageHeader, currentBuild())
	// Before any chain runs: one may send the answer when it returns
	// (http.TimeoutHandler, a buffering writer), before the items.
	itemsHeader(rw.Header())
	answerBatch(rw, r, in, reads, func(items [][]byte, _ []reflect.Value) { writeItems(rw, items) })
}

// dataEntry returns r, a page data request, as it entered its page
// (dataKey), with Cache-Control: no-store set on the answer; or nil, the
// answer 404 sent, unless r reached a route tree's page that has a view
// (routeView) through formPost, which checked it.
func dataEntry(rw http.ResponseWriter, r *http.Request) *http.Request {
	rw.Header().Set("Cache-Control", "no-store")
	in, _ := r.Context().Value(dataKey{}).(*http.Request)
	if in == nil || routeView(r) == "" {
		answerNotFound(rw, r)
		return nil
	}
	return in
}

// bodyReads reads the body of the page data request r, bounded by maxBody:
// its reads, each of a resource the page may read (readOne).
func bodyReads(rw http.ResponseWriter, r *http.Request) ([]resourceRead, error) {
	return decodeReads(http.MaxBytesReader(rw, r.Body, maxBody), "reads", "read", func(dec *jsontext.Decoder) (resourceRead, error) {
		return readOne(r.Context(), dec)
	})
}

// answerBatch runs reads of the request r, which entered the page as in,
// as a batch of resource endpoint calls, one per resource named, in order
// of first read: each served behind the resource's chain
// (serveResourceChain) with the request its endpoint would get
// (endpointRequest), and run with the request that chain hands on
// (readItems). A chain that answers itself (a refusal, a redirect) answers
// the whole request, as a run that ends it does; otherwise done answers
// it, with every read's item and result (readItems), in the order of the
// body: the data request's items (serveData), or a view navigation's page
// (viewnav.go). The caller sets the answer's header before: a chain may
// send the answer when it returns (http.TimeoutHandler, a buffering
// writer).
//
// rw is the writer the page's chain handed on: a resource's chain writes
// through the page's wrappers of it, as the page's own answer would, until
// its read answered: what it writes afterwards is dropped (answerWriter). A
// wrapper decides how the answer is sent, not what a resource tells.
func answerBatch(rw http.ResponseWriter, r, in *http.Request, reads []resourceRead, done func(items [][]byte, values []reflect.Value)) {
	answerAdmitted(rw, r, in, reads, nil, done)
}

// answerAdmitted is answerBatch with admitted, nil for none: it is called
// for each resource once its chain handed the request on, before its reads
// run, for what a view navigation asks of the resource's own code beside
// its function (its audience). When it reports false no read of that
// resource or of a later one runs, and done answers, with the items and
// results so far.
func answerAdmitted(rw http.ResponseWriter, r, in *http.Request, reads []resourceRead, admitted func(name string) bool, done func(items [][]byte, values []reflect.Value)) {
	items := make([][]byte, len(reads))
	values := make([]reflect.Value, len(reads))
	for _, name := range namesOf(reads) {
		at, sets := readsOf(reads, name)
		// A chain may answer and return while its handler still runs in a
		// goroutine of its own (http.TimeoutHandler at its deadline): what
		// that run gives once the chain returned is dropped.
		var mu sync.Mutex
		ran, stopped, returned := false, false, false
		serveResourceChain(rw, endpointRequest(r, in, name, sets), name, func(rw http.ResponseWriter, r *http.Request) bool {
			ok := admitted == nil || admitted(name)
			var got [][]byte
			var results []reflect.Value
			ended := false
			if ok {
				got, results, ended = readItems(rw, r, sets)
			}
			mu.Lock()
			defer mu.Unlock()
			if returned {
				return false
			}
			for j, item := range got {
				items[at[j]], values[at[j]] = item, results[j]
			}
			ran, stopped = ok && !ended, !ok
			return !ended // done answers with the items, or for a resource not admitted
		})
		mu.Lock()
		returned = true
		mu.Unlock()
		if stopped {
			break
		}
		if !ran {
			return
		}
	}
	linesOnce(rw.Header())
	done(items, values)
}

// linesOnce drops the repeats of each line of h, a name with a value it
// holds already: the page's chain and each resource's run once each, and a
// middleware they share may add the same line each time (a session's
// Set-Cookie), which goes out once.
func linesOnce(h http.Header) {
	for name, values := range h {
		var once []string
		for _, v := range values {
			if !slices.Contains(once, v) {
				once = append(once, v)
			}
		}
		h[name] = once
	}
}

// namesOf returns the resource names of reads, each once, in order of
// first read.
func namesOf(reads []resourceRead) []string {
	var names []string
	for _, read := range reads {
		if !slices.Contains(names, read.name) {
			names = append(names, read.name)
		}
	}
	return names
}

// endpointRequest returns the request the endpoint of the resource name
// would get for sets from the visitor of r, a data request that entered
// the page as in: POST resourcePath+name, no query, no path values and no
// parsed form, the sets as its body; in's headers (cookies included) but
// the data request's own, its host, remote address, TLS state and
// protocol; and in's context, which carries the visitor's request record
// and the request's cancellation, but no value or deadline of the page's
// middleware. The list of the request's failures (collectFailures) is r's,
// so the error hook hears a resource's failure after the answer, as from
// the endpoint; and when r is the runtime's prefetch, so is the endpoint
// request (prefetchKey), as IsPrefetch reports in its resource's chain.
//
// The request record is the page's: a cookie or session a page's
// middleware set in it is one the visitor would carry to the endpoint
// anyway, once the page's answer sets it.
func endpointRequest(r, in *http.Request, name string, sets []resourceRead) *http.Request {
	body := []byte{'['}
	for i, set := range sets {
		key, _ := setKey(set.args) // decodeReads encoded it already
		if i > 0 {
			body = append(body, ',')
		}
		body = append(body, key...)
	}
	body = append(body, ']')
	ctx := in.Context()
	if fs, ok := r.Context().Value(failuresKey{}).(*failures); ok {
		ctx = context.WithValue(ctx, failuresKey{}, fs)
	}
	if runtimePrefetch(r) {
		ctx = context.WithValue(ctx, prefetchKey{}, true)
	}
	e, _ := http.NewRequestWithContext(ctx, http.MethodPost, resourcePath+name, bytes.NewReader(body)) // a path of ours: valid
	e.Header = in.Header.Clone()
	e.Header.Del(dataHeader)
	e.Header.Del("Content-Length")
	e.Proto, e.ProtoMajor, e.ProtoMinor = in.Proto, in.ProtoMajor, in.ProtoMinor
	e.Host, e.RemoteAddr, e.TLS, e.RequestURI = in.Host, in.RemoteAddr, in.TLS, e.URL.RequestURI()
	return e
}

// errNotRead is the refusal of a read of a resource the page may not read,
// one answer for every reason, so it tells nothing of other pages.
var errNotRead = errors.New("no resource this page reads")

// readOne reads one read of a page data request, [NAME, ARGS], of a
// resource the page of ctx may read (pageResource), its arguments decoded
// strictly as a call's are (readRead).
func readOne(ctx context.Context, dec *jsontext.Decoder) (resourceRead, error) {
	return readRead(dec, func(name string) (*proc, error) {
		p, err := pageResource(ctx, name)
		if err != nil {
			// Any visitor can send any name: not the author's mistake.
			slog.DebugContext(ctx, dataEndpoint.refused, "resource", name, "reason", err.Error())
			return nil, errNotRead
		}
		return p, nil
	})
}

// readRead reads one read, [NAME, ARGS], of the resource lookup returns
// for NAME, or its error, the arguments decoded strictly as a call's are:
// a read of a page data request (readOne) or of a mutation
// (resourceride.go).
func readRead(dec *jsontext.Decoder, lookup func(name string) (*proc, error)) (resourceRead, error) {
	if err := expect(dec, '[', "a read [NAME, ARGS]"); err != nil {
		return resourceRead{}, err
	}
	tok, err := dec.ReadToken()
	if err != nil {
		return resourceRead{}, err
	}
	if tok.Kind() != '"' {
		return resourceRead{}, fmt.Errorf("a resource's name expected, got %s", tok.Kind())
	}
	name := tok.String()
	p, err := lookup(name)
	if err != nil {
		return resourceRead{}, err
	}
	if err := expect(dec, '[', "an array of arguments"); err != nil {
		return resourceRead{}, err
	}
	args, err := readCallArgs(dec, p.params)
	if err != nil {
		return resourceRead{}, err
	}
	return resourceRead{p, name, args}, expect(dec, ']', "the end of the read")
}

// pageResource returns the resource name for a read of the page whose
// request passed the chain recorded in ctx: one the handler serves, as its
// endpoint does (servedResource), behind middleware the page's chain starts
// with, as the page's render reads it (checkPlacementOf).
func pageResource(ctx context.Context, name string) (*proc, error) {
	p := servedResource(ctx, name)
	if p == nil {
		return nil, errors.New("no resource served here")
	}
	return p, checkPlacementOf(ctx, resourceEndpoint, name, "read it")
}

// routeView returns the key of the registered view of the route of r, a
// request of a route tree's page, "" for none: the tree lists the view of
// its route (TreeSpec.Views, by the pattern without its method); a csr=false
// route has none. A
// variable so that the tests of this package, which serve no route tree,
// can stand in for a tree's page with a view.
var routeView = func(r *http.Request) string {
	t, pattern := routeOf(r)
	if t == nil || t.Spec.Modes[pattern] == link.CSROff {
		return ""
	}
	key := t.Spec.Views[pattern]
	if viewOf(key) == nil {
		return ""
	}
	return key
}

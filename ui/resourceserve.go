package ui

import (
	"context"
	"encoding/json/jsontext"
	"errors"
	"fmt"
	"io"
	"net/http"
	"reflect"
	"strconv"
	"strings"

	"github.com/yspoof/templstack/internal/render"
)

// resourcePath is where requests of resources arrive: resourcePath followed
// by the resource's name.
const resourcePath = AssetsPath + "resource/"

// maxResourceSets is how many argument sets one request of a resource may
// carry.
const maxResourceSets = 32

// newResourceHandler returns the handler of resource requests, for paths
// under resourcePath. Every check of a procedure call runs before the
// resource's function, because the request comes from the browser and is
// user input.
func newResourceHandler() http.Handler {
	return newResourceHandlerWith(crossOrigin)
}

// newResourceHandlerWith is newResourceHandler with its own cross-origin
// protection, so tests can trust origins without changing the program's.
func newResourceHandlerWith(protection *http.CrossOriginProtection) http.Handler {
	return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) { serveResource(rw, r, protection) })
}

// serveResource answers POST /_templstack/resource/NAME, whose body is a
// JSON array of 1 to maxResourceSets argument arrays, each once:
//
//	[["2"],["3"]]
//
// in the order of a procedure call: checkPost (403, 405, 403, 412, 415), then
// the name (404, also one the handler does not serve), the resource's
// chain (serveResourceChain), then the body (413, 400), all before any
// run. Each set
// runs in order, with a Cx of its own, and the answer is 200 with one item
// per set: [TYPE, VALUE] for a result, [STATUS] for a status the function
// chose (cx.Fail) or a failure (500, logged), so one set's failure leaves
// the others' results. A redirect (cx.Redirect) ends the request: the sets
// after it do not run and the answer is the redirect answer; so does a
// deadline of the request's context that passed (a middleware's timeout) or
// a middleware's cancel of it, answered 503, and a client that went away,
// answered nothing.
func serveResource(rw http.ResponseWriter, r *http.Request, protection *http.CrossOriginProtection) {
	// A result belongs to one visitor; no cache may answer another with it.
	rw.Header().Set("Cache-Control", "no-store")
	name, _ := strings.CutPrefix(r.URL.Path, resourcePath)
	if !checkPost(rw, r, protection, resourceEndpoint, name) {
		return
	}
	p := servedResource(r.Context(), name)
	if p == nil {
		answerNotFound(rw, r)
		return
	}
	r.Body = http.MaxBytesReader(rw, r.Body, maxBody) // the chain may read it too
	serveResourceChain(rw, r, name, func(rw http.ResponseWriter, r *http.Request) bool {
		markVisitor(rw, r, resourceEndpoint, name)
		reads, err := decodeSets(r.Body, p, name)
		if err != nil {
			refuseBody(rw, r, err)
			return false
		}
		if items, _, ended := readItems(rw, r, reads); !ended {
			writeItems(rw, items)
		}
		return false
	})
}

// servedResource returns the resource name when the handler serving the
// request of ctx serves it (servedHere), else nil: the first check of a
// resource's request and of each read of a page data request (pagedata.go).
func servedResource(ctx context.Context, name string) *proc {
	if p := lookupResource(name); p != nil && servedHere(ctx, resourceEndpoint.key, name) {
		return p
	}
	return nil
}

// resourceRead is one run of a resource: the resource p, called name, with
// args.
type resourceRead struct {
	p    *proc
	name string
	args []reflect.Value
}

// readsOf returns the reads of the resource name among reads, sets, in
// order, and the place of each in reads, at.
func readsOf(reads []resourceRead, name string) (at []int, sets []resourceRead) {
	for i, read := range reads {
		if read.name == name {
			at, sets = append(at, i), append(sets, read)
		}
	}
	return at, sets
}

// decodeSets reads the body of a request of the resource p, called name: an
// array of argument arrays, each decoded strictly into p's parameters as a
// call's arguments are, at most maxResourceSets, none empty of sets and
// none twice. It reads as it goes and stops at the first set too many.
func decodeSets(body io.Reader, p *proc, name string) ([]resourceRead, error) {
	return decodeReads(body, "argument arrays", "set", func(dec *jsontext.Decoder) (resourceRead, error) {
		if err := expect(dec, '[', "an array of arguments"); err != nil {
			return resourceRead{}, err
		}
		args, err := readCallArgs(dec, p.params)
		return resourceRead{p, name, args}, err
	})
}

// decodeReads reads an array of reads, called many (one each), each read by
// decode, at most maxResourceSets, none empty of reads (errNoReads) and
// none twice (readReads): the body of a resource request or of a page data
// request, with nothing after it.
func decodeReads(body io.Reader, many, one string, decode func(dec *jsontext.Decoder) (resourceRead, error)) ([]resourceRead, error) {
	dec := jsontext.NewDecoder(body)
	reads, err := readReads(dec, many, one, decode)
	if err != nil && !errors.Is(err, errNoReads) {
		return nil, err
	}
	if end := bodyEnd(dec, "the body"); end != nil {
		return nil, end
	}
	return reads, err
}

// readReads reads from dec an array of reads, called many (one each), each
// read by decode, at most maxResourceSets, none twice, and an error
// wrapping errNoReads for an empty array: decodeReads, and the reads a
// mutation carries (resourceride.go). It reads as it goes and stops at the
// first read too many.
func readReads(dec *jsontext.Decoder, many, one string, decode func(dec *jsontext.Decoder) (resourceRead, error)) ([]resourceRead, error) {
	if err := expect(dec, '[', "an array of "+many); err != nil {
		return nil, err
	}
	var reads []resourceRead
	seen := map[string]bool{}
	for dec.PeekKind() != ']' {
		n := len(reads) + 1
		if n > maxResourceSets {
			return nil, fmt.Errorf("more than %d %s", maxResourceSets, many)
		}
		read, err := decode(dec)
		if err != nil {
			return nil, fmt.Errorf("%s %d: %w", one, n, err)
		}
		key, err := setKey(read.args)
		if err != nil {
			return nil, fmt.Errorf("%s %d: %w", one, n, err)
		}
		// The arguments' key is JSON: it holds no raw line feed.
		key = read.name + "\n" + key
		if seen[key] {
			return nil, fmt.Errorf("%s %d is given twice", one, n)
		}
		seen[key] = true
		reads = append(reads, read)
	}
	if _, err := dec.ReadToken(); err != nil { // the closing bracket
		return nil, err
	}
	if len(reads) == 0 {
		return nil, fmt.Errorf("the array of %s %w", many, errNoReads)
	}
	return reads, nil
}

// errNoReads is the error of decodeReads for an empty array, which only a
// view navigation takes (viewnav.go).
var errNoReads = errors.New("is empty")

// setKey returns the key of a decoded set of arguments: its encoded form,
// the one a render's memo keys it by.
func setKey(args []reflect.Value) (string, error) {
	values := make([]any, len(args))
	for i, a := range args {
		values[i] = a.Interface()
	}
	key, err := render.EncodeArgs(values)
	return string(key), err
}

// readItems runs each of reads in order, with the request the middleware
// handed on, and returns their items, and the results of those that gave
// one (the zero Value for the others): the loop of a resource request and
// of each resource of a page data request (pagedata.go). A run that ends
// the request answers rw itself and reports ended: a redirect, a deadline
// that passed or a middleware's cancel (503), or a client that went away
// (nothing).
func readItems(rw http.ResponseWriter, r *http.Request, reads []resourceRead) (items [][]byte, values []reflect.Value, ended bool) {
	for _, read := range reads {
		name := read.name
		cx := resourceCx(r.Context(), r, name)
		value, err := runResource(cx, func(cx *Cx) (reflect.Value, error) { return callResource(read.p, cx, read.args) })
		// Checked after each set, the last one too, before its outcome is
		// written (answerContextDone).
		if r.Context().Err() != nil {
			gone := clientGone(r)
			// A failure of the function's own (a panic, an error that is
			// not the context's) is logged and told all the same, as a
			// procedure's is, with the status answered (endedStatus); the
			// context's own error is not (logFailure).
			if _, chosen := errors.AsType[failStatus](err); err != nil && !chosen {
				logFailure(r, Failure{Kind: resourceEndpoint.key, Name: name, Status: endedStatus(gone), Err: err}, "ui: resource failed", resourceEndpoint.key, name, "error", err)
			}
			answerContextDone(rw, r, gone)
			return nil, nil, true
		}
		if err == nil && cx.redirected {
			answerEndpointRedirect(rw, r, cx.redirect, resourceEndpoint, name)
			return nil, nil, true
		}
		var item jsontext.Value
		if err == nil {
			item, err = render.TypedResult(value)
		}
		if err != nil {
			item, value = failedItem(r, name, err), reflect.Value{}
		}
		items = append(items, item)
		values = append(values, value)
	}
	return items, values, false
}

// writeItems answers items, a JSON array of them.
func writeItems(rw http.ResponseWriter, items [][]byte) {
	body := []byte{'['}
	for i, item := range items {
		if i > 0 {
			body = append(body, ',')
		}
		body = append(body, item...)
	}
	itemsHeader(rw.Header())
	_, _ = rw.Write(append(body, ']')) // the client went away; nothing to do
}

// itemsHeader sets the header of an answer of items, or of an envelope
// that carries them (writeEnvelope), in h: JSON, never sniffed.
func itemsHeader(h http.Header) {
	h.Set("Content-Type", "application/json")
	h.Set("X-Content-Type-Options", "nosniff")
}

// serveResourceChain serves r, a request of the resource name in the
// endpoint's form, behind the resource's chain: the one way a resource's
// middleware runs, for its endpoint (serveResource), for each resource of
// a page data request (answerBatch) and for the reads that ride in a
// mutation's answer (rideBatch). serve reports pending when its read gave
// items that go out after the chain returned (a batch's). The chain writes
// through an answerWriter: what it writes once the read answered is
// dropped, the read having answered when serve returned with items
// pending, or once what serve wrote itself (the endpoint's items, a
// redirect, a 503) went through that writer before serve returned. A read
// that ended the request into a middleware's buffer (http.TimeoutHandler),
// never through the writer, has not answered: the middleware's own answer,
// which it writes when it returns or at its deadline, is the request's.
func serveResourceChain(rw http.ResponseWriter, r *http.Request, name string, serve func(rw http.ResponseWriter, r *http.Request) (pending bool)) {
	m := chainOf(resourceEndpoint.key, name)
	if m == nil {
		serve(rw, r)
		return
	}
	w := &answerWriter{ResponseWriter: rw, r: r, name: name, dir: guardOf(m)}
	serveBehind(w, r, m, func(rw http.ResponseWriter, r *http.Request) {
		if serve(rw, r) || w.wrote.Load() {
			w.answered.Store(true)
		}
	})
}

// callResource calls the function of the resource p with cx and args.
func callResource(p *proc, cx *Cx, args []reflect.Value) (reflect.Value, error) {
	out := p.fn.Call(append([]reflect.Value{reflect.ValueOf(cx)}, args...))
	err, _ := out[1].Interface().(error)
	return out[0], err
}

// failedItem returns the answer item of one set of the resource name of the
// request r, whose run gave err or a result that cannot travel: [STATUS]
// for a chosen status, or [500] for a failure, logged. The item of one that
// gave a result is [TYPE, VALUE] (render.TypedResult).
func failedItem(r *http.Request, name string, err error) []byte {
	if status, chosen := errors.AsType[failStatus](err); chosen {
		return []byte("[" + strconv.Itoa(int(status)) + "]")
	}
	resourceEndpoint.logFailed(r, name, err)
	return []byte("[500]")
}

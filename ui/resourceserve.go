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
// in the order of a procedure call: the name (404, also one the handler
// does not serve), then serveChecked: checkPost (405, 403, 412, 415), the
// resource's chain, then the body (413, 400), all before any run. Each set
// runs in order, with a Cx of its own, and the answer is 200 with one item
// per set: [TYPE, VALUE] for a result, [STATUS] for a status the function
// chose (cx.Fail) or a failure (500, logged), so one set's failure leaves
// the others' results. A redirect (cx.Redirect) ends the request: the sets
// after it do not run and the answer is the redirect answer; so does a
// deadline of the request's context that passed (a middleware's timeout),
// answered 503, and a client that went away, answered nothing.
func serveResource(rw http.ResponseWriter, r *http.Request, protection *http.CrossOriginProtection) {
	// A result belongs to one visitor; no cache may answer another with it.
	rw.Header().Set("Cache-Control", "no-store")
	name, _ := strings.CutPrefix(r.URL.Path, resourcePath)
	p := lookupResource(name)
	if p == nil || !servedHere(r.Context(), resourceEndpoint.key, name) {
		http.NotFound(rw, r)
		return
	}
	serveChecked(rw, r, protection, resourceEndpoint, name, func(body io.Reader) (http.HandlerFunc, error) {
		sets, err := decodeSets(body, p.params)
		return func(rw http.ResponseWriter, r *http.Request) { answerSets(rw, r, p, name, sets) }, err
	})
}

// decodeSets reads the body of a resource request: an array of argument
// arrays, each decoded strictly into params as a call's arguments are, at
// most maxResourceSets, none empty of sets and none twice. It reads as it
// goes and stops at the first set too many.
func decodeSets(body io.Reader, params []reflect.Type) ([][]reflect.Value, error) {
	dec := jsontext.NewDecoder(body)
	if err := expect(dec, '[', "an array of argument arrays"); err != nil {
		return nil, err
	}
	var sets [][]reflect.Value
	seen := map[string]bool{}
	for dec.PeekKind() != ']' {
		if len(sets) == maxResourceSets {
			return nil, fmt.Errorf("more than %d argument arrays", maxResourceSets)
		}
		if err := expect(dec, '[', "an array of arguments"); err != nil {
			return nil, fmt.Errorf("set %d: %w", len(sets)+1, err)
		}
		args, err := readCallArgs(dec, params)
		if err != nil {
			return nil, fmt.Errorf("set %d: %w", len(sets)+1, err)
		}
		key, err := setKey(args)
		if err != nil {
			return nil, fmt.Errorf("set %d: %w", len(sets)+1, err)
		}
		if seen[key] {
			return nil, fmt.Errorf("set %d is given twice", len(sets)+1)
		}
		seen[key] = true
		sets = append(sets, args)
	}
	if _, err := dec.ReadToken(); err != nil { // the closing bracket
		return nil, err
	}
	if len(sets) == 0 {
		return nil, errors.New("the array of argument arrays is empty")
	}
	return sets, bodyEnd(dec)
}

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

// answerSets runs the resource p, called name, for each of sets, with the
// request the middleware handed on, and answers.
func answerSets(rw http.ResponseWriter, r *http.Request, p *proc, name string, sets [][]reflect.Value) {
	body := []byte{'['}
	for i, args := range sets {
		cx := resourceCx(r.Context(), r, name)
		value, err := runResource(cx, func(cx *Cx) (reflect.Value, error) { return callResource(p, cx, args) })
		// Checked after each set, the last one too, before its outcome is
		// written or logged: a deadline of the server's (a middleware's
		// timeout) with the client still there is answered 503, as
		// http.TimeoutHandler does; a client that went away reads nothing.
		if ctxErr := r.Context().Err(); ctxErr != nil {
			if errors.Is(ctxErr, context.DeadlineExceeded) {
				http.Error(rw, "503 service unavailable", http.StatusServiceUnavailable)
			}
			return
		}
		if err == nil && cx.redirected {
			answerEndpointRedirect(rw, r, cx.redirect, resourceEndpoint, name)
			return
		}
		if i > 0 {
			body = append(body, ',')
		}
		body = append(body, resourceItem(r, name, value, err)...)
	}
	rw.Header().Set("Content-Type", "application/json")
	rw.Header().Set("X-Content-Type-Options", "nosniff")
	_, _ = rw.Write(append(body, ']')) // the client went away; nothing to do
}

// callResource calls the function of the resource p with cx and args.
func callResource(p *proc, cx *Cx, args []reflect.Value) (reflect.Value, error) {
	out := p.fn.Call(append([]reflect.Value{reflect.ValueOf(cx)}, args...))
	err, _ := out[1].Interface().(error)
	return out[0], err
}

// resourceItem returns the answer item of one set of the resource name of
// the request r, whose run gave value or err: [TYPE, VALUE], [STATUS] for
// a chosen status, or [500] for a failure, logged.
func resourceItem(r *http.Request, name string, value reflect.Value, err error) []byte {
	status, chosen := errors.AsType[failStatus](err)
	switch {
	case chosen:
		return []byte("[" + strconv.Itoa(int(status)) + "]")
	case err != nil:
		resourceEndpoint.logFailed(r, name, err)
		return []byte("[500]")
	}
	return render.TypedResult(value)
}

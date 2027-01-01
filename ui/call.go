package ui

import (
	"cmp"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"net/http"
	"reflect"
	"runtime"
	"strings"

	"github.com/yspoof/templstack/internal/render"
)

// callPath is where procedure calls arrive: callPath followed by the
// procedure's name.
const callPath = AssetsPath + "call/"

// newCallHandler returns the handler of procedure calls, for paths under
// callPath. Every check runs before the procedure's function, because the
// request comes from the browser and is user input.
func newCallHandler() http.Handler {
	return newCallHandlerWith(crossOrigin)
}

// newCallHandlerWith is newCallHandler with its own cross-origin protection,
// so tests can trust origins without changing the program's.
func newCallHandlerWith(protection *http.CrossOriginProtection) http.Handler {
	return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) { serveCall(rw, r, protection) })
}

func serveCall(rw http.ResponseWriter, r *http.Request, protection *http.CrossOriginProtection) {
	// A result belongs to one call; no cache may answer another call with it.
	rw.Header().Set("Cache-Control", "no-store")
	name, _ := strings.CutPrefix(r.URL.Path, callPath)
	// The checks before the name, so a malformed request tells no name.
	if !checkPost(rw, r, protection, procEndpoint, name) {
		return
	}
	p := lookupProc(name)
	if p == nil || !servedHere(r.Context(), procEndpoint.key, name) {
		answerNotFound(rw, r)
		return
	}
	d := p.refreshes()
	// The call as it entered the procedure's middleware: the riding reads'
	// endpoint requests are built from it (resourceride.go).
	var in *http.Request
	if d.resources != nil {
		in = entered(r)
	}
	serveChecked(rw, r, procEndpoint, p, name, func(body io.Reader) (http.HandlerFunc, error) {
		args, riders, reads, err := decodeCall(body, p.params, d)
		return func(rw http.ResponseWriter, r *http.Request) { runCall(rw, r, in, p, name, args, riders, reads) }, err
	})
}

// runCall runs the procedure p, called name, with args, read from the
// request the middleware handed on, and answers; with the render of each
// of riders whose shard the procedure refreshed (renderInline) or the
// items of reads whose resource it refreshed (rideResources, from in), the
// answer is {"result": RESULT, "shards": ENTRIES, "resources": ITEMS,
// "live": GENS}, each member only when it carries something.
func runCall(rw http.ResponseWriter, r, in *http.Request, p *proc, name string, args []reflect.Value, riders []rider, reads []resourceRead) {
	flashAsEvent(r)
	cx := &Cx{ctx: r.Context(), request: r}
	body, err := callResult(cx, p, args)
	if status, ok := errors.AsType[failStatus](err); ok {
		answerFailure(rw, r, int(status))
		return
	}
	if err != nil {
		procEndpoint.failed(rw, r, name, err)
		return
	}
	if !writeEmits(rw, r, cx.emits, procEndpoint, name) {
		return
	}
	if cx.redirected {
		answerEndpointRedirect(rw, r, cx.redirect, procEndpoint, name)
		return
	}
	writeRefresh(rw.Header(), cx)
	entries := renderInline(r, cx, riders, procEndpoint, name)
	items, gens := rideResources(r, in, cx, reads)
	if entries != nil || items != nil {
		writeEnvelope(rw, shardsAnswer{Result: body, Shards: entries, Resources: items, Live: gens})
		return
	}
	rw.Header().Set("Content-Type", "application/json")
	_, _ = rw.Write(body) // the client went away; nothing to do
}

// callResult runs the procedure and returns the body of the answer, none
// when the procedure redirected or failed with a status: its result is
// ignored then. A redirect wins over the failure, a panic over both.
func callResult(cx *Cx, p *proc, args []reflect.Value) ([]byte, error) {
	result, err := runProc(cx, p, args)
	if err != nil || cx.redirected {
		return nil, err
	}
	if cx.failure != nil {
		return nil, cx.failure
	}
	// The result travels as [TYPE, value]; text in it that is not valid UTF-8
	// fails here (render.ErrNotUTF8).
	typed, err := render.TypedValue(result)
	if err != nil {
		return nil, err
	}
	return json.Marshal(typed)
}

// runProc calls the procedure's function and turns a panic into an error
// that holds the stack.
func runProc(cx *Cx, p *proc, args []reflect.Value) (result reflect.Value, err error) {
	defer recoverPanic(&err)
	return callProc(cx, p, args), nil
}

// callProc calls the function of p, a procedure or a stream, and returns
// its result.
func callProc(cx *Cx, p *proc, args []reflect.Value) reflect.Value {
	return p.fn.Call(append([]reflect.Value{reflect.ValueOf(cx)}, args...))[0]
}

// recoverPanic, deferred, turns a panic into *err, an error that holds the
// stack. The stack is written without argument values, which debug.Stack
// prints and which may be user data or secrets.
func recoverPanic(err *error) {
	v := recover()
	if v == nil {
		return
	}
	if v == http.ErrAbortHandler {
		panic(v) // net/http uses it to abort the response on purpose
	}
	*err = &panicError{value: v, stack: stack()}
}

// stack returns the calling goroutine's frames as function and file:line.
func stack() string {
	pcs := make([]uintptr, 64)
	frames := runtime.CallersFrames(pcs[:runtime.Callers(2, pcs)])
	var b strings.Builder
	for more := true; more; {
		var frame runtime.Frame
		frame, more = frames.Next()
		fmt.Fprintf(&b, "%s\n\t%s:%d\n", frame.Function, frame.File, frame.Line)
	}
	return b.String()
}

var errNotArray = errors.New("the body is not a JSON array")

// decodeCall reads the body of a call: a JSON array with one entry per
// parameter, or, for a procedure that declares shards or resources (d),
// the object {"args": ARRAY, "shards": RIDERS, "resources": READS}, one of
// the last two left out (readCallRiders). It reads as it goes and stops
// after the first entry too many, so a long body is refused without being
// held in memory.
func decodeCall(body io.Reader, params []reflect.Type, d declared) (args []reflect.Value, riders []rider, reads []resourceRead, err error) {
	dec := jsontext.NewDecoder(body)
	tok, err := dec.ReadToken()
	switch {
	case err != nil:
		return nil, nil, nil, cmp.Or(readError(err), errNotArray)
	case tok.Kind() == '[':
		args, err = readCallArgs(dec, params)
	case tok.Kind() == '{' && (d.shards != nil || d.resources != nil):
		args, riders, reads, err = readCallRiders(dec, params, d)
	default:
		return nil, nil, nil, errNotArray
	}
	if err == nil {
		err = bodyEnd(dec, "the body")
	}
	if err != nil {
		return nil, nil, nil, err
	}
	return args, riders, reads, nil
}

// bodyEnd checks that nothing follows the value, called what, of a body
// that dec read: the error says the body was too large (readError), else
// "data after" what.
func bodyEnd(dec *jsontext.Decoder, what string) error {
	if _, err := dec.ReadToken(); err != io.EOF {
		return cmp.Or(readError(err), errors.New("data after "+what))
	}
	return nil
}

// readCallArgs reads the entries of an array of arguments, one per
// parameter, after its opening bracket, and the closing bracket.
func readCallArgs(dec *jsontext.Decoder, params []reflect.Type) ([]reflect.Value, error) {
	args := make([]reflect.Value, 0, len(params))
	// PeekKind reports an invalid kind on an error; ReadValue then says which.
	for dec.PeekKind() != ']' {
		entry, err := dec.ReadValue()
		if err != nil {
			return nil, cmp.Or(readError(err), errNotArray)
		}
		if len(args) == len(params) {
			return nil, fmt.Errorf("more than %d arguments", len(params))
		}
		// The parameter type decides how the entry is read, not the JSON
		// shape: numbers travel as strings.
		arg, err := render.DecodeValue(entry, params[len(args)])
		if err != nil {
			return nil, fmt.Errorf("argument %d: %w", len(args)+1, err)
		}
		args = append(args, arg)
	}
	if _, err := dec.ReadToken(); err != nil { // the closing bracket
		return nil, cmp.Or(readError(err), errNotArray)
	}
	if len(args) != len(params) {
		return nil, fmt.Errorf("%d arguments, want %d", len(args), len(params))
	}
	return args, nil
}

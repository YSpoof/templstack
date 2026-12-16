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
	p := lookupProc(name)
	if p == nil || !servedHere(r.Context(), procEndpoint.key, name) {
		http.NotFound(rw, r)
		return
	}
	serveChecked(rw, r, protection, procEndpoint, name, func(body io.Reader) (http.HandlerFunc, error) {
		args, riders, err := decodeCall(body, p.params, p.refreshes())
		return func(rw http.ResponseWriter, r *http.Request) { runCall(rw, r, p, name, args, riders) }, err
	})
}

// runCall runs the procedure p, called name, with args, read from the
// request the middleware handed on, and answers; with the render of each
// of riders whose shard the procedure refreshed (renderInline), the answer
// is {"result": RESULT, "shards": ENTRIES}.
func runCall(rw http.ResponseWriter, r *http.Request, p *proc, name string, args []reflect.Value, riders []rider) {
	flashAsEvent(r)
	cx := &Cx{ctx: r.Context(), request: r}
	body, err := callResult(cx, p, args)
	if status, ok := errors.AsType[failStatus](err); ok {
		answerFailure(rw, int(status))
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
	if entries := renderInline(r, cx, riders, procEndpoint, name); entries != nil {
		writeEnvelope(rw, shardsAnswer{Result: body, Shards: entries})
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
	// The result travels as [TYPE, value]; a string that is not valid UTF-8
	// fails here.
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
	return p.fn.Call(append([]reflect.Value{reflect.ValueOf(cx)}, args...))[0], nil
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
// parameter, or, for a procedure that declares the shards declared, the
// object {"args": ARRAY, "shards": RIDERS} (readRiders). It reads as it
// goes and stops after the first entry too many, so a long body is refused
// without being held in memory.
func decodeCall(body io.Reader, params []reflect.Type, declared []string) ([]reflect.Value, []rider, error) {
	dec := jsontext.NewDecoder(body)
	tok, err := dec.ReadToken()
	var args []reflect.Value
	var riders []rider
	switch {
	case err != nil:
		return nil, nil, cmp.Or(readError(err), errNotArray)
	case tok.Kind() == '[':
		args, err = readCallArgs(dec, params)
	case tok.Kind() == '{' && declared != nil:
		args, riders, err = readCallObject(dec, params, declared)
	default:
		return nil, nil, errNotArray
	}
	if err == nil {
		err = bodyEnd(dec)
	}
	if err != nil {
		return nil, nil, err
	}
	return args, riders, nil
}

// bodyEnd checks that nothing follows the value of a body that dec read.
func bodyEnd(dec *jsontext.Decoder) error {
	if _, err := dec.ReadToken(); err != io.EOF {
		return cmp.Or(readError(err), errors.New("data after the body"))
	}
	return nil
}

// readCallObject reads the members of {"args": ARRAY, "shards": RIDERS},
// in any order, both required, after its opening brace.
func readCallObject(dec *jsontext.Decoder, params []reflect.Type, declared []string) (args []reflect.Value, riders []rider, err error) {
	read := map[string]bool{}
	for dec.PeekKind() != '}' {
		tok, err := dec.ReadToken()
		if err != nil {
			return nil, nil, err
		}
		key := tok.String() // tok is valid until the next read only
		switch key {
		case "args":
			if err = expect(dec, '[', "an array of arguments"); err == nil {
				args, err = readCallArgs(dec, params)
			}
		case "shards":
			riders, err = readRiders(dec, declared)
		default:
			err = fmt.Errorf("unknown member %.40q", key)
		}
		if err != nil {
			return nil, nil, err
		}
		read[key] = true
	}
	if _, err := dec.ReadToken(); err != nil { // the closing brace
		return nil, nil, err
	}
	if len(read) != 2 {
		return nil, nil, errors.New(`the body needs "args" and "shards"`)
	}
	return args, riders, nil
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

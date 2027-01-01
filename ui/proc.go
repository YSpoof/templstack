package ui

import (
	"context"
	"fmt"
	"reflect"
	"regexp"
	"sync"

	"github.com/yspoof/templstack/internal/render"
)

// Value constrains the types of procedure arguments and results: the types
// that can travel between browser and server, which are bool, int, float64,
// string, named types of those, and structs and slices built from them. A
// type constraint cannot say that, so any type compiles, and NewProc0 to
// NewProc3 panic on a type outside the vocabulary.
type Value interface{ any }

// Proc0 is a procedure without arguments: a function on the server that an
// event handler calls with Call.
type Proc0[R Value] struct{ name string }

// Proc1 is a procedure with one argument.
type Proc1[A, R Value] struct{ name string }

// Proc2 is a procedure with two arguments.
type Proc2[A, B, R Value] struct{ name string }

// Proc3 is a procedure with three arguments.
type Proc3[A, B, C, R Value] struct{ name string }

// NewProc0 creates the procedure name from fn. Names are unique in a
// program; a second procedure with the same name panics. Declare procedures
// as package-level variables, so they exist before the first request.
//
// Arguments arrive from the browser and are user input: fn has to validate
// them and check that the caller may do what it asks.
//
// opts are at most one CallPolicy, which says what the browser does with a
// call made while one is under way (without it calls overlap), and
// Refreshes, the shards and resources whose new content the answer may
// carry.
func NewProc0[R Value](name string, fn func(cx *Cx) R, opts ...ProcOption) Proc0[R] {
	registerProc(name, fn, opts)
	return Proc0[R]{name: name}
}

// NewProc1 creates the procedure name from fn. See NewProc0.
func NewProc1[A, R Value](name string, fn func(cx *Cx, a A) R, opts ...ProcOption) Proc1[A, R] {
	registerProc(name, fn, opts)
	return Proc1[A, R]{name: name}
}

// NewProc2 creates the procedure name from fn. See NewProc0.
func NewProc2[A, B, R Value](name string, fn func(cx *Cx, a A, b B) R, opts ...ProcOption) Proc2[A, B, R] {
	registerProc(name, fn, opts)
	return Proc2[A, B, R]{name: name}
}

// NewProc3 creates the procedure name from fn. See NewProc0.
func NewProc3[A, B, C, R Value](name string, fn func(cx *Cx, a A, b B, c C) R, opts ...ProcOption) Proc3[A, B, C, R] {
	registerProc(name, fn, opts)
	return Proc3[A, B, C, R]{name: name}
}

// Call runs the procedure on the server and returns its result. It exists
// for event handlers, which run in the browser; on the server it panics.
func (p Proc0[R]) Call() R { panic(notInBrowser(p.name)) }

// Call runs the procedure on the server and returns its result. See
// Proc0.Call.
func (p Proc1[A, R]) Call(a A) R { panic(notInBrowser(p.name)) }

// Call runs the procedure on the server and returns its result. See
// Proc0.Call.
func (p Proc2[A, B, R]) Call(a A, b B) R { panic(notInBrowser(p.name)) }

// Call runs the procedure on the server and returns its result. See
// Proc0.Call.
func (p Proc3[A, B, C, R]) Call(a A, b B, c C) R { panic(notInBrowser(p.name)) }

func notInBrowser(name string) string {
	return "templstack: procedure " + name + " was called on the server; Call works only in an event handler in the browser"
}

func init() {
	render.ProcOf = func(c any) (string, bool) {
		p, ok := c.(procCapture)
		if !ok {
			return "", false
		}
		return p.procName(), true
	}
}

// procCapture is implemented by every procedure value, so that the payload
// writer recognizes a procedure among the captures whatever its type
// parameters.
type procCapture interface {
	procName() string
}

func (p Proc0[R]) procName() string          { return p.name }
func (p Proc1[A, R]) procName() string       { return p.name }
func (p Proc2[A, B, R]) procName() string    { return p.name }
func (p Proc3[A, B, C, R]) procName() string { return p.name }

// proc is a registered procedure.
type proc struct {
	fn reflect.Value
	// params are the types of the arguments after the *Cx, read once here
	// so that each call decodes its arguments without inspecting fn again.
	params []reflect.Type
	// policy is what the browser does with overlapping calls; the payload
	// carries it.
	policy CallPolicy
	// refreshes returns the shards and resources the procedure declares
	// (Refreshes); a stream declares none.
	refreshes func() declared
	// limit is the browser's time limit of a call in milliseconds
	// (TimeLimit), -1 for none, 0 for the default; the payload carries it.
	limit int64
	// stream is set for a stream (stream.go), resource for a resource
	// (resource.go): procedures, streams and resources share the table, so
	// a name is unique across the three.
	stream   *streamSpec
	resource bool
	// live marks a resource made with Live; audience is the function of
	// its Audience, nil for none.
	live     bool
	audience func(ctx context.Context) string
}

// procs is the program-wide table of procedures, streams and resources,
// filled from package initialization and read by their endpoints.
var procs struct {
	sync.RWMutex
	byName map[string]*proc
}

// namePattern is the form of the name of a procedure, a stream, a resource
// or a shard. It keeps names safe in a URL path, in a JSON string and in a
// shard's comment without any escaping.
var namePattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]*$`)

// namedFunc returns fn, the function of the procedure, stream, resource or
// shard (kind) name, and panics when the name is not of the form or the
// function is nil.
func namedFunc(kind, name string, fn any) reflect.Value {
	if !namePattern.MatchString(name) {
		panic(fmt.Sprintf("ui: %s name %q is invalid: it must match %s", kind, name, namePattern))
	}
	v := reflect.ValueOf(fn)
	if v.IsNil() {
		panic(fmt.Sprintf("ui: %s %q has a nil function", kind, name))
	}
	return v
}

// checkProcType panics when t, the type of what, cannot travel between
// browser and server, so the mistake shows when the program starts rather
// than at the first call. kind is "procedure", "stream" or "resource".
func checkProcType(kind, name, what string, t reflect.Type) {
	if _, err := render.Descriptor(t); err != nil {
		panic(fmt.Sprintf("ui: %s %q: %s has type %s, which cannot travel between browser and server: %v", kind, name, what, t, err))
	}
}

// checkedParams returns the types of the arguments of fn, the function of
// the procedure or resource (kind) name, after its *Cx, read once so that
// each call decodes its arguments without inspecting fn again, and panics
// when an argument or the result cannot travel (checkProcType).
func checkedParams(kind, name string, fn reflect.Value) []reflect.Type {
	params := make([]reflect.Type, fn.Type().NumIn()-1)
	for i := range params {
		params[i] = fn.Type().In(i + 1)
		checkProcType(kind, name, fmt.Sprintf("argument %d", i+1), params[i])
	}
	checkProcType(kind, name, "the result", fn.Type().Out(0))
	return params
}

// registerProc records fn under name for the call endpoint, with its
// options.
func registerProc(name string, fn any, opts []ProcOption) {
	v := namedFunc("procedure", name, fn)
	var policies []CallPolicy
	var refreshOpts []RefreshOption
	var limits []LimitOption
	for _, o := range opts {
		switch o := o.(type) {
		case CallPolicy:
			policies = append(policies, o)
		case RefreshOption:
			refreshOpts = append(refreshOpts, o)
		case LimitOption:
			limits = append(limits, o)
		}
	}
	pol := onePolicy(name, policies)
	refreshes := declaredItems("procedure", name, refreshOpts)
	limit := limitMillis("procedure", name, limits)
	params := checkedParams("procedure", name, v)
	addProc(procEndpoint.key, name, &proc{fn: v, params: params, policy: pol, refreshes: refreshes, limit: limit})
}

// addProc records p, a procedure, a stream or a resource (kind: the key of
// its endpoint), under name.
func addProc(kind, name string, p *proc) {
	procs.Lock()
	defer procs.Unlock()
	if _, ok := procs.byName[name]; ok {
		// Two procedures with one name would make one handler call the
		// other's function.
		panic(fmt.Sprintf("ui: %s %q is created twice; procedure, stream and resource names are unique in a program", kind, name))
	}
	if procs.byName == nil {
		procs.byName = map[string]*proc{}
	}
	procs.byName[name] = p
	// The middleware of the creating code's packages guards it.
	attribute(kind, name)
}

// lookupProc returns the procedure name, or nil when there is none (a
// stream or a resource is none).
func lookupProc(name string) *proc {
	if p := lookupEntry(name); p != nil && p.stream == nil && !p.resource {
		return p
	}
	return nil
}

// lookupEntry returns the procedure, stream or resource name, or nil.
func lookupEntry(name string) *proc {
	procs.RLock()
	defer procs.RUnlock()
	return procs.byName[name]
}

// Pending reports whether a call of the procedure is under way. The browser
// gives it its meaning; on the server it is always false.
func (p Proc0[R]) Pending() bool { return false }

// Failed returns the error message of the last failed call, or the empty
// string; "visitor changed" says that the page is of another visitor than
// the one signed in (docs/visitorcheck.md). The browser gives it its meaning; on the server it is always
// empty.
func (p Proc0[R]) Failed() string { return "" }

// Pending reports whether a call is under way. See Proc0.Pending.
func (p Proc1[A, R]) Pending() bool { return false }

// Failed returns the message of the last failed call. See Proc0.Failed.
func (p Proc1[A, R]) Failed() string { return "" }

// Pending reports whether a call is under way. See Proc0.Pending.
func (p Proc2[A, B, R]) Pending() bool { return false }

// Failed returns the message of the last failed call. See Proc0.Failed.
func (p Proc2[A, B, R]) Failed() string { return "" }

// Pending reports whether a call is under way. See Proc0.Pending.
func (p Proc3[A, B, C, R]) Pending() bool { return false }

// Failed returns the message of the last failed call. See Proc0.Failed.
func (p Proc3[A, B, C, R]) Failed() string { return "" }

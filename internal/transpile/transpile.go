// Package transpile translates type-checked Go of a template to JavaScript:
// a reactive expression or a handler (Expr, Handler), the statements and
// range operands a template writes at its own level (Statements, Range) and
// a function given as a value (FuncValue).
package transpile

import (
	"errors"
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"strconv"
	"strings"
	"unicode/utf8"
)

// JS is a translated expression.
type JS struct {
	// Source is one JavaScript arrow function. Its parameters are the
	// captures, and it returns the value of the Go expression. It refers to
	// the browser helper module through the name `$`.
	Source string
	// Captures are the variables the expression uses but does not declare,
	// in parameter order, which is the order of first use. For a field
	// path captured on its own, such as r.ID of a struct r read only
	// through its fields (path.go), it is the selected field: two paths may
	// share one.
	Captures []*types.Var
	// CaptureExprs is parallel to Captures: the Go expression that passes
	// each capture's value, as written in the expression. A variable of
	// another package is qualified (procpkg.Double), so it resolves in the
	// same file and does not meet a variable of the same name. Callers must
	// emit CaptureExprs, never Captures[i].Name().
	CaptureExprs []string
	// Codes has one letter per capture, saying how its value travels to
	// the browser: s for a signal, i for int, f for float64, t for string,
	// b for bool, p for a procedure, r for an element reference, h for a
	// shard, F for a form, q for a resource, c for a struct or slice, o
	// for an optional value (captureCode). Under BrowserLocals, also n for
	// a value that does not travel (an integer of another type than int,
	// or a struct or slice holding one) and x for a function value.
	Codes string
	// FloatProducts are the multiplications of floating-point values in
	// the expression that are not constant, inner ones before outer ones.
	// Go may fuse such a product with a following addition into one
	// operation, which rounds once; JavaScript never does, so the last bit
	// could differ. A caller that evaluates the Go expression wraps each
	// product in a conversion to its own type, which the Go specification
	// defines as preventing fusion.
	FloatProducts []*ast.BinaryExpr
	// Types is parallel to Captures: the full type of each capture, which
	// the wire format needs for a struct or slice. Named types are written
	// as their underlying type:
	//
	//	type   = "i" | "f" | "t" | "b"           int, float64, string, bool
	//	       | "[" type "]"                     slice
	//	       | "{" [ field { "," field } ] "}"  struct, in field order
	//	       | "?" type                         optional bool, int, float64 or string
	//	       | "s" type                         signal holding type
	//	       | "p"                              procedure
	//	       | "r"                              element reference
	//	       | "h"                              shard
	//	       | "F"                              form
	//	       | "q"                              resource
	//	field  = name ":" type
	//
	// For example "[i]", "{Name:t,Tags:[t]}", "?t" and "s[{X:f,Y:f}]". Under
	// BrowserLocals a capture of code n or x has the type "n" or "x", which
	// is no part of the wire format.
	Types []string
	// Reactive reports whether the value can change in the browser: the
	// expression reads a signal, a derived value, a resource's Get, or a
	// procedure's Pending or Failed. A caller renders a value that is not
	// reactive once, without a binding.
	Reactive bool
	// PreventsDefault reports whether the handler calls the PreventDefault
	// of its event: its listener must not be passive.
	PreventsDefault bool
	// LateWrites are the Set calls on signals captured from outside the
	// root literal that run after it first waited for a procedure call, a
	// stream, ui.CopyText or a resource read (prevent.go). The generator
	// warns when such a signal is a row's state.
	LateWrites []LateWrite
	// Out, from Statements only, are the template locals the statements
	// declare at their top level or assign, in the order of the array
	// the source returns: the order of first appearance.
	Out []*types.Var
}

// LateWrite is a Set at Pos of the captured Signal after a wait.
type LateWrite struct {
	Pos    token.Pos
	Signal *types.Var
}

// Error is one construct that cannot be translated.
type Error struct {
	// Pos is the position of the rejected node, or, for a node in the body
	// of a called function, of the call in the expression that leads there,
	// or of the name given as the handler (Handler).
	Pos token.Pos
	// At is the position of the rejected node in the body of a called
	// function, which may be in another file, or the assignment or & that
	// keeps a function variable from being shared; it is invalid otherwise.
	At token.Pos
	// Msg names the rejected construct.
	Msg string
}

func (e *Error) Error() string { return e.Msg }

// Expr translates one expression of a type-checked package. files is the
// package's syntax, where the bodies of the functions the expression calls
// are found, and fset holds their positions. On failure it returns a zero JS
// and every *Error found, joined with errors.Join.
func Expr(fset *token.FileSet, info *types.Info, files []*ast.File, expr ast.Expr, options ...Option) (JS, error) {
	if info == nil || expr == nil {
		return noInfo("an expression")
	}
	return translate(func(whole map[*types.Var]bool) (*translator, string) {
		t := newTranslator(fset, info, files, expr, whole, options)
		body := t.expr(expr)
		t.checkOrder(expr)
		return t, body
	})
}

// noInfo is the failure of an entry that got no type information for what.
func noInfo(what string) (JS, error) {
	return JS{}, errors.Join(&Error{Msg: what + " without type information" + notSupported})
}

// translate runs one translation, run, and runs it again when it captured
// a struct variable both whole and through field paths: the second run
// captures each such variable whole only (path.go).
func translate(run func(whole map[*types.Var]bool) (*translator, string)) (JS, error) {
	t, body := run(nil)
	if whole := t.usedWhole(); whole != nil {
		t, body = run(whole)
	}
	return t.finish(body)
}

func newTranslator(fset *token.FileSet, info *types.Info, files []*ast.File, root ast.Expr, whole map[*types.Var]bool, options []Option) *translator {
	t := &translator{
		info:  info,
		fset:  fset,
		files: files,
		names: map[types.Object]string{},
		used:  map[string]bool{},
		root:  root,
		whole: whole,
	}
	if root != nil {
		t.start, t.end = root.Pos(), root.End()
	}
	for _, o := range options {
		o(t)
	}
	return t
}

// finish returns the translation of the root, whose body is body, or every
// error found.
func (t *translator) finish(body string) (JS, error) {
	if t.reactive {
		t.errs = append(t.errs, t.ofTarget...)
	}
	if len(t.errs) > 0 {
		return JS{}, errors.Join(t.errs...)
	}
	switch {
	case t.statements:
		body = "{ " + strings.Join(append(t.defs, body), " ") + " }"
	case len(t.defs) > 0:
		body = "{ " + strings.Join(t.defs, " ") + " return " + body + "; }"
	}
	codes := make([]byte, len(t.captures))
	descriptors := make([]string, len(t.captures))
	for i, v := range t.captures {
		codes[i], descriptors[i] = captureCode(v.Type()), Descriptor(v.Type())
		switch {
		case !t.browserLocals:
		case isFunc(v.Type()):
			codes[i], descriptors[i] = 'x', "x"
		case holdsSized(v.Type()):
			codes[i], descriptors[i] = 'n', "n"
		}
	}
	return JS{
		Source:          "(" + strings.Join(t.params, ", ") + ") => " + body,
		Captures:        t.captures,
		CaptureExprs:    t.captureExprs,
		Codes:           string(codes),
		FloatProducts:   t.products,
		Types:           descriptors,
		Reactive:        t.reactive,
		PreventsDefault: t.prevents,
		LateWrites:      t.lateWrites,
		Out:             t.out,
	}, nil
}

const notSupported = " is not supported in a reactive expression"

// An Option changes how Expr and the other entries translate.
type Option func(*translator)

// ValueHandler marks the expression, a function literal, as the handler of
// on.Flash or on.Failure, whose one parameter is the framework's value: it
// counts as a handler (Reset and Cancel of a form), though its signature
// alone cannot say so, and refuses rx.Dispatch, having no element.
var ValueHandler Option = func(t *translator) { t.valueHandler = true }

// BrowserLocals tells the translator that the caller binds every capture
// to a JavaScript value of its own, a local of the browser's render (the
// builder of a view), so no capture crosses the wire. A capture may then
// also be a value only translated code holds: an integer of another type
// than int, a struct or slice holding one (code n), or a function value
// (code x, funcvalue.go). Without it such a capture is refused, since the
// wire format carries neither.
var BrowserLocals Option = func(t *translator) { t.browserLocals = true }

// KeptIfReactive tells the translator that the caller keeps the JavaScript
// of a Reactive expression only: any other is rendered once, by the server,
// and may read a constant of the build target (targetconst.go).
var KeptIfReactive Option = func(t *translator) { t.keptIfReactive = true }

// Hoisted tells the translator that each call of calls stands for its
// variable, which the caller declared before the expression: a page signal
// written where it is used, which a page's view declares as
// {{ x := Query(ctx, …) }} declares it. The call is then a capture.
func Hoisted(calls map[*ast.CallExpr]*types.Var) Option {
	return func(t *translator) { t.hoisted = calls }
}

// translator holds the state of one translation. Partial output is discarded
// as soon as one error is recorded, so emitting code never checks for errors.
type translator struct {
	info          *types.Info
	files         []*ast.File
	start, end    token.Pos // source range of the whole expression
	captures      []*types.Var
	captureExprs  []string
	params        []string            // the JavaScript name of each capture
	paths         map[pathKey]string  // the JavaScript name of each field path captured
	whole         map[*types.Var]bool // the struct variables captured whole, not by field paths (path.go)
	names         map[types.Object]string
	used          map[string]bool
	errs          []error
	literals      int // function literals around the node being translated
	root          ast.Expr
	async         bool // the root literal waits (prevent.go waits)
	products      []*ast.BinaryExpr
	reactive      bool                         // the expression reads state the browser can change
	event         string                       // the handler's event parameter, for rx.Dispatch
	run           bool                         // the root literal takes the run: an optimistic value, a timer, ui.CopyText, a resource fetch, a dispatch outside a handler
	prevents      bool                         // the root literal calls the PreventDefault of its event
	lateWrites    []LateWrite                  // Set calls after the root literal waited
	valueHandler  bool                         // the root literal is the handler of on.Flash or on.Failure (ValueHandler)
	browserLocals bool                         // captures are the caller's browser values (BrowserLocals)
	hoisted       map[*ast.CallExpr]*types.Var // calls the caller declared as variables (Hoisted)
	funcValue     bool                         // the root is a function value (FuncValue): it captures values only
	sites         map[*ast.CallExpr]int        // the number of each call of ui.After (device.go)
	fset          *token.FileSet
	// Called functions (funcs.go).
	decls   map[*types.Func]funcDecl                               // every function declaration of the package, built on first use
	sources func(*types.Package) (*types.Info, []*ast.File, error) // Sources
	foreign map[string]*foreignPackage                             // what sources gave, by package path (foreign.go)
	chain   []*types.Func                                          // the functions whose bodies are being translated, outermost first
	callPos token.Pos                                              // the call in the root expression that leads to the body
	defs    []string                                               // a definition per function reached, in the order they are reached
	defined map[*types.Func]bool
	panics  map[*types.Func]bool     // whether each function can panic (order.go)
	wrapped map[*ast.BinaryExpr]bool // float products that stand in a conversion
	// Slices (slices.go).
	sinks     map[*ast.CallExpr]sink // the calls that are the whole value of an assignment or a return
	freshVars map[*types.Var]bool    // whether each local variable only holds fresh slices
	results   []types.Type           // the result type of each function around the node, innermost last; nil for none
	// Template-level statements (statements.go).
	statements bool                     // the root is a statement list (Statements)
	owns       func(*types.Var) bool    // the template's locals declared before the list
	writes     map[*types.Var]token.Pos // the first write of each owned local
	out        []*types.Var
	sharedState
	targetState
}

func (t *translator) reject(pos token.Pos, construct string) {
	t.fail(pos, construct+notSupported)
}

// fail records an error at pos. In the body of a called function, package
// or shared, the error stands at the use in the expression that leads
// there, names the innermost function, and keeps pos as At.
func (t *translator) fail(pos token.Pos, msg string) {
	e := &Error{Pos: pos, Msg: msg}
	if name := t.bodyName(); name != "" {
		e.Pos, e.At, e.Msg = t.callPos, pos, "in "+name+": "+msg
	}
	t.errs = append(t.errs, e)
}

func (t *translator) typeOf(e ast.Expr) types.Type { return t.info.Types[e].Type }

// rootLit is the root when it is a function literal, or nil: a handler, a
// trigger, or the function of an Effect or of a derived value.
func (t *translator) rootLit() *ast.FuncLit {
	lit, _ := ast.Unparen(t.root).(*ast.FuncLit)
	return lit
}

// handlerRoot reports a root that is a function literal without a result:
// a handler, a trigger or an Effect function, the roots that may act on
// the page and use a shared function.
func (t *translator) handlerRoot() bool {
	lit := t.rootLit()
	return lit != nil && t.typeOf(lit).(*types.Signature).Results().Len() == 0
}

// inside reports whether obj is declared within the expression. Everything
// declared outside reaches the browser as a parameter.
func (t *translator) inside(obj types.Object) bool {
	return obj.Pos() >= t.start && obj.Pos() < t.end
}

// name gives each Go object its own JavaScript identifier, so Go scoping
// never has to be reproduced: `x := x + 1` reads the outer x in Go, while
// `let x = x + 1` would fail in JavaScript.
func (t *translator) name(obj types.Object) string { return t.nameAs(obj, obj.Name()) }

// nameAs gives obj the identifier fresh makes of goName, the same one each
// time: every name of the output, of a variable or of a called function
// (funcName), is given here.
func (t *translator) nameAs(obj types.Object, goName string) string {
	if n, ok := t.names[obj]; ok {
		return n
	}
	n := t.fresh(goName)
	t.names[obj] = n
	return n
}

// fresh returns an identifier not used before in this expression. `$`
// cannot occur in a Go name, so a suffixed name never meets a user name.
func (t *translator) fresh(goName string) string {
	base := ascii(goName)
	n := base
	if reserved[n] {
		n += "$"
	}
	for i := 1; t.used[n]; i++ {
		n = base + "$" + strconv.Itoa(i)
	}
	t.used[n] = true
	return n
}

// ascii writes every non-ASCII rune as `$` and its hexadecimal code point.
// Go accepts some letters as identifier characters that JavaScript does not,
// such as U+2E2F, which is a letter but also Pattern_Syntax.
func ascii(name string) string {
	var b strings.Builder
	for _, r := range name {
		if r < utf8.RuneSelf {
			b.WriteRune(r)
		} else {
			fmt.Fprintf(&b, "$%x", r)
		}
	}
	return b.String()
}

// reserved holds the words a strict-mode JavaScript module does not accept
// as a variable name.
var reserved = map[string]bool{}

func init() {
	for w := range strings.FieldsSeq(`await break case catch class const continue
		debugger default delete do else enum eval export extends false finally for
		function if implements import in instanceof interface let new null package
		private protected public return static super switch this throw true try
		typeof var void while with yield arguments`) {
		reserved[w] = true
	}
}

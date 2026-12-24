package templgen

import (
	"go/ast"
	"go/token"
	"go/types"
	"slices"
	"strings"

	"github.com/a-h/templ/parser/v2"

	"github.com/yspoof/templstack/internal/transpile"
)

// What an expression of a template reads (implicit.go): whether it follows
// state in the browser, and the reads that render once on the server.

// reactive reports whether e is a reactive expression, and where in
// e.Value it is: it translates, reads a signal and has a text form that
// fmt prints too. An expression that reads a signal but does not translate
// is reported, because its author meant it to update; any other expression
// is left to templ. Only an expression that reads state may call functions
// of other packages: one that reads none, or only a shard's arguments, is
// rendered by the server as before they could be called, and no package is
// read again for it.
func (p *implicitPass) reactive(e parser.Expression) (start, end int, ok bool) {
	expr, start, end := p.goExpr(e)
	if expr == nil {
		return 0, 0, false
	}
	var options []transpile.Option
	reads := p.readsState(expr)
	if reads {
		options = append(options, transpile.Sources(p.f.sources))
	}
	js, err := transpile.Expr(p.fset, p.info, p.files, expr, options...)
	if err != nil {
		if reads {
			translationErrors(err, expr.Pos(), p.errorAt, p.where)
		} else if name := p.sharedReading(expr); name != "" {
			p.warn(e, rendersOnce+"; it calls "+name+", a shared handler function, which a reactive text cannot call; call a package function with the values instead")
		}
		return 0, 0, false
	}
	if !js.Reactive {
		return 0, 0, false
	}
	t := p.info.Types[expr].Type
	switch {
	case t != nil && (types.Implements(t, stringer) || types.Implements(t, errorType)):
		p.warn(e, rendersOnce+"; its type "+types.TypeString(t, nil)+" has a String or Error method, whose text templ prints but the browser cannot compute")
		return 0, 0, false
	case !isScalar(t):
		p.errorAt(expr.Pos(), "this expression reads state, but its type "+types.TypeString(t, nil)+" has no text form")
		return 0, 0, false
	}
	p.readAgain(expr, nil)
	return start, end, true
}

// sharedReading returns the name of the first shared handler function expr
// calls whose body reads state, or "".
func (p *implicitPass) sharedReading(expr ast.Expr) string {
	name := ""
	ast.Inspect(expr, func(n ast.Node) bool {
		if c, ok := n.(*ast.CallExpr); ok && name == "" {
			if id, ok := ast.Unparen(c.Fun).(*ast.Ident); ok {
				if lit := transpile.SharedLiteral(p.info, p.files, id); lit != nil && p.readsState(lit) {
					name = id.Name
				}
			}
		}
		return name == ""
	})
	return name
}

// stringer and errorType are fmt.Stringer and error, whose method fmt
// prints instead of the value.
var (
	stringer = types.NewInterfaceType([]*types.Func{
		types.NewFunc(token.NoPos, nil, "String", types.NewSignatureType(nil, nil, nil, nil, types.NewTuple(types.NewParam(token.NoPos, nil, "", types.Typ[types.String])), false)),
	}, nil).Complete()
	errorType = types.Universe.Lookup("error").Type().Underlying().(*types.Interface)
)

// formReads names the reads of a form's state that follow a submission in
// place in the browser, with what a component given the value misses.
var formReads = map[string]struct{ given, later string }{
	"Error":   {"the text", "error"},
	"Pending": {"the flag", "pending state"},
	"Failed":  {"the text", "failure"},
}

// componentArgs warns for each argument of a component call in e that is a
// plain value computed from a read of a form (Error, Pending, Failed): the
// component renders the value once on the server, so the browser cannot
// update it after a submission in place. The form itself as an argument,
// and a read inside a function literal (a handler), are fine, and so are
// the arguments of a marker (@Text, @Effect), which the rewrite turns into
// reactive expressions. Calls nested in the arguments, such as a component
// given to another, are checked too. The uses of traced signals in the call
// are recorded (renderkeys.go uses).
func (p *implicitPass) componentArgs(e parser.Expression) {
	expr, start, _ := p.goExpr(e)
	if expr == nil {
		return
	}
	p.uses(expr) // the render keys' analysis (renderkeys.go)
	ast.Inspect(expr, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.FuncLit:
			return false
		case *ast.CallExpr:
			_, marker := markers[rxCall(p.info, n)]
			if !marker && isNamed(p.info.TypeOf(n), templPath, "Component") {
				for _, arg := range n.Args {
					offset := start + p.tf.Offset(arg.Pos()) - p.tf.Offset(expr.Pos())
					p.formArg(e, offset, arg)
					p.resourceArg(e, offset, arg)
				}
			}
		}
		return true
	})
}

// formArg warns at arg, which stands at offset in the value of e, when it
// is a plain value that contains a read of a form.
func (p *implicitPass) formArg(e parser.Expression, offset int, arg ast.Expr) {
	if t, ok := p.info.TypeOf(arg).Underlying().(*types.Basic); !ok || t.Info()&(types.IsString|types.IsBoolean|types.IsNumeric) == 0 {
		return
	}
	read := firstCall(arg, func(call *ast.CallExpr) bool { return p.formRead(call) != "" })
	if read == nil {
		return
	}
	clause, said := p.readOnce(arg.Pos(), noSubmitInPlace)
	if !said {
		return
	}
	r := formReads[p.formRead(read)]
	p.warn(p.argAt(e, offset), types.ExprString(read)+" is read once here: a component given "+r.given+" does not show a later "+r.later+" of a form submitted in place; pass the form (templ Field[T any](f ui.Form[T], ...)) and read it in the component"+clause)
}

// argAt returns an expression that stands at offset in the value of e, for
// a warning there.
func (p *implicitPass) argAt(e parser.Expression, offset int) parser.Expression {
	line, col := e.Range.From.Line, e.Range.From.Col+uint32(offset)
	if before := e.Value[:offset]; strings.Contains(before, "\n") {
		line += uint32(strings.Count(before, "\n"))
		col = uint32(len(before) - strings.LastIndex(before, "\n") - 1)
	}
	return parser.Expression{Range: parser.Range{From: parser.Position{Line: line, Col: col}}}
}

// formRead returns the name of the state read of a form that call is, or "".
func (p *implicitPass) formRead(call *ast.CallExpr) string {
	sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if !ok {
		return ""
	}
	s := p.info.Selections[sel]
	if s == nil || s.Kind() != types.MethodVal || !isNamed(s.Recv(), uiPath, "Form") {
		return ""
	}
	if _, ok := formReads[s.Obj().Name()]; !ok {
		return ""
	}
	return s.Obj().Name()
}

// goExpr returns the generated Go expression that templ copied from e, and
// where it stands in e.Value, which may hold spaces and comments around it;
// or nil when there is not exactly one.
func (p *implicitPass) goExpr(e parser.Expression) (expr ast.Expr, start, end int) {
	return findExpr(p.f, p.ast, p.tf, e)
}

// target returns the position in the generated Go where templ wrote e.
func (p *implicitPass) target(e parser.Expression) (token.Pos, bool) {
	return templTarget(p.f, p.tf, e)
}

// readsState reports whether expr reads state the browser can change and
// the server does not render again: inside a shard, state that comes from
// its arguments is current after every render of the shard.
func (p *implicitPass) readsState(expr ast.Node) bool {
	found := false
	ast.Inspect(expr, func(n ast.Node) bool {
		found = found || p.isLocalState(n)
		return !found
	})
	return found
}

// isLocalState reports state that n reads which is not an argument of the
// shard the pass is in, if any.
func (p *implicitPass) isLocalState(n ast.Node) bool {
	return p.isState(n) && !(p.shard != nil && p.shard.argument(p, n))
}

// isState reports state the browser can change, by the translator's rule
// for JS.Reactive: an expression of type signal or derived value, whatever
// expression it is (a variable, a call, an element of a slice), the
// Pending or Failed of a procedure, a shard or a form, a form's Error, or
// a resource's Get, Pending or Failed. It decides by the types, so it also
// holds in expressions that do not translate, which are then reported
// instead of staying constant silently.
func (p *implicitPass) isState(n ast.Node) bool {
	switch n := n.(type) {
	case *ast.Ident: // the type checker records identifiers apart
		v, ok := p.info.Uses[n].(*types.Var)
		return ok && isNamed(v.Type(), rxPath, "Signal", "Computed")
	case *ast.SelectorExpr:
		if tv, ok := p.info.Types[n]; ok && tv.IsValue() && isNamed(tv.Type, rxPath, "Signal", "Computed") {
			return true
		}
		s := p.info.Selections[n]
		if s == nil || s.Kind() != types.MethodVal {
			return false
		}
		switch s.Obj().Name() {
		case "Pending", "Failed":
			return isNamed(s.Recv(), uiPath, "Proc0", "Proc1", "Proc2", "Proc3", "Shard0", "Shard1", "Shard2", "Shard3", "Form") || transpile.IsResource(s.Recv())
		case "Get":
			return transpile.IsResource(s.Recv())
		case "Error":
			return isNamed(s.Recv(), uiPath, "Form")
		}
		return false
	case ast.Expr:
		tv, ok := p.info.Types[n]
		return ok && tv.IsValue() && isNamed(tv.Type, rxPath, "Signal", "Computed")
	}
	return false
}

// uiPath is the package of procedures and shards.
const uiPath = "github.com/yspoof/templstack/ui"

// isNamed reports whether t is one of the named types of package path.
func isNamed(t types.Type, path string, names ...string) bool {
	if ptr, ok := types.Unalias(t).(*types.Pointer); ok {
		t = ptr.Elem()
	}
	named, ok := types.Unalias(t).(*types.Named)
	if !ok {
		return false
	}
	obj := named.Origin().Obj()
	return obj.Pkg() != nil && obj.Pkg().Path() == path && slices.Contains(names, obj.Name())
}

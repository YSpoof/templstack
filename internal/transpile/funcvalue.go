package transpile

import (
	"go/ast"
	"go/token"
	"go/types"
	"strings"
)

// Function values: a parameter of a function type, of a component the
// browser renders or of a called function, takes a function of the module
// named by itself (pageLink, links.Page), a function literal, or a function
// value the code around holds: a parameter of the function, or of the
// template under BrowserLocals, passed on. The value is the translated
// function: a definition and its name, or an arrow function over its
// captures. It is pure by the rules of a called function: a literal
// captures only values, never a handle, and no value is a handler, so none
// navigates, dispatches, calls a procedure or acts on an element.
//
// A named function given as a value reaches no function that takes a
// function (reachesFuncParam): the recursion rule (pkgCall) sees calls,
// not values, so a function that passed itself on through a value could
// recurse unseen, and the browser's stack is much smaller than Go's. A
// literal cannot name itself, and a function it calls is on the chain, so
// a literal needs no such rule.

// FuncValue translates expr, a value of a function type given to a
// component the browser renders: a function of the module named by itself,
// a function literal, or, under BrowserLocals, a parameter of a function
// type of the template around it, passed on. Source returns the function,
// as Expr returns a value:
//
//	(base) => (page) => { return (base + $.itoa(page)); }
//	() => { const pageLink = (page) => { ... }; return pageLink; }
//
// On failure it returns a zero JS and every *Error found, joined with
// errors.Join.
func FuncValue(fset *token.FileSet, info *types.Info, files []*ast.File, expr ast.Expr, options ...Option) (JS, error) {
	if info == nil || expr == nil {
		return noInfo("a function value")
	}
	return translate(func(whole map[*types.Var]bool) (*translator, string) {
		// No root: the value is no handler, so what only a handler may do
		// is refused as outside one.
		t := newTranslator(fset, info, files, nil, whole, options)
		t.start, t.end, t.funcValue = expr.Pos(), expr.End(), true
		if typ := t.typeOf(expr); typ == nil || !isFunc(typ) {
			t.fail(expr.Pos(), "an expression given as a function value that is no function"+notSupported)
			return t, ""
		}
		body := t.funcArg(expr)
		t.checkOrder(expr)
		return t, body
	})
}

// funcArg translates e, given where a function value is expected: an
// argument of a parameter of a function type, or the whole of FuncValue.
func (t *translator) funcArg(e ast.Expr) string {
	// An untyped nil has no signature: it falls through to the refusal.
	if typ := t.typeOf(e); typ != nil && isFunc(typ) && !t.valueSignature(e.Pos(), typ.Underlying().(*types.Signature)) {
		return ""
	}
	switch x := ast.Unparen(e).(type) {
	case *ast.FuncLit:
		return t.expr(x)
	case *ast.Ident, *ast.SelectorExpr:
		if js, ok := t.namedFuncValue(e); ok {
			return js
		}
		if js, ok := t.heldFuncValue(e); ok {
			return js
		}
	}
	t.fail(e.Pos(), "the function value "+types.ExprString(e)+notSupported+
		"; give a function of this module by its name, or a function literal")
	return ""
}

// valueSignature checks the signature of a function value: its parameters
// and its result are values, at most one result, no variadic parameter.
func (t *translator) valueSignature(pos token.Pos, sig *types.Signature) bool {
	ok := !sig.Variadic() && sig.Results().Len() <= 1
	for _, tuple := range []*types.Tuple{sig.Params(), sig.Results()} {
		for v := range tuple.Variables() {
			ok = ok && kindOf(v.Type()).value()
		}
	}
	if !ok {
		t.fail(pos, "a function value of type "+typeName(sig)+notSupported+
			": its parameters and its one result must be values, as func(page int) string")
	}
	return ok
}

// namedFuncValue translates e when it names a function: one of the
// module, of this package or another, is defined once as a call defines
// it; a method or a function of elsewhere is refused.
func (t *translator) namedFuncValue(e ast.Expr) (string, bool) {
	fn, ok := t.callee(ast.Unparen(e)).(*types.Func)
	if !ok {
		return "", false
	}
	if fn.Signature().Recv() != nil {
		t.fail(e.Pos(), "the method "+types.ExprString(e)+" as a value"+notSupported+
			"; write a function literal that calls it")
		return "", true
	}
	d, ok := t.declOf(fn)
	switch {
	case !ok:
		t.fail(e.Pos(), "the function "+types.ExprString(e)+" as a value"+notSupported+
			": only functions of this module translate; write a function literal")
		return "", true
	case d.err != nil:
		t.fail(e.Pos(), "using "+t.goName(fn)+", whose package does not type-check: "+d.err.Error())
		return "", true
	}
	c := &ast.CallExpr{Fun: e, Lparen: e.End(), Rparen: e.End()}
	if !t.callable(c, d.fn, d) {
		return "", true
	}
	if t.reachesFuncParam(d, map[*types.Func]bool{}) {
		t.fail(e.Pos(), "the function "+t.goName(d.fn)+" as a value, which calls a function taking a function,"+notSupported+
			": the browser could recurse through it; give a function literal")
		return "", true
	}
	t.define(c, d)
	return t.funcName(d.fn), true
}

// heldFuncValue translates e when it names a function value the code
// holds: a parameter or local of the function being translated, or, under
// BrowserLocals, a parameter of the template, captured.
func (t *translator) heldFuncValue(e ast.Expr) (string, bool) {
	id, ok := ast.Unparen(e).(*ast.Ident)
	if !ok {
		return "", false
	}
	v, ok := t.info.Uses[id].(*types.Var)
	switch {
	case !ok || v.IsField():
		return "", false
	case t.inside(v):
		return t.name(v), true
	case t.browserLocals && v.Kind() == types.ParamVar:
		return t.addCapture(id.Pos(), v, id.Name), true
	}
	return "", false
}

// funcParamCall translates a call of a parameter of a function type of
// the template, captured under BrowserLocals, or returns false.
func (t *translator) funcParamCall(c *ast.CallExpr, id *ast.Ident, v *types.Var) (string, bool) {
	if !t.browserLocals || v.Kind() != types.ParamVar || t.inside(v) {
		return "", false
	}
	sig := v.Type().Underlying().(*types.Signature)
	if !t.valueSignature(c.Pos(), sig) {
		return "", true
	}
	return t.addCapture(id.Pos(), v, id.Name) + "(" + t.callArgsOf(sig, c) + ")", true
}

// reachesFuncParam reports whether the body of d, or of a function it
// calls, calls a function that takes a function. seen ends the walk at
// functions already visited.
func (t *translator) reachesFuncParam(d funcDecl, seen map[*types.Func]bool) bool {
	if seen[d.fn] || d.decl == nil || d.decl.Body == nil {
		return false
	}
	seen[d.fn] = true
	defer t.enter(d)()
	found := false
	ast.Inspect(d.decl.Body, func(n ast.Node) bool {
		c, ok := n.(*ast.CallExpr)
		if !ok || found {
			return !found
		}
		fn, ok := t.callee(ast.Unparen(c.Fun)).(*types.Func)
		if !ok {
			return true
		}
		for v := range fn.Signature().Params().Variables() {
			found = found || isFunc(v.Type())
		}
		if callee, ok := t.declOf(fn); ok && !found {
			found = t.reachesFuncParam(callee, seen)
		}
		return !found
	})
	return found
}

// callArgsOf translates the arguments of the call c of a function of
// signature sig: a function value by funcArg, an untyped nil as an empty
// slice. The arguments of a variadic parameter become one array, an empty
// one for none, as Go passes them as one slice, nil for none, which
// behaves as an empty one; a slice given with ... is passed as it is.
func (t *translator) callArgsOf(sig *types.Signature, c *ast.CallExpr) string {
	n, list := sig.Params().Len(), c.Args
	spread := sig.Variadic() && !c.Ellipsis.IsValid()
	var rest []string
	if spread {
		list = c.Args[:n-1]
		for _, arg := range c.Args[n-1:] {
			rest = append(rest, t.valueAs(arg, elem(sig.Params().At(n-1).Type())))
		}
	}
	js := make([]string, len(list))
	for i, arg := range list {
		want := sig.Params().At(i).Type()
		if isFunc(want) {
			js[i] = t.funcArg(arg)
			continue
		}
		js[i] = t.valueAs(arg, want)
	}
	if spread {
		js = append(js, "["+strings.Join(rest, ", ")+"]")
	}
	return strings.Join(js, ", ")
}

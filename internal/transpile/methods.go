package transpile

import (
	"go/ast"
	"go/types"
)

// Methods: a method with a value receiver, declared in the expression's
// package or in a package Sources gives, is a function whose first
// parameter is the receiver (funcs.go): the same rules, naming, sharing and
// rejections. The receiver is a copy, as any parameter: a write to one of
// its fields rebinds the method's own variable (fieldAssign). A pointer
// receiver could change its caller's value and is refused; so is a call
// through a pointer or an embedded pointer, which values in the browser
// never hold, and through an interface, whose method is chosen at run time.

// recvNamed returns the named type the method fn is declared on, or nil
// for a function.
func recvNamed(fn *types.Func) *types.Named {
	recv := fn.Signature().Recv()
	if recv == nil {
		return nil
	}
	typ := types.Unalias(recv.Type())
	if p, ok := typ.(*types.Pointer); ok {
		typ = types.Unalias(p.Elem())
	}
	n, _ := typ.(*types.Named)
	return n
}

// declKey names fn within its package: its name, or, for a method, its
// type's name and its name, as Order.Total.
func declKey(fn *types.Func) string {
	if n := recvNamed(fn); n != nil {
		return n.Obj().Name() + "." + fn.Name()
	}
	return fn.Name()
}

// what names fn in messages: "function lineTotal" or "method Order.Total".
func (t *translator) what(fn *types.Func) string {
	if fn.Signature().Recv() != nil {
		return "method " + t.goName(fn)
	}
	return "function " + t.goName(fn)
}

func isPointer(t types.Type) bool {
	_, ok := t.Underlying().(*types.Pointer)
	return ok
}

// viaInterface rejects a call of a method of an interface, which is chosen
// at run time. It reports whether it rejected.
func (t *translator) viaInterface(c *ast.CallExpr, fn *types.Func) bool {
	recv := fn.Signature().Recv()
	if recv == nil || !types.IsInterface(recv.Type()) {
		return false
	}
	t.fail(c.Pos(), "calling "+types.ExprString(c.Fun)+" through an interface, whose method is chosen at run time,"+
		notSupported+"; call it on a value of its concrete type")
	return true
}

// receiver translates the receiver a method call passes first: x of
// x.M(...), or the embedded field of x that declares a promoted method. It
// returns "" for a call of a function or of a method expression, T.M(x),
// whose receiver is its first argument, and false when it rejected.
func (t *translator) receiver(c *ast.CallExpr) (string, bool) {
	sel, ok := ast.Unparen(c.Fun).(*ast.SelectorExpr)
	if !ok {
		return "", true
	}
	s := t.info.Selections[sel]
	if s == nil {
		return "", true // pkg.F
	}
	call, typ := types.ExprString(c.Fun), s.Recv()
	if isPointer(typ) {
		t.fail(c.Pos(), "calling "+call+" through a pointer"+notSupported+"; pass the value")
		return "", false
	}
	if s.Kind() != types.MethodVal {
		return "", true
	}
	var embedded []*types.Var
	for _, i := range s.Index()[:len(s.Index())-1] {
		f := typ.Underlying().(*types.Struct).Field(i)
		switch {
		case isPointer(f.Type()):
			t.reject(c.Pos(), "calling "+call+", promoted through the embedded pointer *"+f.Name()+",")
			return "", false
		case !f.Exported():
			t.reject(c.Pos(), "calling "+call+", promoted from the unexported embedded field "+f.Name()+",")
			return "", false
		}
		embedded = append(embedded, f)
		typ = f.Type()
	}
	if len(embedded) == 0 {
		return t.expr(sel.X), true
	}
	return t.promoted(sel.X, embedded), true
}

// promoted reads the field that embedded selects in x, the receiver of a
// promoted method. A struct with an embedded field is no value
// (blockingField), so x is a variable declared outside the expression or a
// field path of one, and the field is captured as a path of its own, as
// x.Money, under the rule of every capture (carries); expr rejects any
// other x.
func (t *translator) promoted(x ast.Expr, embedded []*types.Var) string {
	var p *fieldPath
	switch e := ast.Unparen(x).(type) {
	case *ast.Ident:
		if v, ok := t.info.Uses[e].(*types.Var); ok && !v.IsField() && !t.inside(v) {
			p = &fieldPath{key: pathKey{root: v}, name: e.Name}
		}
	case *ast.SelectorExpr:
		var ok bool
		if p, ok = t.path(e); ok && p == nil {
			return "" // path rejected it
		}
	}
	if p == nil {
		js := t.expr(x)
		for _, f := range embedded {
			js += prop(f.Name())
		}
		return js
	}
	for _, f := range embedded {
		p.key.fields += "." + f.Name()
		p.name += "." + f.Name()
		p.field = f
	}
	if typ := p.field.Type(); !t.carries(typ) {
		// As a field path read as a value (pathRead): the wire has no
		// form for it.
		t.rejectType(x.Pos(), "capturing "+p.name+" of type ", typ)
		return ""
	}
	return t.capturePath(x.Pos(), p)
}

// callArgs writes the arguments of c, a call of a translated function (a
// package function or method, a shared function, a literal called in place
// or a function variable), after recv when it is not "".
func (t *translator) callArgs(recv string, c *ast.CallExpr) string {
	args := t.callArgsOf(t.typeOf(c.Fun).Underlying().(*types.Signature), c)
	switch {
	case recv == "":
		return args
	case args == "":
		return recv
	}
	return recv + ", " + args
}

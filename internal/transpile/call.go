package transpile

import (
	"go/ast"
	"go/token"
	"go/types"
	"strings"
)

func (t *translator) call(c *ast.CallExpr) string {
	fun := ast.Unparen(c.Fun)
	if t.info.Types[c.Fun].IsType() {
		return t.conversion(c)
	}
	obj := t.callee(fun)
	if b, ok := obj.(*types.Builtin); ok {
		return t.builtin(c, b)
	}
	if js, ok := t.collectionCall(c, obj); ok {
		return js
	}
	if js, ok := t.navCall(c, obj); ok {
		return js
	}
	if js, ok := t.dispatchCall(c, obj); ok {
		return js
	}
	if js, ok := t.deviceCall(c, obj); ok {
		return js
	}
	if t.elementByIDCall(c) {
		return ""
	}
	if isProcConstructor(obj) {
		t.reject(c.Pos(), "creating a procedure")
		return ""
	}
	if js, ok := t.resourceCall(c, obj); ok {
		return js
	}
	if fn, ok := obj.(*types.Func); ok && inPackage(fn, rxPath, "If") && kindOf(t.typeOf(c)) != unsupported {
		return "$.cond(" + t.args(c.Args) + ")"
	}
	if fn, ok := obj.(*types.Func); ok && inPackage(fn, rxPath, "Format") {
		return t.format(c)
	}
	if sel, ok := fun.(*ast.SelectorExpr); ok {
		if js, ok := t.refCall(c, sel); ok {
			return js
		}
		if t.isSetOptimistic(sel) {
			return t.setOptimistic(c, sel)
		}
		if method := t.signalMethod(sel); method != "" {
			t.reactive = t.reactive || method == "get"
			if method == "set" {
				t.lateWrite(c, sel)
			}
			return t.expr(sel.X) + "." + method + "(" + t.args(c.Args) + ")"
		}
		if t.method(sel, isEvent) == "PreventDefault" {
			return t.preventDefault(c, sel)
		}
		if m := t.method(sel, isEvent); m == "TargetMatches" || m == "TargetData" {
			return t.targetRead(c, sel, m)
		}
		if method := t.eventMethod(sel); method != "" {
			return t.eventReceiver(sel.X) + "." + method + "()"
		}
		if t.isProcCall(sel) {
			return t.procCall(c, sel)
		}
		if t.method(sel, isProc) == "Each" {
			return t.streamEach(c, sel)
		}
		if t.isShardRefresh(sel) {
			return t.shardRefresh(c, sel)
		}
		if js, ok := t.procState(sel); ok {
			t.reactive = true
			return js
		}
		if js, ok := t.formCall(c, sel); ok {
			return js
		}
	}
	switch f := fun.(type) {
	case *ast.FuncLit:
		return "(" + t.funcLit(f) + ")(" + t.args(c.Args) + ")"
	case *ast.Ident:
		if v, ok := t.info.Uses[f].(*types.Var); ok && isFunc(v.Type()) && !t.inside(v) && t.current() == nil {
			return t.sharedCall(c, f, v)
		}
		if v, ok := t.info.Uses[f].(*types.Var); ok && kindOf(v.Type()) == funcKind {
			return t.ident(f) + "(" + t.args(c.Args) + ")"
		}
	}
	if js, ok := t.stdCall(c, obj); ok {
		return js
	}
	if js, ok := t.pkgCall(c, obj); ok {
		return js
	}
	t.reject(c.Pos(), "calling "+types.ExprString(c.Fun))
	return ""
}

// callee is the object a call names, seen through an explicit
// instantiation such as rx.If[int].
func (t *translator) callee(fun ast.Expr) types.Object {
	switch f := fun.(type) {
	case *ast.IndexExpr:
		fun = f.X
	case *ast.IndexListExpr:
		fun = f.X
	}
	switch f := fun.(type) {
	case *ast.Ident:
		return t.info.Uses[f]
	case *ast.SelectorExpr:
		return t.info.Uses[f.Sel]
	}
	return nil
}

func (t *translator) args(list []ast.Expr) string {
	js := make([]string, len(list))
	for i, arg := range list {
		js[i] = t.expr(arg)
	}
	return strings.Join(js, ", ")
}

func (t *translator) builtin(c *ast.CallExpr, b *types.Builtin) string {
	if b.Name() != "len" || len(c.Args) != 1 {
		t.reject(c.Pos(), "calling "+b.Name())
		return ""
	}
	arg := c.Args[0]
	switch kindOf(t.typeOf(arg)) {
	case stringKind:
		return "$.len(" + t.expr(arg) + ")"
	case sliceKind:
		return "$.length(" + t.expr(arg) + ")"
	}
	t.reject(c.Pos(), "len of "+typeName(t.typeOf(arg)))
	return ""
}

// conversion accepts float64(int) and conversions that keep the
// representation. int(float64) is rejected because Go's result for values
// out of range depends on the processor.
func (t *translator) conversion(c *ast.CallExpr) string {
	to := t.typeOf(c.Fun)
	if len(c.Args) != 1 {
		t.reject(c.Pos(), "conversion to "+typeName(to))
		return ""
	}
	arg := c.Args[0]
	from := t.typeOf(arg)
	if b, ok := ast.Unparen(arg).(*ast.BinaryExpr); ok && b.Op == token.MUL && kindOf(to) == floatKind {
		// A conversion keeps Go from fusing the product (funcs.go).
		if t.wrapped == nil {
			t.wrapped = map[*ast.BinaryExpr]bool{}
		}
		t.wrapped[b] = true
	}
	switch kt, kf := kindOf(to), kindOf(from); {
	case kt == floatKind && kf == intKind:
		return "$.float(" + t.expr(arg) + ")"
	case kt.scalar() && kt == kf:
		return t.expr(arg)
	case kt.value() && types.Identical(to.Underlying(), from.Underlying()):
		// Values are immutable, so the converted value can share the
		// object.
		return t.expr(arg)
	}
	t.reject(c.Pos(), "conversion from "+typeName(from)+" to "+typeName(to))
	return ""
}

// method returns the name of the method sel selects on a receiver whose
// type satisfies is, or "" for any other selector.
func (t *translator) method(sel *ast.SelectorExpr, is func(types.Type) bool) string {
	s := t.info.Selections[sel]
	if s == nil || s.Kind() != types.MethodVal || !is(s.Recv()) {
		return ""
	}
	return s.Obj().Name()
}

// signalMethod returns the JavaScript name of a Get or Set call on a
// rx.Signal, or "" for any other selector.
func (t *translator) signalMethod(sel *ast.SelectorExpr) string {
	switch t.method(sel, func(recv types.Type) bool { return kindOf(recv) == signalKind }) {
	case "Get":
		return "get"
	case "Set":
		return "set"
	}
	return ""
}

// eventMethods are the methods of an rx.Event that read its view, with
// their JavaScript names (browser/handlers.js, eventView).
var eventMethods = map[string]string{
	"Value": "value", "Checked": "checked", "Key": "key", "Detail": "detail", "Open": "open",
	"ScrollLeft": "scrollLeft", "ScrollTop": "scrollTop", "ScrollWidth": "scrollWidth", "ScrollHeight": "scrollHeight",
	"ClientWidth": "clientWidth", "ClientHeight": "clientHeight",
	"ClientX": "clientX", "ClientY": "clientY", "PageX": "pageX", "PageY": "pageY",
	"PointerType": "pointerType", "Button": "button", "Buttons": "buttons",
}

// eventMethod returns the JavaScript name of a call of one of eventMethods
// on an rx.Event, or "" for any other selector.
func (t *translator) eventMethod(sel *ast.SelectorExpr) string {
	return eventMethods[t.method(sel, isEvent)]
}

// eventReceiver names the event parameter of the root literal, the only
// event the translator accepts. Anything else goes through expr, which
// rejects it.
func (t *translator) eventReceiver(x ast.Expr) string {
	if id, ok := ast.Unparen(x).(*ast.Ident); ok {
		if v, ok := t.info.Uses[id].(*types.Var); ok && t.inside(v) {
			return t.name(v)
		}
	}
	return t.expr(x)
}

// funcLit also bounds the call depth by the source size: a nested literal
// cannot take or return a function, so no literal can be composed with
// itself (`wrap(wrap(f))`) to double the depth of every later call.
func (t *translator) funcLit(f *ast.FuncLit) string {
	sig := t.typeOf(f).(*types.Signature)
	nested := t.literals > 0
	events := 0
	for v := range sig.Params().Variables() {
		switch {
		case isEvent(v.Type()) && ast.Expr(f) != ast.Unparen(t.root):
			t.reject(varPos(v, f), "Event parameter of a nested function literal")
		case isEvent(v.Type()) && events > 0:
			t.reject(varPos(v, f), "a second Event parameter")
		case isEvent(v.Type()):
			events++
		case kindOf(v.Type()) == unsupported:
			t.rejectType(varPos(v, f), "parameter of type ", v.Type())
		case nested && isFunc(v.Type()):
			t.reject(varPos(v, f), "function-typed parameter of a nested function literal")
		}
	}
	if sig.Variadic() {
		// A call would pass the extra arguments as a slice, which the
		// JavaScript function would not build.
		t.reject(f.Type.Params.Pos(), "variadic function literal")
	}
	results := f.Type.Results
	switch {
	case sig.Results().Len() > 1:
		t.reject(results.Pos(), "function with multiple results")
	case sig.Results().Len() == 1 && len(results.List[0].Names) > 0:
		// A bare return would have to return the named variable.
		t.reject(results.Pos(), "named result")
	case sig.Results().Len() == 1 && kindOf(sig.Results().At(0).Type()) == unsupported:
		t.rejectType(results.Pos(), "result of type ", sig.Results().At(0).Type())
	case sig.Results().Len() == 1 && nested && isFunc(sig.Results().At(0).Type()):
		t.reject(results.Pos(), "function-typed result of a nested function literal")
	}

	var params []string
	for _, field := range f.Type.Params.List {
		if len(field.Names) == 0 {
			params = append(params, t.fresh("_"))
		}
		for _, id := range field.Names {
			params = append(params, t.declare(id))
		}
		if !nested && isEvent(t.typeOf(field.Type)) {
			t.event = params[len(params)-1] // rx.Dispatch reads it
		}
	}
	t.literals++
	body := t.block(f.Body.List)
	t.literals--
	if !nested {
		body = t.withShared(body)
	}
	if !nested && len(params) == 0 && (t.event != "" || t.run && t.isHandler(f)) {
		// rx.Dispatch needs the event view, which the runtime passes to
		// every handler, before the run.
		params = []string{t.eventParam()}
	}
	if !nested && t.run {
		// The runtime passes the run after the literal's arguments.
		params = append(params, runParam)
	}
	async := ""
	if t.async && t.literals == 0 {
		// Only the root literal can hold a procedure call.
		async = "async "
	}
	return async + "(" + strings.Join(params, ", ") + ") => " + body
}

// declare names the variable a defining identifier introduces. Every blank
// identifier gets a name of its own: JavaScript forbids duplicate
// parameters.
func (t *translator) declare(id *ast.Ident) string {
	obj := t.info.Defs[id]
	if id.Name == "_" || obj == nil {
		return t.fresh("_")
	}
	return t.name(obj)
}

func varPos(v *types.Var, f *ast.FuncLit) token.Pos {
	if v.Pos().IsValid() {
		return v.Pos()
	}
	return f.Pos()
}

// format translates rx.Format, the text form of a scalar, to $.text, which
// the coherence harness compares with rx.Format for every boundary value of
// each type. Format accepts more types than the vocabulary has; the argument
// must be one of the vocabulary's scalars.
func (t *translator) format(c *ast.CallExpr) string {
	if len(c.Args) != 1 {
		t.reject(c.Pos(), "calling Format without exactly one argument")
		return ""
	}
	if !kindOf(t.typeOf(c.Args[0])).scalar() {
		t.fail(c.Pos(), "calling Format on "+typeName(t.typeOf(c.Args[0]))+notSupported+convertClause(t.typeOf(c.Args[0])))
		return ""
	}
	return "$.text(" + t.expr(c.Args[0]) + ")"
}

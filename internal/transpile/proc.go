package transpile

import (
	"go/ast"
	"go/types"
	"strings"
)

// procTypes are the procedure types of package ui, one per argument count.
// The stream types are procedures here too: a capture p, Pending and
// Failed; their Each is in stream.go.
var procTypes = []string{"Proc0", "Proc1", "Proc2", "Proc3", "Stream0", "Stream1", "Stream2", "Stream3"}

func isProc(t types.Type) bool { return isNamed(t, uiPath, procTypes...) }

// shardTypes are the shard types of package ui, one per argument count.
var shardTypes = []string{"Shard0", "Shard1", "Shard2", "Shard3"}

func isShard(t types.Type) bool { return isNamed(t, uiPath, shardTypes...) }

// hasState reports a type whose Pending and Failed read state of the
// browser: a procedure, a shard, a form or a resource.
func hasState(t types.Type) bool { return isProc(t) || isShard(t) || isForm(t) || IsResource(t) }

// isProcConstructor reports ui.NewProc0 to ui.NewProc3 and ui.NewStream0 to
// ui.NewStream3. A procedure or stream must be registered on the server
// before any request, so an expression cannot make one.
func isProcConstructor(obj types.Object) bool {
	fn, ok := obj.(*types.Func)
	return ok && fn.Pkg() != nil && fn.Pkg().Path() == uiPath && (strings.HasPrefix(fn.Name(), "NewProc") || strings.HasPrefix(fn.Name(), "NewStream"))
}

// isProcCall reports a Call on a procedure.
func (t *translator) isProcCall(sel *ast.SelectorExpr) bool {
	return t.method(sel, isProc) == "Call"
}

// procState translates p.Pending() and p.Failed() of a procedure, a shard,
// a form or a resource (hasState), or returns false for any other selector.
// They read the state of its calls or requests in the browser, so they are
// allowed in any expression, are not awaited and order like a signal's Get.
func (t *translator) procState(sel *ast.SelectorExpr) (string, bool) {
	switch t.method(sel, hasState) {
	case "Pending":
		return t.procReceiver(sel.X) + ".pending()", true
	case "Failed":
		return t.procReceiver(sel.X) + ".failed()", true
	}
	return "", false
}

// procCall translates p.Call(args). The browser waits for the server, so
// the call becomes an await and the root literal an async function. A
// nested literal may not call a procedure: it would have to become async
// too, and so would everything that calls it.
func (t *translator) procCall(c *ast.CallExpr, sel *ast.SelectorExpr) string {
	if !t.procRoot(c) {
		return ""
	}
	t.async = true
	return "(await " + t.procReceiver(sel.X) + ".call(" + t.callArgs("", c) + "))"
}

// procRoot reports whether c, a procedure's Call or a stream's Each, which
// the browser awaits, stands in the root literal's own body, or rejects it.
func (t *translator) procRoot(c *ast.CallExpr) bool {
	switch {
	case t.rootLit() == nil:
		t.reject(c.Pos(), "calling a procedure outside a handler")
	case t.literals > 1:
		t.reject(c.Pos(), "calling a procedure in a nested function literal")
	default:
		return true
	}
	return false
}

// procReceiver captures the handle a method call goes to, a procedure, a
// shard, a form, a resource or an element reference: a variable declared
// outside the expression, in this package or, written pkg.Name, in
// another, or a field path of one (path.go). Anything else goes through
// expr, which rejects it.
func (t *translator) procReceiver(x ast.Expr) string {
	var id *ast.Ident
	x = ast.Unparen(x)
	switch x := x.(type) {
	case *ast.Ident:
		id = x
	case *ast.SelectorExpr:
		if p, ok := t.path(x); ok {
			if p == nil {
				return ""
			}
			return t.capturePath(x.Pos(), p)
		}
		if pkg, ok := x.X.(*ast.Ident); ok {
			if _, ok := t.info.Uses[pkg].(*types.PkgName); ok {
				id = x.Sel
			}
		}
	}
	if id != nil {
		if v, ok := t.info.Uses[id].(*types.Var); ok && !t.inside(v) {
			return t.addCapture(x.Pos(), v, types.ExprString(x))
		}
	}
	return t.expr(x)
}

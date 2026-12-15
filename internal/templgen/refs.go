package templgen

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"slices"

	"github.com/yspoof/templstack/internal/transpile"
)

// refAttrs checks every Attr call of an rx.ElementRef: it is spread directly
// on an element, one ref is spread on one element, and not inside a loop
// that does not declare the ref, where every item would spread it again.
func (r *rewriter) refAttrs() {
	placed := map[types.Object]bool{}
	var loops []ast.Node
	ast.Inspect(r.ast, func(n ast.Node) bool {
		switch n.(type) {
		case *ast.ForStmt, *ast.RangeStmt:
			loops = append(loops, n)
		}
		return true
	})
	ast.Inspect(r.ast, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
		if !ok || sel.Sel.Name != "Attr" {
			return true
		}
		s := r.pkg.Info.Selections[sel]
		if s == nil || s.Kind() != types.MethodVal || !isRxNamed(s.Recv(), "ElementRef") || rxCall(r.pkg.Info, sel.X) == "ElementByID" {
			return true
		}
		if !r.placed(call) {
			r.errorAt(call.Pos(), "the Attr of an element reference can only be spread directly into an element, as <input { field.Attr()... }/>"+forwarded)
			return true
		}
		r.besideSpread(call, types.ExprString(sel.X))
		if id, ok := ast.Unparen(sel.X).(*ast.Ident); ok {
			obj := r.pkg.Info.Uses[id]
			if loop := outerLoop(loops, call, obj); loop != nil {
				r.errorAt(call.Pos(), "ref "+id.Name+" is declared outside this loop, so every item would spread it on another element; "+
					"declare the ref inside the loop, {{ "+id.Name+" := Ref(ctx) }}, one per item")
			} else if placed[obj] {
				r.errorAt(call.Pos(), "ref "+id.Name+" is already on an element; a ref names one element, so create one per element")
			}
			placed[obj] = true
		}
		return true
	})
	r.elementsByID()
}

// besideSpread warns when the Attr call of the ref named name is spread on
// an element next to a spread that may carry a ref of its own: HTML keeps
// the first data-ts-ref, so one of the two would do nothing. Join sees both
// refs.
func (r *rewriter) besideSpread(call *ast.CallExpr, name string) {
	el, at := r.spread(call), r.source(call.Pos())
	if el == nil || !slices.ContainsFunc(el.spreads, func(p position) bool { return p != at && r.mayCarryRef(p) }) {
		return
	}
	r.warnAt(call.Pos(), "<"+el.name+"> spreads ref "+name+" and another value that may carry a ref, and HTML keeps only the first data-ts-ref: "+
		"a ref in that value would be dropped; write { Join("+name+".Attr(), attrs)... } with that value as attrs, which fails the render when both carry one")
}

// mayCarryRef reports whether the spread at p may carry a ref: it is not a
// call whose result the generator knows, a marker (rx's forms, on's
// handlers and triggers), a form's Attrs or a templ.Attributes literal. A
// parameter, a variable, the application's call and another ref's Attr
// may.
func (r *rewriter) mayCarryRef(p position) bool {
	if r.markers[p] {
		return false
	}
	switch e := ast.Unparen(r.spreadExpr(p)).(type) {
	case *ast.CompositeLit:
		return !isNamed(r.pkg.Info.TypeOf(e), templPath, "Attributes")
	case *ast.CallExpr:
		sel, ok := ast.Unparen(e.Fun).(*ast.SelectorExpr)
		s := r.pkg.Info.Selections[sel]
		return !ok || s == nil || s.Kind() != types.MethodVal || sel.Sel.Name != "Attrs" || !isNamed(s.Recv(), uiPath, "Form")
	}
	return true
}

// spreadExpr returns the Go expression of the spread at template position
// p, the outermost expression that starts there, or nil.
func (r *rewriter) spreadExpr(p position) ast.Expr {
	var found ast.Expr
	ast.Inspect(r.ast, func(n ast.Node) bool {
		if e, ok := n.(ast.Expr); ok && found == nil && r.source(e.Pos()) == p {
			found = e
		}
		return found == nil
	})
	return found
}

// elementsByID checks the calls of rx.ElementByID in the template's Go code:
// there it acts on nothing, and its result cannot travel to a handler. The
// translation checks those in handlers, effect functions and shared handler
// functions, so marker calls and the template's function literals are
// skipped.
func (r *rewriter) elementsByID() {
	ast.Inspect(r.ast, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.FuncLit:
			// The author's, not one of templ's around the template's code.
			_, written := r.f.sourcePosition(r.pkg.Fset.Position(n.Pos()))
			return !written
		case *ast.CallExpr:
			if id, _, _ := callee(r.f.src, r.tf, n.Fun); id != nil {
				if _, ok := r.marker(id); ok {
					return false
				}
			}
			sel, ok := ast.Unparen(n.Fun).(*ast.SelectorExpr)
			byID := ok && rxCall(r.pkg.Info, sel.X) == "ElementByID"
			switch {
			case byID && sel.Sel.Name == "Attr":
				id := "..."
				if v := r.pkg.Info.Types[ast.Unparen(sel.X).(*ast.CallExpr).Args[0]].Value; v != nil && v.Kind() == constant.String {
					id = constant.StringVal(v)
				}
				r.errorAt(n.Pos(), transpile.ElementByIDAttr(id))
				return false
			case byID:
				r.errorAt(n.Pos(), transpile.ActingOutsideHandler+": call ElementByID in a handler or an effect function")
				return false
			case rxCall(r.pkg.Info, n) == "ElementByID":
				r.errorAt(n.Pos(), transpile.ElementByIDValue)
				return false
			}
		}
		return true
	})
}

// isRxNamed reports whether t is the named type name of package rx.
func isRxNamed(t types.Type, name string) bool {
	named, ok := types.Unalias(t).(*types.Named)
	return ok && named.Obj().Pkg() != nil && named.Obj().Pkg().Path() == rxPath && named.Obj().Name() == name
}

// outerLoop returns a loop of loops that holds call but not the declaration
// of obj, or nil.
func outerLoop(loops []ast.Node, call *ast.CallExpr, obj types.Object) ast.Node {
	for _, loop := range loops {
		holds := func(p token.Pos) bool { return loop.Pos() <= p && p < loop.End() }
		if obj != nil && holds(call.Pos()) && !holds(obj.Pos()) {
			return loop
		}
	}
	return nil
}

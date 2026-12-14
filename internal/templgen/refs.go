package templgen

import (
	"go/ast"
	"go/token"
	"go/types"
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
		if s == nil || s.Kind() != types.MethodVal || !isRxNamed(s.Recv(), "ElementRef") {
			return true
		}
		if r.spread(call) == nil {
			r.errorAt(call.Pos(), "the Attr of an element reference can only be spread directly into an element, as <input { field.Attr()... }/>")
			return true
		}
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

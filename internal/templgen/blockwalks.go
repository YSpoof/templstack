package templgen

import (
	"go/ast"
	"go/types"
	"slices"

	"github.com/a-h/templ/parser/v2"
)

// Walks over templates that answer what they hold, for the calls of a block
// (blockcalls.go): the template a name or a call refers to, and whether a
// candidate, State or an Effect stands among nodes or runs in what they are
// given, also in the components they call.

// owner returns the template of the package that name refers to and the
// rewriter of its file, or nil when name refers to no template of the
// package.
func (r *rewriter) owner(name *ast.Ident) (*rewriter, *parser.HTMLTemplate) {
	o := r.pf.owners[name.Name]
	if fn, ok := r.pkg.Info.Uses[name].(*types.Func); !ok || fn.Pkg() != r.pkg.Types || o == nil {
		return nil, nil
	}
	for _, n := range o.f.t.Nodes {
		if t, ok := n.(*parser.HTMLTemplate); ok && templateName(t) == name.Name {
			return o, t
		}
	}
	return nil, nil
}

// calledTemplate returns the template that n calls and the rewriter of its
// file, or nil for a marker or anything else.
func (r *rewriter) calledTemplate(n *parser.TemplElementExpression) (*rewriter, *parser.HTMLTemplate) {
	return r.templateOf(r.callAt(n.Expression))
}

// templateOf returns the template that call calls and the rewriter of its
// file, or nil for a marker or anything else.
func (r *rewriter) templateOf(call *ast.CallExpr) (*rewriter, *parser.HTMLTemplate) {
	if call == nil || r.nested[call] != nil {
		return nil, nil
	}
	fun, _, _ := genericFun(call.Fun)
	if id, ok := fun.(*ast.Ident); ok {
		return r.owner(id)
	}
	return nil, nil
}

// anyNode reports whether match holds for a node among nodes, of the file
// of r, or below; with follow, also in the templates of the components they
// call, each entered once. match is given the rewriter of the node's file.
func (r *rewriter) anyNode(nodes []parser.Node, follow bool, match func(r *rewriter, n parser.Node) bool) bool {
	return r.anyCalled(nodes, func(r *rewriter, n parser.Node) []*ast.CallExpr {
		if t, ok := n.(*parser.TemplElementExpression); ok && follow {
			return []*ast.CallExpr{r.callAt(t.Expression)}
		}
		return nil
	}, match)
}

// anyCalled is anyNode, also in the templates of the calls that called
// gives for each node.
func (r *rewriter) anyCalled(nodes []parser.Node, called func(r *rewriter, n parser.Node) []*ast.CallExpr, match func(r *rewriter, n parser.Node) bool) bool {
	found := false
	entered := map[*parser.HTMLTemplate]bool{}
	var walk func(r *rewriter, nodes []parser.Node)
	walk = func(r *rewriter, nodes []parser.Node) {
		for _, n := range nodes {
			if found = found || match(r, n); found {
				return
			}
			for _, call := range called(r, n) {
				if owner, h := r.templateOf(call); h != nil && !entered[h] {
					entered[h] = true
					walk(owner, h.Children)
				}
			}
			forBodies(n, nil, func(nodes []parser.Node, _ parser.Node, _ bool) { walk(r, nodes) })
		}
	}
	walk(r, nodes)
	return found
}

// hasCandidate reports whether a candidate for a block stands among nodes or
// below.
func (r *rewriter) hasCandidate(nodes []parser.Node) bool {
	return r.anyNode(nodes, false, func(r *rewriter, n parser.Node) bool { return r.f.candidates[n] != nil })
}

// declaresState reports whether {{ x := State(ctx, v) }} or {{ r :=
// Ref(ctx) }} stands among nodes or below, also in the components they
// call, of other packages too.
func (r *rewriter) declaresState(nodes []parser.Node) bool {
	return r.anyNode(nodes, true, func(r *rewriter, n parser.Node) bool {
		if call, ok := n.(*parser.TemplElementExpression); ok {
			f := r.foreignCall(call, "", false)
			return f != nil && f.state
		}
		gc, ok := n.(*parser.GoCode)
		if !ok {
			return false
		}
		a, ok := r.goStatement(gc).(*ast.AssignStmt)
		// A Ref takes an identity as State does, and follows its rules.
		return ok && len(a.Rhs) == 1 && (isStateCall(rxCall(r.pkg.Info, a.Rhs[0])) || rxCall(r.pkg.Info, a.Rhs[0]) == "Ref")
	})
}

// holdsState reports whether a State or a Ref may run among nodes or
// below: declared there (declaresState), or in what they are given
// (rendersGiven). One that holds state names its scopes (blockjs.go scope),
// as one that hides it does (hidesState).
func (r *rewriter) holdsState(nodes []parser.Node) bool {
	return r.declaresState(nodes) || r.rendersGiven(nodes)
}

// runsEffect reports whether an Effect may run among nodes or below: one
// that stands there (holdsEffect), or in what they are given (rendersGiven).
func (r *rewriter) runsEffect(nodes []parser.Node) bool {
	return r.holdsEffect(nodes) || r.rendersGiven(nodes)
}

// takesComponent reports whether the component of h has a parameter that is
// a component value, or a struct that holds one: whatever it carries, State
// or an Effect, runs where the component renders it, also through ui.NotFound,
// which rendersGiven does not follow. Its callers see the call that makes
// the value among their own (writtenCalls).
func (r *rewriter) takesComponent(h *parser.HTMLTemplate) bool {
	fd := r.templateDecl(h)
	return fd != nil && slices.ContainsFunc(paramsOf(fd), func(id *ast.Ident) bool {
		obj := r.pkg.Info.Defs[id]
		return obj != nil && (r.isComponent(obj.Type()) || r.componentStruct(obj.Type()))
	})
}

// holdsEffect reports whether an Effect stands among nodes or below, also in
// the components they call or make values of (writtenCalls), of other
// packages too (hidesState is State's).
func (r *rewriter) holdsEffect(nodes []parser.Node) bool {
	return r.anyCalled(nodes, (*rewriter).writtenCalls, func(r *rewriter, n parser.Node) bool {
		return slices.ContainsFunc(r.writtenCalls(n), func(call *ast.CallExpr) bool {
			if m := r.nested[call]; m != nil {
				return m.m.kind == effectKind
			}
			return r.foreignEffect(call)
		})
	})
}

// writtenCalls returns the calls written in n, an @ element or a {{ }}, whose
// result is a component, those among the arguments of another too: whatever
// component value n renders, or a node after it, the call that makes it is
// among them, unless the template is given it (takesComponent). A call of a
// Go helper is not: asking for its form would generate its package,
// whose templates no block renders.
func (r *rewriter) writtenCalls(n parser.Node) []*ast.CallExpr {
	var written []ast.Node
	switch n := n.(type) {
	case *parser.TemplElementExpression:
		if x := r.goExprAt(n.Expression); x != nil {
			written = append(written, x)
		}
	case *parser.GoCode:
		for _, s := range r.goStatements(n) {
			written = append(written, s)
		}
	}
	var calls []*ast.CallExpr
	for _, w := range written {
		ast.Inspect(w, func(x ast.Node) bool {
			if call, ok := x.(*ast.CallExpr); ok && r.isComponent(r.pkg.Info.TypeOf(call)) {
				calls = append(calls, call)
			}
			return true
		})
	}
	return calls
}

// rendersGiven reports whether children or a component value are rendered
// among nodes or below, also in the components they call, of other
// packages too (componentForm.given): their state is declared unseen, by
// the caller's template or the value's, whatever the caller gives.
func (r *rewriter) rendersGiven(nodes []parser.Node) bool {
	return r.anyNode(nodes, true, func(r *rewriter, n parser.Node) bool {
		switch n := n.(type) {
		case *parser.ChildrenExpression:
			return true
		case *parser.TemplElementExpression:
			if r.callAt(n.Expression) == nil {
				return true
			}
			f := r.foreignCall(n, "", false)
			return f != nil && f.given
		}
		return false
	})
}

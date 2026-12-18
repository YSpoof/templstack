package templgen

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"slices"

	"github.com/a-h/templ/parser/v2"
)

// The key of a row through a component (rowKey): the function a block
// calls with the component's arguments to key the row, before it renders
// the component, gives the key of the element the component starts with.
// The key may read the component's own locals, declared by a {{ x := EXPR
// }} at its top level before that element, whose EXPR reads only the
// component's parameters, constants and other such locals: the function
// declares them as the component's body does, then gives the key. A local
// of any other kind (one that reads state or ctx, a variable outside the
// parameters, or one assigned again) cannot be computed from the
// arguments alone and stops the key.

// stopKeyLocal is the stop of a row's key that reads a local of the
// component the generator cannot compute from its parameters.
const stopKeyLocal = "calls %s, whose row's key reads %s, a local the generator cannot express by the component's parameters: write the key from the parameter"

// keyBody builds the body of the function that gives the text of key, the
// key of the element the component h starts with: the declarations of the
// component's locals it reads (keyLocals), then the key.
func keyBody(h *parser.HTMLTemplate, key parser.Attribute) func(cb *blockBuilder) string {
	return func(cb *blockBuilder) string {
		decls, bad := cb.r.keyLocals(h, key)
		if bad != "" {
			cb.fail(key.(*parser.ExpressionAttribute).Expression.Range.From, fmt.Sprintf(stopKeyLocal, cb.component, bad))
			return "(\"\")"
		}
		if len(decls) == 0 {
			return "(" + cb.keyText(key) + ")"
		}
		for _, d := range decls {
			cb.declaration(d)
		}
		text := cb.keyText(key)
		return "{\n" + cb.out.String() + "return (" + text + ");\n}"
	}
}

// keyLocals returns the {{ }} declarations of h's locals that key reads,
// directly or through another of them, in the template's order; or the
// name of a local key reads directly that is no such declaration's.
func (r *rewriter) keyLocals(h *parser.HTMLTemplate, key parser.Attribute) ([]*parser.GoCode, string) {
	a, ok := key.(*parser.ExpressionAttribute)
	if !ok {
		return nil, ""
	}
	expr := r.goExprAt(a.Expression)
	if expr == nil {
		return nil, ""
	}
	var order []types.Object
	decls := map[types.Object]*parser.GoCode{}
	values := map[types.Object]ast.Expr{}
	for _, n := range stripEnds(h.Children) {
		gc, ok := n.(*parser.GoCode)
		if !ok {
			continue
		}
		list := r.goStatements(gc)
		if len(list) != 1 {
			continue
		}
		s, ok := list[0].(*ast.AssignStmt)
		if !ok || s.Tok != token.DEFINE || len(s.Lhs) != 1 || len(s.Rhs) != 1 {
			continue
		}
		if obj := r.pkg.Info.Defs[identOf(s.Lhs[0])]; obj != nil && !r.written()[obj] {
			order = append(order, obj)
			decls[obj], values[obj] = gc, s.Rhs[0]
		}
	}
	used := map[types.Object]bool{}
	var computable func(obj types.Object) bool
	computable = func(obj types.Object) bool {
		value, ok := values[obj]
		if !ok {
			return false
		}
		if used[obj] {
			return true
		}
		used[obj] = true
		for _, local := range localsOf(r.pkg.Info, value) {
			if !computable(local) {
				return false
			}
		}
		return true
	}
	for _, local := range localsOf(r.pkg.Info, expr) {
		if !computable(local) {
			return nil, local.Name()
		}
	}
	var out []*parser.GoCode
	for _, obj := range order {
		if used[obj] {
			out = append(out, decls[obj])
		}
	}
	return out, ""
}

// localsOf returns the local variables that e reads, each once, in order:
// not its parameters, fields or package variables, nor what e declares
// itself (a function literal's parameters and locals).
func localsOf(info *types.Info, e ast.Expr) []types.Object {
	var out []types.Object
	ast.Inspect(e, func(n ast.Node) bool {
		id, ok := n.(*ast.Ident)
		if !ok {
			return true
		}
		v, ok := info.Uses[id].(*types.Var)
		if ok && v.Kind() == types.LocalVar && (v.Pos() < e.Pos() || v.Pos() >= e.End()) && !slices.Contains(out, types.Object(v)) {
			out = append(out, v)
		}
		return true
	})
	return out
}

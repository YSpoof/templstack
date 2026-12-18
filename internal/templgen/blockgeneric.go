package templgen

import (
	"fmt"
	"go/ast"
	"go/types"
)

// Generic components in a block or a page's view (blockcalls.go), and the
// stop of a value whose text only Go writes. JavaScript
// has no types, so a generic component has one form for every type
// argument, built from its generic function. Whatever needs a value's type
// (its text, its translation, its descriptor) meets the type parameter and
// stops; a parameter of a type parameter's type is only passed on, as it
// is, to a component's argument.

// stopTypeParam is the phrase of a value whose type is a type parameter;
// %s are the expression and its type.
const stopTypeParam = "reads %s of type %s, which holds a type parameter: a generic component may only pass such values on to a component"

// typeParamStop stops the builder when expr reads a variable whose type
// holds a type parameter, and reports whether it did.
func (bb *blockBuilder) typeParamStop(expr ast.Expr) bool {
	info := bb.r.pkg.Info
	var found *ast.Ident
	ast.Inspect(expr, func(n ast.Node) bool {
		if sel, ok := n.(*ast.SelectorExpr); ok && bb.r.formStateRead(sel) {
			return false // genericforms.go
		}
		if id, ok := n.(*ast.Ident); ok && found == nil {
			if v, ok := info.Uses[id].(*types.Var); ok && holdsTypeParam(v.Type()) {
				found = id
			}
		}
		return found == nil
	})
	if found == nil {
		return false
	}
	t := info.TypeOf(found)
	bb.failGo(found.Pos(), fmt.Sprintf(typeParamPhrase(t), found.Name, types.TypeString(t, bb.r.qualifier)))
	return true
}

// passedOn returns the name of a, a parameter or a local of the component
// being built whose type holds a type parameter, passed on to a component
// as it is; false for any other argument.
func (bb *blockBuilder) passedOn(a ast.Expr) (string, bool) {
	id := identOf(a)
	v, ok := bb.r.pkg.Info.Uses[id].(*types.Var)
	if !ok || !holdsTypeParam(v.Type()) {
		return "", false
	}
	name, ok := bb.locals[v]
	if ok {
		bb.allow("generic")
	}
	return name, ok
}

// holdsTypeParam reports whether t is or holds a type parameter.
func holdsTypeParam(t types.Type) bool { return typeParamIn(t, map[types.Type]bool{}) }

// typeParamIn reports whether t is or holds a type parameter, skipping the
// types of seen.
func typeParamIn(t types.Type, seen map[types.Type]bool) bool {
	if t == nil || seen[t] {
		return false
	}
	seen[t] = true
	switch t := types.Unalias(t).(type) {
	case *types.TypeParam:
		return true
	case *types.Pointer:
		return typeParamIn(t.Elem(), seen)
	case *types.Slice:
		return typeParamIn(t.Elem(), seen)
	case *types.Array:
		return typeParamIn(t.Elem(), seen)
	case *types.Chan:
		return typeParamIn(t.Elem(), seen)
	case *types.Map:
		return typeParamIn(t.Key(), seen) || typeParamIn(t.Elem(), seen)
	case *types.Named:
		for i := range t.TypeArgs().Len() {
			if typeParamIn(t.TypeArgs().At(i), seen) {
				return true
			}
		}
	case *types.Struct:
		for i := range t.NumFields() {
			if typeParamIn(t.Field(i).Type(), seen) {
				return true
			}
		}
	case *types.Signature:
		for _, tuple := range []*types.Tuple{t.Params(), t.Results()} {
			for i := range tuple.Len() {
				if typeParamIn(tuple.At(i).Type(), seen) {
					return true
				}
			}
		}
	}
	return false
}

// formats reports whether a value of type t has a Format method as
// fmt.Formatter's, which fmt calls to write the value instead of writing its
// own text: the browser has no such method.
func formats(t types.Type) bool {
	m := types.NewMethodSet(t).Lookup(nil, "Format")
	if m == nil {
		return false
	}
	sig := m.Obj().(*types.Func).Signature()
	return sig.Params().Len() == 2 && sig.Results().Len() == 0 &&
		isNamed(sig.Params().At(0).Type(), "fmt", "State") && types.Identical(sig.Params().At(1).Type(), types.Typ[types.Int32])
}

// textStop returns the stop of { text }, written of a value of type t that
// has no text the browser writes: for a type with a String or an Error
// method, which fmt calls, the call to write instead.
func textStop(text string, t types.Type) string {
	for _, m := range []struct {
		iface *types.Interface
		name  string
	}{{errorType, "Error"}, {stringer, "String"}} {
		if types.Implements(t, m.iface) {
			return fmt.Sprintf(stopStringer, text, types.TypeString(t, nil), m.name, text, m.name)
		}
	}
	return fmt.Sprintf(stopText, text, types.TypeString(t, nil))
}

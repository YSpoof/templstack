package transpile

import (
	"go/ast"
	"go/token"
	"go/types"
	"strings"
)

// Field paths: a component that takes an options struct, such as
// o FieldOptions holding a form, a signal and a name, cannot have o captured
// as a whole, because a form or a signal is no value. A read of o.Form,
// o.Value or o.Inner.Name is then captured on its own, as a variable of the
// field's type would be. A struct that can be captured whole is captured
// whole, as before.

// fieldPath is one field path: the variable it starts from, its fields as
// ".Inner.Form", the field it selects and its text, as "o.Inner.Form".
type fieldPath struct {
	key   pathKey
	field *types.Var
	name  string
}

// pathKey identifies a field path within an expression.
type pathKey struct {
	root   *types.Var
	fields string
}

// path reports whether e is a field path: exported fields selected by value
// from a variable declared outside the expression whose type cannot be
// captured as a whole. ok with a nil path means the path goes through a
// pointer, which path rejects.
func (t *translator) path(e ast.Expr) (p *fieldPath, ok bool) {
	sel, ok := ast.Unparen(e).(*ast.SelectorExpr)
	if !ok {
		return nil, false
	}
	field := t.info.Selections[sel]
	var fields []string
	indirect := false
	for {
		s := t.info.Selections[sel]
		if s == nil || s.Kind() != types.FieldVal || !s.Obj().Exported() {
			return nil, false
		}
		indirect = indirect || s.Indirect()
		fields = append([]string{sel.Sel.Name}, fields...)
		switch x := ast.Unparen(sel.X).(type) {
		case *ast.SelectorExpr:
			if t.otherPackageRoot(x, e) {
				return nil, true
			}
			sel = x
			continue
		case *ast.Ident:
			root, ok := t.info.Uses[x].(*types.Var)
			if !ok || root.IsField() || t.inside(root) || kindOf(root.Type()) == structKind {
				return nil, false
			}
			name := x.Name + "." + strings.Join(fields, ".")
			if indirect {
				t.fail(e.Pos(), "reading "+name+" through a pointer"+notSupported+
					"; pass the struct by value, or the field itself as a parameter")
				return nil, true
			}
			return &fieldPath{pathKey{root, "." + strings.Join(fields, ".")}, field.Obj().(*types.Var), name}, true
		}
		return nil, false
	}
}

// capturePath captures a field path as a parameter of its own: once per
// expression, so a.Form and b.Form are two and o.Name read twice is one.
// JS.Captures holds the selected field, JS.CaptureExprs the path.
func (t *translator) capturePath(pos token.Pos, p *fieldPath, goExpr string) string {
	if t.packageVar(pos, goExpr) || !t.sameAtUse(pos, goExpr, p.key.root) {
		return ""
	}
	if js, ok := t.paths[p.key]; ok {
		return js
	}
	js := t.fresh(strings.ReplaceAll(p.name, ".", "_"))
	if t.paths == nil {
		t.paths = map[pathKey]string{}
	}
	t.paths[p.key] = js
	t.captures = append(t.captures, p.field)
	t.captureExprs = append(t.captureExprs, goExpr)
	t.params = append(t.params, js)
	return js
}

// pathRead translates a field path read as a value: a scalar, struct,
// slice or signal is captured; a form, procedure, shard or element
// reference only as the receiver of its methods, as for a variable.
func (t *translator) pathRead(e *ast.SelectorExpr) (string, bool) {
	p, ok := t.path(e)
	if !ok || p == nil {
		return "", ok
	}
	typ := p.field.Type()
	if t.rejectHandle(e.Pos(), p.name, typ) {
		return "", true
	}
	if k := kindOf(typ); k.value() || k == signalKind {
		return t.capturePath(e.Pos(), p, types.ExprString(e)), true
	}
	msg := "capturing " + p.name + " of type " + typeName(typ)
	if b := blocker(typ); b != "" {
		msg += " with " + b
	}
	t.fail(e.Pos(), msg+notSupported+convertClause(typ)+
		"; read a field of it, or pass a value, a signal, a form, a procedure, a shard or an element reference")
	return "", true
}

// blocker names the first field that keeps struct type t from being
// captured as a whole (blockingField), or returns "".
func blocker(t types.Type) string {
	st, ok := t.Underlying().(*types.Struct)
	if !ok {
		return ""
	}
	i := blockingField(st, 0)
	if i < 0 {
		return ""
	}
	switch f := st.Field(i); {
	case !f.Exported():
		return "the unexported field " + f.Name()
	case f.Embedded():
		return "the embedded field " + f.Name()
	case st.Tag(i) != "":
		return "the tagged field " + f.Name()
	default:
		return "the field " + f.Name() + " of type " + typeName(f.Type())
	}
}

// otherPackageRoot rejects the path e when x, its root, is a variable of
// another package, pkg.Opts, of a struct type that cannot be captured as a
// whole: such a variable is captured only as the receiver of a procedure,
// shard or form method, never as a value, so neither are its fields. It
// reports whether it rejected e. A struct that can be captured whole keeps
// the rejection of a selector.
func (t *translator) otherPackageRoot(x *ast.SelectorExpr, e ast.Expr) bool {
	pkg, ok := ast.Unparen(x.X).(*ast.Ident)
	if !ok {
		return false
	}
	if _, ok := t.info.Uses[pkg].(*types.PkgName); !ok {
		return false
	}
	root, ok := t.info.Uses[x.Sel].(*types.Var)
	if !ok || kindOf(root.Type()) == structKind {
		return false
	}
	t.fail(e.Pos(), "reading "+types.ExprString(e)+", a field of a variable of another package,"+notSupported+
		"; pass it as a parameter or read it through a variable of this package")
	return true
}

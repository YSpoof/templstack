package transpile

import (
	"go/ast"
	"go/token"
	"go/types"
	"slices"
	"strings"
)

// Field paths: a struct variable declared outside the expression that the
// expression reads only through chains of exported fields selected by value,
// as r.ID or o.Inner.Name, is not captured: each path read is, on its own,
// as a variable of the field's type would be. r.ID read twice is one
// capture, r.ID and r.Name are two, r.Owner.Name captures the string and
// r.Owner read as a value the struct Owner. So a list row whose handler
// reads r.ID carries the id, not the row, and the options struct o
// FieldOptions of examples/field_component, plain values only, carries
// o.ID, o.Name and o.Label, its form and signal being parameters of their
// own. A struct that cannot be captured as a whole, one holding a form, is
// still read through its paths, as o.Form.Error(o.Name), where the server
// renders and a marker binds the expression; a view or a block cannot
// build such a struct (docs/bindings.md, "Shared field components").
//
// A path's value is taken at render where the variable's was: selecting a
// field of a struct value cannot panic. A chain through a pointer, which
// could, is rejected, as before; so is one through an embedded pointer.
// An index in the chain ends the path before it, as r.Items in
// r.Items[0].Name, whose index the browser checks.
//
// A struct that can be captured whole and is also used as a value, passed
// on, compared or copied, is captured whole, once (usedWhole), with every
// field read from it in the browser. A struct that cannot be is rejected at
// that use, and its paths still are captured.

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
// from a variable declared outside the expression that is not captured
// whole (t.whole). ok with a nil path means path rejected it: it goes
// through a pointer, reads a field that never travels (leftOutRead) or
// starts from a variable of another package (otherPackageRoot).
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
		if t.leftOutRead(sel, s.Obj()) {
			return nil, true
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
			if !ok || root.IsField() || t.inside(root) || t.whole[root] {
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
// JS.Captures holds the selected field, JS.CaptureExprs the path, written
// without parentheses: (r).ID is r.ID.
func (t *translator) capturePath(pos token.Pos, p *fieldPath) string {
	if t.packageVar(pos, p.name) || !t.sameAtUse(pos, p.name, p.key.root) || !t.pureCapture(pos, p.name, p.field.Type()) {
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
	t.captureExprs = append(t.captureExprs, p.name)
	t.params = append(t.params, js)
	return js
}

// usedWhole returns the variables the translation captured both whole and
// through field paths, or nil: the expression translates again with them
// captured whole only, since the whole value holds every path.
func (t *translator) usedWhole() map[*types.Var]bool {
	var whole map[*types.Var]bool
	for k := range t.paths {
		if slices.Contains(t.captures, k.root) {
			if whole == nil {
				whole = map[*types.Var]bool{}
			}
			whole[k.root] = true
		}
	}
	return whole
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
	if t.carries(typ) {
		return t.capturePath(e.Pos(), p), true
	}
	if kindOf(typ).value() {
		t.rejectType(e.Pos(), "capturing "+p.name+" of type ", typ)
		return "", true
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
	if flaw := fieldFlaw(st, i); flaw != "" {
		return flaw
	}
	return "the field " + st.Field(i).Name() + " of type " + typeName(st.Field(i).Type())
}

// otherPackageRoot rejects the path e when x, its root, is a variable of
// another package, pkg.Opts: such a variable is captured only as the
// receiver of a procedure, shard or form method, never as a value, so
// neither are its fields. It reports whether it rejected e.
func (t *translator) otherPackageRoot(x *ast.SelectorExpr, e ast.Expr) bool {
	pkg, ok := ast.Unparen(x.X).(*ast.Ident)
	if !ok {
		return false
	}
	if _, ok := t.info.Uses[pkg].(*types.PkgName); !ok {
		return false
	}
	if _, ok := t.info.Uses[x.Sel].(*types.Var); !ok {
		return false
	}
	t.fail(e.Pos(), "reading "+types.ExprString(e)+", a field of a variable of another package,"+notSupported+
		"; pass it as a parameter or read it through a variable of this package")
	return true
}

package transpile

import (
	"go/ast"
	"go/token"
	"go/types"
	"slices"
	"strings"
)

// Structs and slices are immutable in the translated code. Go copies a
// struct on assignment, call, return, capture and signal access; JavaScript
// shares the object instead, which nobody can tell apart from a copy as long
// as no object is ever changed. A field assignment therefore builds a new
// object ($.put) and rebinds the variable, and slices offer no assignment at
// all: rx.Append, rx.With and rx.Without return new arrays, and so does
// append, in the forms slices.go accepts.

// prop reads field name of a struct object.
func prop(name string) string {
	if ascii(name) == name {
		return "." + name
	}
	return "[" + quote(name) + "]"
}

// key writes field name as an object literal key.
func key(name string) string {
	if ascii(name) == name {
		return name
	}
	return quote(name)
}

// fieldRead translates x.F on a struct value, or returns "" when sel is not
// a field selection.
func (t *translator) fieldRead(sel *ast.SelectorExpr) (string, bool) {
	s := t.info.Selections[sel]
	if s == nil || s.Kind() != types.FieldVal {
		return "", false
	}
	switch recv := s.Recv(); {
	case t.leftOutRead(sel, s.Obj()):
		return "", true
	case kindOf(recv) == structKind:
	case !s.Obj().Exported():
		t.reject(sel.Pos(), "reading a field of "+typeName(recv)+" with the unexported field "+sel.Sel.Name+" of "+typeName(recv))
		return "", true
	default:
		// A field path of a variable is captured on its own (path.go).
		t.fail(sel.Pos(), "reading "+types.ExprString(sel)+", which is no field path of a variable,"+notSupported+
			"; read it from a parameter or a variable, as o.Form")
		return "", true
	}
	return t.expr(sel.X) + prop(sel.Sel.Name), true
}

// rejectType rejects a value of an unsupported type with construct
// followed by the type (typeRefusal).
func (t *translator) rejectType(pos token.Pos, construct string, typ types.Type) {
	t.fail(pos, typeRefusal(construct, typ))
}

// typeRefusal is the message that refuses a value of an unsupported type:
// construct followed by the type, naming the field that makes it
// unsupported (whyNot) and what to write instead.
func typeRefusal(construct string, typ types.Type) string {
	construct += typeName(typ)
	hint := convertClause(typ)
	if why, more := whyNot(typ); why != "" {
		construct, hint = construct+" with "+why, hint+more
	}
	return construct + notSupported + hint
}

// index translates s[i] on a slice. $.index panics with Go's message when
// i is out of range.
func (t *translator) index(e *ast.IndexExpr) string {
	return "$.index(" + t.expr(e.X) + ", " + t.expr(e.Index) + ")"
}

func (t *translator) compositeLit(e *ast.CompositeLit) string {
	typ := t.typeOf(e)
	switch kindOf(typ) {
	case sliceKind:
		elts := make([]string, len(e.Elts))
		for i, elt := range e.Elts {
			if kv, ok := elt.(*ast.KeyValueExpr); ok {
				t.reject(kv.Pos(), "slice literal with indexes")
				return ""
			}
			elts[i] = t.valueAs(elt, elem(typ))
		}
		return "[" + strings.Join(elts, ", ") + "]"
	case structKind:
		return t.structLit(e, typ)
	}
	hint := ""
	switch typ.Underlying().(type) {
	case *types.Map:
		hint = "; build a slice of structs, as []Entry{{Key: k, Value: v}}"
	case *types.Array:
		hint = "; build a slice, as []int{1, 2}"
	}
	if hint != "" {
		t.fail(e.Pos(), "composite literal of type "+typeName(typ)+notSupported+hint)
		return ""
	}
	t.rejectType(e.Pos(), "composite literal of type ", typ)
	return ""
}

// structLit writes a struct value in its one spelling, as the server
// encodes it: every field in the order of the type, a field left out as its
// zero value, so that literals of one value are one text, however their
// elements are ordered. Go runs the elements in source order: when two
// that run code (runs) would change places, the elements are passed in
// source order to a function, called in place, that builds the object.
func (t *translator) structLit(e *ast.CompositeLit, typ types.Type) string {
	st := typ.Underlying().(*types.Struct)
	at := map[string]int{}
	for i := range st.NumFields() {
		at[st.Field(i).Name()] = i
	}
	given := map[string]string{}
	var names []string
	var running []int
	for i, elt := range e.Elts {
		name, value := "", elt
		if kv, ok := elt.(*ast.KeyValueExpr); ok {
			id, _ := kv.Key.(*ast.Ident)
			if id == nil {
				t.reject(kv.Key.Pos(), "struct literal key "+types.ExprString(kv.Key))
				return ""
			}
			name, value = id.Name, kv.Value
		} else {
			name = st.Field(i).Name()
		}
		want := st.Field(at[name]).Type()
		if kind := leftOutKind(want); kind != "" {
			t.fail(elt.Pos(), "sets "+name+" of "+typeName(typ)+", a "+kind+", which does not reach the browser: leave it out of the literal")
			return ""
		}
		given[name] = t.valueAs(value, want)
		names = append(names, name)
		if t.runs(value) {
			running = append(running, at[name])
		}
	}
	var params, args []string
	if !slices.IsSorted(running) {
		for _, name := range names {
			params, args = append(params, t.fresh(name)), append(args, given[name])
			given[name] = params[len(params)-1]
		}
	}
	var parts []string
	for _, f := range fields(typ) {
		value, ok := given[f.Name()]
		if !ok {
			value = zeroValue(f.Type())
		}
		parts = append(parts, key(f.Name())+": "+value)
	}
	// Parenthesized, so an arrow function returns the object instead of
	// reading a block.
	object := "({" + strings.Join(parts, ", ") + "})"
	if params == nil {
		return object
	}
	return "((" + strings.Join(params, ", ") + ") => " + object + ")(" + strings.Join(args, ", ") + ")"
}

// runs reports an element of a literal whose running can be seen beside
// another's: it calls a function, or may panic (seen).
func (t *translator) runs(e ast.Expr) bool {
	found := false
	ast.Inspect(e, func(n ast.Node) bool {
		c, isCall := n.(*ast.CallExpr)
		found = found || isCall && t.realCall(c) || n != nil && t.seen(n)
		return !found
	})
	return found
}

// ZeroValue returns the zero value of typ as translated code holds it, as
// a struct literal fills a field left out; false for a type that is no value.
func ZeroValue(typ types.Type) (string, bool) {
	if !kindOf(typ).value() {
		return "", false
	}
	return zeroValue(typ), true
}

// zeroValue writes the zero value of a value type. A nil slice is an empty
// array: comparing with nil is rejected, so the two cannot be told apart.
func zeroValue(typ types.Type) string {
	switch kindOf(typ) {
	case boolKind:
		return "false"
	case intKind:
		return "0n"
	case floatKind:
		return "0"
	case stringKind:
		return `""`
	case sliceKind:
		return "[]"
	case optionalKind:
		return "null"
	}
	var parts []string
	for _, f := range fields(typ) {
		parts = append(parts, key(f.Name())+": "+zeroValue(f.Type()))
	}
	return "({" + strings.Join(parts, ", ") + "})"
}

// collectionHelpers maps the rx helpers that return a new slice to their
// JavaScript names.
var collectionHelpers = map[string]string{
	"Append":  "append",
	"With":    "replace",
	"Without": "remove",
}

// collectionCall translates rx.Append, rx.With and rx.Without, or returns
// false for any other function. rx.Append(s, values...) passes the slice
// itself; every other call collects its values into an array.
func (t *translator) collectionCall(c *ast.CallExpr, obj types.Object) (string, bool) {
	fn, ok := obj.(*types.Func)
	if !ok || fn.Pkg() == nil || fn.Pkg().Path() != rxPath || collectionHelpers[fn.Name()] == "" {
		return "", false
	}
	if kindOf(t.typeOf(c)) != sliceKind {
		t.reject(c.Pos(), "calling rx."+fn.Name()+" on "+typeName(t.typeOf(c)))
		return "", true
	}
	name := "$." + collectionHelpers[fn.Name()]
	if fn.Name() != "Append" {
		return name + "(" + t.args(c.Args) + ")", true
	}
	s := t.expr(c.Args[0])
	if c.Ellipsis.IsValid() {
		return name + "(" + s + ", " + t.expr(c.Args[1]) + ")", true
	}
	return name + "(" + s + ", [" + t.args(c.Args[1:]) + "])", true
}

// structEqual translates == and != on structs field by field. A struct
// with a slice inside is not comparable in Go, so it never gets here.
func structEqual(op token.Token, operand types.Type, x, y string) (string, bool) {
	if (op != token.EQL && op != token.NEQ) || kindOf(operand) != structKind || !comparable(operand) {
		return "", false
	}
	js := "$.equal(" + x + ", " + y + ")"
	if op == token.NEQ {
		js = "(!" + js + ")"
	}
	return js, true
}

// fieldAssign translates an assignment to a field of a local struct
// variable, through any depth of nested struct fields. value receives the
// current value of the field as JavaScript and returns the new one. The
// new value is computed before the variable is read again, as Go assigns
// only after evaluating the right side.
func (t *translator) fieldAssign(lhs *ast.SelectorExpr, value func(current string) string) string {
	var path []string
	var x ast.Expr = lhs
	for {
		sel, ok := ast.Unparen(x).(*ast.SelectorExpr)
		if !ok {
			break
		}
		s := t.info.Selections[sel]
		if s == nil || s.Kind() != types.FieldVal {
			t.reject(lhs.Pos(), "assigning to "+types.ExprString(lhs))
			return ""
		}
		path = append([]string{sel.Sel.Name}, path...)
		x = sel.X
	}
	if _, ok := ast.Unparen(x).(*ast.IndexExpr); ok {
		t.reject(lhs.Pos(), "assigning to a field of a slice element")
		return ""
	}
	v, name := t.target(x)
	if v == nil {
		return ""
	}
	current := name
	keys := make([]string, len(path))
	for i, p := range path {
		current += prop(p)
		keys[i] = quote(p)
	}
	return name + " = $.put(" + value(current) + ", " + name + ", " + strings.Join(keys, ", ") + ")"
}

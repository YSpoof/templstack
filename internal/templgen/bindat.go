package templgen

import (
	"go/ast"
	"go/types"
	"strconv"
)

// bindAt checks the types of a call BindAt(rows, key, field, options...):
// rows is a signal of a slice of structs, the row has a Key field of the
// key's type, and a constant field names a field of the row, other than
// Key, that Bind binds. It returns the type of the named field, nil when
// the name is not a constant: the render checks it then. The messages name
// the row type, as formRowName does.
func (r *rewriter) bindAt(call *ast.CallExpr) (field types.Type, ok bool) {
	args := call.Args
	if len(args) < 3 {
		return nil, true // the Go compiler's error
	}
	named, isNamed := types.Unalias(r.pkg.Info.TypeOf(args[0])).(*types.Named)
	if !isNamed || named.TypeArgs().Len() != 1 {
		return nil, true
	}
	slice, isSlice := named.TypeArgs().At(0).Underlying().(*types.Slice)
	if !isSlice {
		r.errorAt(args[0].Pos(), "BindAt binds a field of a row: pass a signal of a slice of structs, not "+typeName(named))
		return nil, false
	}
	row := slice.Elem()
	st, isStruct := row.Underlying().(*types.Struct)
	if !isStruct {
		r.errorAt(args[0].Pos(), "BindAt binds a field of a row: pass a signal of a slice of structs, not "+typeName(named))
		return nil, false
	}
	key := types.Default(r.pkg.Info.TypeOf(args[1]))
	keyField := structField(st, "Key")
	if keyField == nil {
		r.errorAt(args[0].Pos(), typeName(row)+" needs a Key field of type "+typeName(key)+" to be bound by key")
		return nil, false
	}
	if !types.Identical(keyField.Type(), key) {
		r.errorAt(args[1].Pos(), typeName(row)+": the Key field has type "+typeName(keyField.Type())+", so the key must have type "+typeName(keyField.Type())+", not "+typeName(key))
		return nil, false
	}
	name, constant := r.constString(args[2])
	if !constant {
		return nil, true
	}
	if name == "Key" {
		r.errorAt(args[2].Pos(), "the Key field cannot be bound: writing it would move the binding to another row")
		return nil, false
	}
	return r.boundField("BindAt", args[2], row, st, name)
}

// bindField checks the types of a call BindField(s, field, options...): s
// is a signal of a struct, and a constant field names a field of it that
// Bind binds, by BindAt's rule. It returns the type of the named field, nil
// when the name is not a constant: the render checks it then.
func (r *rewriter) bindField(call *ast.CallExpr) (field types.Type, ok bool) {
	args := call.Args
	if len(args) < 2 {
		return nil, true // the Go compiler's error
	}
	named, isNamed := types.Unalias(r.pkg.Info.TypeOf(args[0])).(*types.Named)
	if !isNamed || named.TypeArgs().Len() != 1 {
		return nil, true
	}
	value := named.TypeArgs().At(0)
	st, isStruct := value.Underlying().(*types.Struct)
	if !isStruct {
		r.errorAt(args[0].Pos(), "BindField binds a field of a struct: pass a signal of a struct, not "+typeName(named))
		return nil, false
	}
	name, constant := r.constString(args[1])
	if !constant {
		return nil, true
	}
	return r.boundField("BindField", args[1], value, st, name)
}

// boundField returns the type of the field of owner, whose struct is st,
// that name names. It reports at arg when owner has no such field, or when
// the field's type is none that fn binds.
func (r *rewriter) boundField(fn string, arg ast.Expr, owner types.Type, st *types.Struct, name string) (types.Type, bool) {
	target := structField(st, name)
	if target == nil {
		r.errorAt(arg.Pos(), typeName(owner)+" has no field "+strconv.Quote(name))
		return nil, false
	}
	if !bindable(target.Type()) {
		r.errorAt(arg.Pos(), "field "+strconv.Quote(name)+" of "+typeName(owner)+" has type "+typeName(target.Type())+": "+fn+" binds a field that holds a string, bool, int or float64")
		return nil, false
	}
	return target.Type(), true
}

// structField returns the exported field of st named name, or nil.
func structField(st *types.Struct, name string) *types.Var {
	for f := range st.Fields() {
		if f.Name() == name && f.Exported() && !f.Embedded() {
			return f
		}
	}
	return nil
}

// bindable reports whether t is a type Bind binds: a string, bool, int or
// float64, or a type based on one.
func bindable(t types.Type) bool {
	basic, ok := t.Underlying().(*types.Basic)
	if !ok {
		return false
	}
	switch basic.Kind() {
	case types.String, types.Bool, types.Int, types.Float64:
		return true
	}
	return false
}

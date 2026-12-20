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
// the row type, as formRowName does. A row of a type parameter is checked
// at each call of its component (genericbindat.go).
func (r *rewriter) bindAt(call *ast.CallExpr) (field types.Type, ok bool) {
	args := call.Args
	if len(args) < 3 {
		return nil, true // the Go compiler's error
	}
	named, isNamed := types.Unalias(r.pkg.Info.TypeOf(args[0])).(*types.Named)
	if !isNamed || named.TypeArgs().Len() != 1 {
		return nil, true
	}
	value := named.TypeArgs().At(0)
	if slice, isSlice := value.Underlying().(*types.Slice); isSlice && isTypeParam(slice.Elem()) {
		return nil, true
	}
	name, constant := r.constString(args[2])
	if fault, arg := rowFault(value, types.Default(r.pkg.Info.TypeOf(args[1])), name, constant); fault != "" {
		r.errorAt(args[arg].Pos(), fault)
		return nil, false
	}
	if !constant {
		return nil, true
	}
	row := value.Underlying().(*types.Slice).Elem()
	return structField(row.Underlying().(*types.Struct), name).Type(), true
}

// rowFault returns why BindAt cannot bind the field name, when known, of
// the rows of a signal of value by a key of type key, nil when unknown,
// with the index of BindAt's argument it is about: value is a slice of
// structs, the row has a Key field of the key's type, and the field is one
// of the row, other than Key, that Bind binds; "" when it can.
func rowFault(value, key types.Type, name string, known bool) (string, int) {
	slice, isSlice := value.Underlying().(*types.Slice)
	var st *types.Struct
	if isSlice {
		st, _ = slice.Elem().Underlying().(*types.Struct)
	}
	if st == nil {
		return "BindAt binds a field of a row: pass a signal of a slice of structs, not Signal[" + typeName(value) + "]", 0
	}
	row := slice.Elem()
	keyField := structField(st, "Key")
	switch {
	case key == nil: // the render checks the key
	case keyField == nil:
		return typeName(row) + " needs a Key field of type " + typeName(key) + " to be bound by key", 0
	case !sameType(keyField.Type(), key):
		return typeName(row) + ": the Key field has type " + typeName(keyField.Type()) + ", so the key must have type " + typeName(keyField.Type()) + ", not " + typeName(key), 1
	}
	switch {
	case !known:
		return "", 0
	case name == "Key":
		return keyUnbound, 2
	}
	return fieldFault("BindAt", row, st, name), 2
}

// keyUnbound is the fault of a binding of the field Key, whatever the row.
const keyUnbound = "the Key field cannot be bound: writing it would move the binding to another row"

// sameType reports whether a and b are one type, also when they come from
// two loads of their package: a generic component's summary
// (genericbindat.go) holds the types of its own.
func sameType(a, b types.Type) bool {
	return types.Identical(a, b) || types.TypeString(a, nil) == types.TypeString(b, nil)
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
	if fault := fieldFault("BindField", value, st, name); fault != "" {
		r.errorAt(args[1].Pos(), fault)
		return nil, false
	}
	return structField(st, name).Type(), true
}

// fieldFault returns why fn cannot bind the field name of owner, whose
// struct is st: owner has no such field, or its type is none that fn
// binds; "" when it can.
func fieldFault(fn string, owner types.Type, st *types.Struct, name string) string {
	target := structField(st, name)
	switch {
	case target == nil:
		return typeName(owner) + " has no field " + strconv.Quote(name)
	case !bindable(target.Type()):
		return "field " + strconv.Quote(name) + " of " + typeName(owner) + " has type " + typeName(target.Type()) + ": " + fn + " binds a field that holds a string, bool, int or float64"
	}
	return ""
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

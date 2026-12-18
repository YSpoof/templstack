package templgen

import (
	"go/ast"
	"go/types"
)

// boundFields returns the fields call names when it is a binding by name:
// BindField(s, "F") binds field F of the struct s holds; BindAt(rows, key,
// "F") binds field F of the row of rows whose Key is key, so it reads Key
// too. The browser reads and writes them, so the analyses of the fields a
// file reads (fieldUses) count them. nil for any other call, or a name that
// is not a constant: the binding's check refuses it.
func (r *rewriter) boundFields(call *ast.CallExpr) []*types.Var {
	info := r.pkg.Info
	fn := funcOf(info, call)
	if fn == nil || fn.Pkg() == nil || fn.Pkg().Path() != rxPath {
		return nil
	}
	at := map[string]int{"BindField": 1, "BindAt": 2}[fn.Name()]
	if at == 0 || len(call.Args) <= at {
		return nil
	}
	name, ok := r.constString(call.Args[at])
	named, isNamed := types.Unalias(info.TypeOf(call.Args[0])).(*types.Named)
	if !ok || !isNamed || named.TypeArgs().Len() != 1 {
		return nil
	}
	value := named.TypeArgs().At(0)
	if fn.Name() == "BindAt" {
		slice, isSlice := value.Underlying().(*types.Slice)
		if !isSlice {
			return nil
		}
		value = slice.Elem()
	}
	st, isStruct := value.Underlying().(*types.Struct)
	if !isStruct {
		return nil
	}
	var fields []*types.Var
	for _, n := range []string{name, "Key"}[:at] {
		if f := structField(st, n); f != nil {
			fields = append(fields, f)
		}
	}
	return fields
}

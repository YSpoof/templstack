package templgen

import (
	"fmt"
	"go/ast"
	"go/types"
)

// Generic field helpers over a form (blockgeneric.go): a generic component
// that takes f ui.Form[T] reads what never yields a T, f.Error(path),
// f.Pending() and f.Failed(), and spreads f.Attrs() and f.ErrorFor(path):
// what the builder writes for them, b.formAttrs(f), b.errorFor(f, ...) and
// the translator's form reads, depends on the form's name and errors, not
// on T, so one form of the component serves every T. f.Values yields a T
// and stops. f.Field stops too, unless its input's kind needs no field
// type: the kind the browser writes depends on the type of the field the
// path names (fieldKind), which a generic component does not know.

// stopFieldGeneric is the stop of f.Field in a generic component, whose
// input's kind depends on the field's type; %s are the spread and the
// form's type.
const stopFieldGeneric = "spreads %s of %s, a form whose type holds a type parameter: the input's kind depends on the field's type, which a generic component does not know; spread the field in a component of the form's own type"

// formStateRead reports whether sel selects a method of a form whose type
// holds a type parameter that yields no value of it: Error, Pending,
// Failed, Attrs or ErrorFor.
func (r *rewriter) formStateRead(sel *ast.SelectorExpr) bool {
	s := r.pkg.Info.Selections[sel]
	if s == nil || s.Kind() != types.MethodVal || !isNamed(s.Recv(), uiPath, "Form") {
		return false
	}
	switch sel.Sel.Name {
	case "Error", "Pending", "Failed", "Attrs", "ErrorFor":
		return true
	}
	return false
}

// genericFieldStop returns the stop of what, a spread of f.Field of the
// form of type recv, when recv holds a type parameter, or "".
func (bb *blockBuilder) genericFieldStop(what string, recv types.Type) string {
	if !holdsTypeParam(recv) {
		return ""
	}
	return fmt.Sprintf(stopFieldGeneric, what, types.TypeString(recv, bb.r.qualifier))
}

package templgen

import (
	"fmt"
	"go/ast"
	"go/types"
)

// Generic field helpers over a form (blockgeneric.go): a generic component
// that takes f ui.Form[T] reads what never yields a T, f.Error(path),
// f.Pending(), f.Failed(), and of an upload f.Progress(), f.Sent() and
// f.Total(), spreads f.Attrs() and f.ErrorFor(path), and calls f.Reset()
// and f.Cancel() in a handler: what the builder writes for them,
// b.formAttrs(f), b.errorFor(f, ...) and the translator's form reads and
// statements (transpile/form.go), depends on the form's name, errors and
// submission, not on T, so one form of the component serves every T: a
// direct upload widget shared by the forms of several inputs. f.Values
// yields a T and stops, as f.At and f.Name. f.Field stops too, unless its
// input's kind needs no field type: the kind the browser writes depends on
// the type of the field the path names (fieldKind), which a generic
// component does not know.

// stopFieldGeneric is the stop of f.Field in a generic component, whose
// input's kind depends on the field's type; %s are the spread and the
// form's type.
const stopFieldGeneric = "spreads %s of %s, a form whose type holds a type parameter: the input's kind depends on the field's type, which a generic component does not know; spread the field in a component of the form's own type"

// stopFormTypeParam is the stop of any other use of a form whose type holds
// a type parameter; %s are the expression and its type.
const stopFormTypeParam = "reads %s of type %s, which holds a type parameter: a generic component may only read Error, ErrorFor, Pending, Failed, Attrs, Progress, Sent and Total of such a form, call Reset and Cancel in a handler, and pass it on to a component"

// formStateRead reports whether sel selects a method of a form that yields
// no value of its input's type: Error, ErrorFor, Pending, Failed, Attrs,
// Progress, Sent and Total, and the handler statements Reset and Cancel,
// which the translator refuses elsewhere.
func (r *rewriter) formStateRead(sel *ast.SelectorExpr) bool {
	s := r.pkg.Info.Selections[sel]
	if s == nil || s.Kind() != types.MethodVal || !isNamed(s.Recv(), uiPath, "Form") {
		return false
	}
	switch sel.Sel.Name {
	case "Error", "Pending", "Failed", "Attrs", "ErrorFor", "Progress", "Sent", "Total", "Reset", "Cancel":
		return true
	}
	return false
}

// typeParamPhrase returns the stop of a read of a variable of type t, which
// holds a type parameter: for a form, with what a generic component may do
// with it.
func typeParamPhrase(t types.Type) string {
	if isNamed(t, uiPath, "Form") {
		return stopFormTypeParam
	}
	return stopTypeParam
}

// genericFieldStop returns the stop of what, a spread of f.Field of the
// form of type recv, when recv holds a type parameter, or "".
func (bb *blockBuilder) genericFieldStop(what string, recv types.Type) string {
	if !holdsTypeParam(recv) {
		return ""
	}
	return fmt.Sprintf(stopFieldGeneric, what, types.TypeString(recv, bb.r.qualifier))
}

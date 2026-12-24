package templgen

import (
	"go/ast"
	"go/types"
	"slices"
	"strings"
)

// The generated form of one marker call (rewrite.go): the call of package
// rx/ref that stands in its place.

// contentForms are the forms of Bind, BindAt and BindField that write the
// marker alone, where the element has no value attribute or writes its own.
var contentForms = map[string]string{"BindRef": "BindContentRef", "BindAtRef": "BindAtContentRef", "BindFieldRef": "BindFieldContentRef"}

// bindHint follows the error for a reactive text inside a textarea.
var bindHint = map[string]string{"textarea": "; bind the textarea with { Bind(s)... } and write { s.Get() } as its content, which then shows the first value as text"}

// form returns how generated code calls the form name of package rx/ref,
// with the type arguments of the marker call.
func (r *rewriter) form(name, typeArgs string, args ...string) string {
	return refAlias + "." + name + typeArgs + "(" + strings.Join(args, ", ") + ")"
}

// ctx checks that the template's ctx is in scope at the call, for the
// generated forms that take it.
func (r *rewriter) ctx(call *ast.CallExpr) bool {
	if scope := r.pkg.Types.Scope().Innermost(call.Pos()); scope != nil {
		if _, obj := scope.LookupParent("ctx", call.Pos()); obj != nil && types.TypeString(obj.Type(), nil) == "context.Context" {
			return true
		}
	}
	r.errorAt(call.Pos(), "this marker needs the template's ctx, of type context.Context, where it is called; call it inside a templ component")
	return false
}

// call returns the generated form of one marker call, keeping its type
// arguments.
func (r *rewriter) call(typeArgs string, m marker, call *ast.CallExpr) (string, bool) {
	args := call.Args
	switch m.kind {
	case textKind:
		if parent := r.f.texts[r.source(call.Pos())]; textPlaces[parent] != "" {
			r.errorAt(call.Pos(), "a reactive text cannot stand "+textPlaces[parent]+bindHint[parent])
			return "", false
		}
		return r.value(call, typeArgs, "TextRef", "StaticText", nil, args[0])
	case attrKind:
		if !r.attrName(call, args[0]) {
			return "", false
		}
		return r.value(call, typeArgs, "AttrRef", "StaticAttr", args[0], args[1])
	case attrsKind:
		if len(args)%2 != 0 {
			r.errorAt(call.Pos(), "Attrs takes pairs of a name and a value")
			return "", false
		}
		parts := make([]string, 0, len(args)/2)
		for i := 0; i < len(args); i += 2 {
			if !r.attrName(call, args[i]) {
				return "", false
			}
			if t := r.pkg.Info.Types[args[i+1]].Type; !isScalar(t) {
				r.errorAt(args[i+1].Pos(), "Attrs: the value of "+r.text(args[i])+" has type "+types.TypeString(t, nil)+", which has no text form")
				return "", false
			}
			part, ok := r.value(call, "", "AttrRef", "StaticAttr", args[i], args[i+1])
			if !ok {
				return "", false
			}
			parts = append(parts, part)
		}
		return r.form("Group", "", parts...), true
	case onKind:
		return r.handler(call, call, typeArgs, m, 0)
	case wrapKind:
		return r.wrapper(call, m.target)
	case triggerKind:
		return r.trigger(call, m.form)
	case bindKind:
		// No expression: the arguments stay, after the template's ctx. A
		// textarea and a select have no value attribute, and an input that
		// writes its own value, or for a checkbox its own checked, whatever
		// the data, would get two, so Bind writes the marker alone there.
		form := m.form
		el := r.spread(call)
		if el == nil && r.placed(call) {
			id, _, _ := callee(nil, nil, call.Fun)
			r.errorAt(call.Pos(), id.Name+" cannot stand in Join or be passed to a component: its form depends on the element it is spread on, which the generator does not see there; "+
				"spread it directly on the element, and pass a component the signal")
			return "", false
		}
		// BindGroup always writes the value and checked of its radio button:
		// written beside it they would be there twice.
		if m.form == "BindGroupRef" && el != nil {
			for _, name := range []string{"value", "checked"} {
				if el.attrs[name] {
					r.errorAt(call.Pos(), "the element takes its "+name+" from BindGroup: remove the "+name+" attribute")
					return "", false
				}
			}
		}
		// owns are the attributes the binding would write: a field named by a
		// variable may be a bool, so then both.
		owns, options := []string{"value"}, 1 // options follow the arguments of the signal
		switch {
		case m.form == "BindAtRef" || m.form == "BindFieldRef":
			check, first := r.bindAt, 3
			if m.form == "BindFieldRef" {
				check, first = r.bindField, 2
			}
			field, ok := check(call)
			if !ok {
				return "", false
			}
			switch {
			case field == nil:
				owns = []string{"value", "checked"}
			case isBool(field):
				owns = []string{"checked"}
			}
			options = first
		case r.boolSignal(args[0]):
			owns = []string{"checked"}
		}
		// A details element binds its open state, a bool, where a checkbox
		// writes checked: ref.OpenRef renames it. A field named by a variable
		// is checked by OpenRef at render, a field of a row of a type
		// parameter at each call of its component (genericbindat.go).
		details := el != nil && el.name == "details"
		if details {
			id, _, _ := callee(nil, nil, call.Fun)
			switch {
			case !slices.Contains(owns, "checked"):
				what := "field"
				if options == 1 {
					what = "signal"
				}
				r.errorAt(args[options-1].Pos(), id.Name+" on <details> takes a bool "+what+": its open state")
				return "", false
			case len(args) > options:
				r.errorAt(args[options].Pos(), "a details element writes its signal on each toggle; Lazy and Debounce apply to text and number fields")
				return "", false
			}
			owns = []string{"open"}
		}
		if content, ok := contentForms[form]; ok && el != nil && (el.name == "textarea" || el.name == "select" || slices.ContainsFunc(owns, func(own string) bool { return el.fixed[own] })) {
			form = content
		}
		if el != nil && el.name == "select" && len(args) > options {
			r.errorAt(args[options].Pos(), "a select writes its signal on each choice; Lazy and Debounce apply to text and number fields")
			return "", false
		}
		if !r.ctx(call) {
			return "", false
		}
		texts := []string{"ctx"}
		for _, a := range args {
			texts = append(texts, r.text(a))
		}
		if details && form == m.form {
			return r.form("OpenRef", "", r.form(form, typeArgs, texts...)), true
		}
		return r.form(form, typeArgs, texts...), true
	case derivedKind:
		return r.derived(call, typeArgs)
	case effectKind:
		return r.effect(call)
	case classKind:
		return r.toggles(call, classToggles)
	case styleKind:
		return r.toggles(call, styleToggles)
	case leaveKind:
		return r.leave(call)
	case keepKind:
		return r.keep(call)
	case optionKind:
		return r.optionValue(call, typeArgs)
	}
	return "", false
}

// boolSignal reports whether e is a signal of a boolean type.
func (r *rewriter) boolSignal(e ast.Expr) bool {
	n, ok := types.Unalias(r.pkg.Info.TypeOf(e)).(*types.Named)
	if !ok || n.TypeArgs().Len() != 1 {
		return false
	}
	b, ok := n.TypeArgs().At(0).Underlying().(*types.Basic)
	return ok && b.Info()&types.IsBoolean != 0
}

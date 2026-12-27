package templgen

import (
	"go/ast"
	"go/types"
	"slices"
	"strings"

	"github.com/yspoof/templstack/internal/gosrc"
	"github.com/yspoof/templstack/internal/render"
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
		if m.form != "BindGroupRef" && !call.Ellipsis.IsValid() {
			if why := bindOptionsRefusal(r.pkg.Info, args[options:], slices.Equal(owns, []string{"checked"})); why != "" {
				id, _, _ := callee(nil, nil, call.Fun)
				r.errorAt(call.Pos(), "rx."+id.Name+": "+why)
				return "", false
			}
		}
		if !r.ctx(call) {
			return "", false
		}
		texts := []string{"ctx"}
		for _, a := range args {
			texts = append(texts, r.text(a))
		}
		if call.Ellipsis.IsValid() {
			texts[len(texts)-1] += "..."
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

// bindOptionsRefusal returns why the server refuses at render, in its words
// (rx/ref checkbox and model), the options written in a binding's call
// whatever else they hold, or "": any for a bool, more than one, and one
// whose text the generator reads (bindOptionText) and the server refuses.
func bindOptionsRefusal(info *types.Info, options []ast.Expr, isBool bool) string {
	switch {
	case len(options) == 0:
	case isBool:
		return "a checkbox or details element writes its signal at once; Lazy and Debounce apply to text and number fields"
	case len(options) > 1:
		return "a binding takes one option, Lazy or Debounce"
	default:
		if text, ok := bindOptionText(info, options[0]); ok {
			if err := render.ValidModelOptions(text); err != nil {
				return err.Error()
			}
		}
	}
	return ""
}

// argsWritten returns an error for each call in the Go of the templates of
// list, checked in pkg, whose arguments the generator reads by their place
// and which do not stand in the call: Go lets one call that returns several
// values supply them all, f(g()). It refuses a call where such a reader
// runs, and no other:
//   - a marker anywhere in a template's file, whose Go functions the rewrite
//     reads too;
//   - a function of rx that declares URL state, a snapshot or a storage
//     signal (pageSignals) there too: its key would pass by the rules of a
//     key (queries);
//   - a State or a LiveState (isStateCall) in a template's body, which the
//     builders of blocks and views read.
//
// Nothing reads the calls of a Go file so.
func argsWritten(pkg *gosrc.Package, list []*file) ErrorList {
	var errs ErrorList
	for _, f := range list {
		af, _, err := f.syntax(pkg)
		if err != nil {
			errs = append(errs, *err)
			continue
		}
		var inspect func(n ast.Node, inTemplate bool)
		inspect = func(n ast.Node, inTemplate bool) {
			ast.Inspect(n, func(n ast.Node) bool {
				switch n := n.(type) {
				case *ast.FuncLit:
					if !inTemplate && templFunc(n) {
						inspect(n.Body, true)
						return false
					}
				case *ast.CallExpr:
					if name := readByPlace(pkg.Info, n, inTemplate); name != "" && spreadsResults(pkg.Info, n) {
						errs = append(errs, f.errorAt(pkg.Fset.Position(n.Pos()), name+" takes its arguments written in the call, where templstack generate reads them: "+
							"not from one call that returns them all, as "+types.ExprString(n.Args[0])))
					}
				}
				return true
			})
		}
		inspect(af, false)
	}
	return errs
}

// readByPlace returns the name of the function call calls, as written in a
// template's file, when the generator reads its arguments by their place
// (argsWritten), else "".
func readByPlace(info *types.Info, call *ast.CallExpr, inTemplate bool) string {
	id, _, _ := callee(nil, nil, call.Fun)
	fn := funcOf(info, call)
	_, isMarker := markerOf(info, id)
	switch {
	case isMarker && isOnFunc(fn):
		return "on." + id.Name
	case isMarker, isRxFunc(fn) && (slices.Contains(pageSignals, fn.Name()) || inTemplate && isStateCall(fn.Name())):
		return id.Name
	}
	return ""
}

// spreadsResults reports whether call passes the results of one call as its
// arguments, f(g()): it has then one argument for several parameters.
func spreadsResults(info *types.Info, call *ast.CallExpr) bool {
	if len(call.Args) != 1 {
		return false
	}
	_, ok := info.TypeOf(call.Args[0]).(*types.Tuple)
	return ok
}

// boolSignal reports whether e is a signal of a boolean type.
func (r *rewriter) boolSignal(e ast.Expr) bool {
	return signalInfo(r.pkg.Info.TypeOf(e))&types.IsBoolean != 0
}

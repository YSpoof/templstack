package templgen

import (
	"go/ast"
	"go/constant"
	"go/types"
	"strconv"
	"strings"

	"github.com/a-h/templ/parser/v2"
	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/internal/transpile"
)

// The generated forms of Derived, Effect, Class and Style. Each translates
// one or more expressions; see the doc comments of the rx functions for
// what the browser does with them.

// derived rewrites Derived(ctx, expr) to DerivedRef(ctx, "ref", expr,
// captures...). An expression that reads no state stays Derived, which the
// page carries as a constant, with a warning.
func (r *rewriter) derived(call *ast.CallExpr, typeArgs string) (string, bool) {
	value := call.Args[1]
	js, ok := r.translate(value, transpile.KeptIfReactive)
	if !ok {
		return "", false
	}
	if !js.Reactive {
		r.warnAt(value.Pos(), derivedConstant(r.pkg.Info, value))
		return "", false
	}
	text, ok := r.wrapped(value, js)
	if !ok {
		return "", false
	}
	args := append([]string{r.text(call.Args[0]), strconv.Quote(r.add(js)), text}, js.CaptureExprs...)
	return r.form("DerivedRef", typeArgs, args...), true
}

// derivedConstant is the warning for a Derived whose expression value
// reads no state it follows: none, or only through Peek.
func derivedConstant(info *types.Info, value ast.Expr) string {
	if firstCall(value, func(call *ast.CallExpr) bool { return isPeek(info, call) }) != nil {
		return "this derived value reads state only through Peek, which it does not follow, so it never changes; its value is computed once, as a plain {{ x := expr }} computes it"
	}
	return "this derived value reads no state, so it never changes; it stays a constant"
}

// effect rewrites @Effect(expr, func(v T) { ... }) to EffectRef with two
// translations: the tracked expression and the function, which runs in the
// browser only. Both stay in the call so that they stay compiled, with the
// imports they use: the expression inside func() any { return expr },
// which EffectRef calls once at render, so a panic fails the render.
func (r *rewriter) effect(call *ast.CallExpr) (string, bool) {
	if parent := r.f.texts[r.source(call.Pos())]; textPlaces[parent] != "" {
		r.errorAt(call.Pos(), "an effect cannot stand "+textPlaces[parent])
		return "", false
	}
	value, apply := call.Args[0], call.Args[1]
	if _, ok := ast.Unparen(apply).(*ast.FuncLit); !ok {
		r.errorAt(apply.Pos(), "the function of Effect has to be a function literal, func(v T) { ... }")
		return "", false
	}
	compute, ok := r.translate(value)
	if !ok {
		return "", false
	}
	if !compute.Reactive {
		r.errorAt(value.Pos(), "this effect can never run: its value reads no state")
		return "", false
	}
	js, ok := r.translate(apply)
	if !ok {
		return "", false
	}
	text, ok := r.wrapped(apply, js)
	if !ok {
		return "", false
	}
	list := func(exprs []string) string { return "[]any{" + strings.Join(exprs, ", ") + "}" }
	return r.form("EffectRef", "", strconv.Quote(r.add(compute)), strconv.Quote(r.add(js)),
		"func() any { return "+r.followedText(value)+" }", text, list(compute.CaptureExprs), list(js.CaptureExprs)), true
}

// toggleKind describes Class or Style.
type toggleKind struct {
	what, attr, ref, part string          // Class, class, ClassRef, Toggle
	name, example, static string          // nouns and examples for errors
	value                 types.BasicKind // the type of a condition or value
	valid                 func(string) bool
	rule                  string
}

var (
	classToggles = toggleKind{"Class", "class", "ClassRef", "Toggle", "class name", "active", "card",
		types.Bool, render.ValidClassName,
		"a class name is printable ASCII without space, quotes, backtick, backslash and <"}
	styleToggles = toggleKind{"Style", "style", "StyleRef", "Prop", "property name", "width", "color: red",
		types.String, render.ValidProperty,
		"a property name holds lower-case letters, digits and hyphens and starts with a letter; a custom property is -- then letters of either case, digits, hyphens and underscores"}
)

// toggles rewrites Class(static, name, cond, ...) to ClassRef(ctx, static,
// Toggle(name, "ref", cond, captures...), ...) and Style(static, property,
// value, ...) to StyleRef(ctx, static, Prop(property, "ref", value,
// captures...), ...). A condition or value that reads no state gets an
// empty reference: the browser never changes it. The rules of rx are
// checked here, at the template, where the arguments are constants.
func (r *rewriter) toggles(call *ast.CallExpr, k toggleKind) (string, bool) {
	args := call.Args
	if len(args)%2 != 1 {
		r.errorAt(call.Pos(), k.what+" takes its static part, then pairs of a name and a value")
		return "", false
	}
	if !r.element(call, k) || !r.constantName(args[0], "static part of "+k.what, k.static) {
		return "", false
	}
	static := constant.StringVal(r.pkg.Info.Types[args[0]].Value)
	given := map[string]bool{}
	if k.attr == "class" {
		names, ok := render.StaticClasses(static)
		if !ok {
			r.errorAt(args[0].Pos(), "the static classes have to be distinct class names separated by single spaces; "+k.rule)
			return "", false
		}
		for _, n := range names {
			given[n] = true
		}
	} else if _, bad := render.StaticDeclarations(static); bad != "" {
		r.errorAt(args[0].Pos(), "static declaration "+strconv.Quote(bad)+" is not name: value with a lower-case or custom (--) property name and a value of letters, digits, space and . % # + _ - ( ) , with balanced parentheses, without url(")
		return "", false
	}
	parts := []string{"ctx", r.text(args[0])}
	for i := 1; i < len(args); i += 2 {
		p, ok := r.toggle(k, given, args[i], args[i+1])
		if !ok {
			return "", false
		}
		parts = append(parts, p)
	}
	if !r.ctx(call) {
		return "", false
	}
	return r.form(k.ref, "", parts...), true
}

// toggle returns one Toggle or Prop of a Class or Style call; given holds
// the names already used in the call.
func (r *rewriter) toggle(k toggleKind, given map[string]bool, name, value ast.Expr) (string, bool) {
	if !r.constantName(name, k.name, k.example) {
		return "", false
	}
	n := constant.StringVal(r.pkg.Info.Types[name].Value)
	switch {
	case !k.valid(n):
		r.errorAt(name.Pos(), strconv.Quote(n)+" is not a valid "+k.name+": "+k.rule)
		return "", false
	case given[n]:
		r.errorAt(name.Pos(), strconv.Quote(n)+" is given twice in this "+k.what)
		return "", false
	}
	given[n] = true
	if t := r.pkg.Info.Types[value].Type; !isBasic(t, k.value) {
		r.errorAt(value.Pos(), "this value has type "+types.TypeString(t, nil)+"; "+k.what+" takes a "+types.Typ[k.value].Name())
		return "", false
	}
	js, ok := r.translate(value, transpile.KeptIfReactive)
	if !ok {
		return "", false
	}
	text, ok := r.wrapped(value, js)
	if !ok {
		return "", false
	}
	args := []string{r.text(name), `""`, text}
	if js.Reactive {
		args[1] = strconv.Quote(r.add(js))
		args = append(args, js.CaptureExprs...)
	}
	return r.form(k.part, "", args...), true
}

// isBasic reports whether t is the basic type kind, or its untyped form.
func isBasic(t types.Type, kind types.BasicKind) bool {
	basic, ok := types.Unalias(t).(*types.Basic)
	if !ok {
		return false
	}
	switch basic.Kind() {
	case kind:
		return true
	case types.UntypedBool:
		return kind == types.Bool
	case types.UntypedString:
		return kind == types.String
	}
	return false
}

// element checks the element a Class or Style call is spread into: HTML
// keeps the first of two class or style attributes, so the element may have
// no other. The call has to be the spread itself, where the element is
// known; a value kept in a variable or passed to a component could land
// next to any attribute.
func (r *rewriter) element(call *ast.CallExpr, k toggleKind) bool {
	el := r.spread(call)
	if el == nil {
		r.errorAt(call.Pos(), k.what+" can only be spread directly into an element, as <div { "+k.what+"(...)... }>")
		return false
	}
	count := &el.style
	if k.attr == "class" {
		count = &el.class
	}
	*count++
	switch {
	case el.attrs[k.attr]:
		r.errorAt(call.Pos(), "<"+el.name+"> has a "+k.attr+" attribute of its own next to "+k.what+", which renders the whole attribute; put its content in the static part of "+k.what)
		return false
	case *count > 1:
		r.errorAt(call.Pos(), "<"+el.name+"> has a second "+k.what+"; one "+k.what+" takes every "+k.attr+" toggle of an element")
		return false
	}
	return true
}

// foreignSpreads checks, on an element with Class or Style, every spread
// that is not a marker call and every attribute whose name is computed:
// they could carry a class or style attribute of their own, and HTML keeps
// only the first. A computed name is refused. A templ.Attributes literal with
// constant names is checked here; any other value is wrapped in ref.Beside,
// which checks its names when the element renders. It returns the two
// insertions of each wrapper, which leave the edits inside the value alone.
func (r *rewriter) foreignSpreads() []edit {
	var edits []edit
	done := map[*element]bool{}
	for _, el := range r.f.spreads {
		if done[el] || el.class+el.style == 0 {
			continue
		}
		done[el] = true
		var managed []toggleKind
		if el.class > 0 {
			managed = append(managed, classToggles)
		}
		if el.style > 0 {
			managed = append(managed, styleToggles)
		}
		names := "" // the last arguments of Beside
		for _, k := range managed {
			names += ", " + strconv.Quote(k.attr)
		}
		refuse := func(p position, msg string) {
			r.errs = append(r.errs, r.templateError(parser.Position{Line: p.line, Col: p.col}, "<"+el.name+"> has "+msg))
		}
		for _, p := range el.computed {
			for _, k := range managed {
				refuse(p, k.what+", which renders the whole "+k.attr+" attribute, and this attribute's name is computed: it could be "+k.attr+" too; write the name, or set it on an element around it")
			}
		}
		for _, p := range el.spreads {
			if r.markers[p] {
				continue
			}
			e := r.spreadExpr(p)
			if e == nil {
				refuse(p, "Class or Style, and this spread could carry a class or style attribute of its own, which HTML would keep instead; spread only the forms of github.com/yspoof/templstack/rx here")
				continue
			}
			if r.literalNames(el, e, managed) {
				continue
			}
			start, end := r.offset(e.Pos()), r.offset(e.End())
			edits = append(edits, edit{start, start, refAlias + ".Beside(" + strconv.Quote(el.name) + ", "}, edit{end, end, names + ")"})
		}
	}
	return edits
}

// literalNames reports whether e is a templ.Attributes literal with
// constant names, and refuses each of them that is a managed attribute.
func (r *rewriter) literalNames(el *element, e ast.Expr, managed []toggleKind) bool {
	lit, ok := ast.Unparen(e).(*ast.CompositeLit)
	if !ok || !isNamed(r.pkg.Info.TypeOf(lit), templPath, "Attributes") {
		return false
	}
	all := true
	for _, elt := range lit.Elts {
		kv, ok := elt.(*ast.KeyValueExpr)
		if !ok {
			return false
		}
		name, named := r.constString(kv.Key)
		if !named {
			all = false
			continue
		}
		for _, k := range managed {
			if strings.EqualFold(name, k.attr) {
				r.errorAt(kv.Key.Pos(), "<"+el.name+"> has "+k.what+", which renders the whole "+k.attr+" attribute, and this spread writes "+strconv.Quote(name)+" too; put its content in the static part of "+k.what)
			}
		}
	}
	return all
}

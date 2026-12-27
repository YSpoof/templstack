package templgen

import (
	"cmp"
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"html"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/a-h/templ/parser/v2"

	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/internal/transpile"
	"github.com/yspoof/templstack/on"
	"github.com/yspoof/templstack/rx"
)

// nestedMarker is a marker call the rewrite rewrote: its marker, the
// generated form it wrote, and the table entries it added, in order, with
// their translations. A block's builder writes the marker in the browser
// from it.
type nestedMarker struct {
	m    marker
	text string
	refs []string
	js   []transpile.JS
}

// refForm returns the name of the generated form the rewrite wrote for the
// marker, without its type arguments: BindRef of templstackref.BindRef[T](.
func (m *nestedMarker) refForm() string {
	form, _, _ := strings.Cut(strings.TrimPrefix(m.text, refAlias+"."), "(")
	form, _, _ = strings.Cut(form, "[")
	return form
}

// attributes writes the attributes of element as templ's
// writeElementAttributes does.
func (bb *blockBuilder) attributes(element string, attrs []parser.Attribute) {
	for _, a := range attrs {
		if bb.stop != nil {
			return
		}
		switch a := a.(type) {
		case *parser.AttributeComment:
		case *parser.BoolConstantAttribute:
			if !bb.constantName(a.Key, a.Range.From) {
				return
			}
			bb.allow("element")
			bb.literal(" " + html.EscapeString(a.Key.String()))
		case *parser.ConstantAttribute:
			if !bb.constantName(a.Key, a.Range.From) {
				return
			}
			bb.allow("element")
			value := a.Value
			if strings.EqualFold(a.Key.String(), "class") {
				value = strings.Join(strings.Fields(value), " ")
			}
			quote := `"`
			if a.SingleQuote {
				quote = "'"
			}
			bb.literal(" " + html.EscapeString(a.Key.String()) + "=" + quote + value + quote)
		case *parser.BoolExpressionAttribute:
			if !bb.constantName(a.Key, a.Range.From) {
				return
			}
			bb.allow("boolAttribute")
			cond, _ := bb.js(bb.expr(a.Expression), true)
			bb.line("if (" + cond + ") o += " + transpile.Quote(" "+html.EscapeString(a.Key.String())) + ";")
		case *parser.ExpressionAttribute:
			bb.expressionAttribute(element, a)
		case *parser.ConditionalAttribute:
			bb.allow("conditionalAttribute")
			cond, _ := bb.js(bb.expr(a.Expression), true)
			bb.line("if (" + cond + ") {")
			bb.depth++
			bb.lazily(func() { bb.attributes(element, a.Then) })
			bb.depth--
			if len(a.Else) > 0 {
				bb.line("} else {")
				bb.depth++
				bb.lazily(func() { bb.attributes(element, a.Else) })
				bb.depth--
			}
			bb.line("}")
		case *parser.SpreadAttributes:
			bb.spread(element, a)
		default:
			bb.fail(bb.c.at, fmt.Sprintf("has an attribute %T", a))
		}
	}
}

// constantName reports whether key, of an attribute at at, is a constant
// name; a computed one stops the builder.
func (bb *blockBuilder) constantName(key parser.AttributeKey, at parser.Position) bool {
	_, ok := key.(parser.ConstantAttributeKey)
	if !ok {
		bb.fail(at, stopKey)
	}
	return ok
}

// expressionAttribute writes name={ expr } of element.
func (bb *blockBuilder) expressionAttribute(element string, a *parser.ExpressionAttribute) {
	key, ok := a.Key.(parser.ConstantAttributeKey)
	if !ok {
		bb.fail(a.Range.From, stopKey)
		return
	}
	context := templContext(element, key.Name)
	switch {
	case strings.EqualFold(key.Name, "class"):
		bb.classAttribute(key.Name, a)
		return
	case context == "style":
		bb.fail(a.Range.From, stopStyle)
		return
	case context != "default" && context != "url":
		bb.fail(a.Range.From, fmt.Sprintf(stopContext, context))
		return
	}
	bb.allow("attribute")
	expr := bb.expr(a.Expression)
	value, _ := bb.js(expr, true)
	text := bb.text(a.Expression, expr, value)
	if context == "url" && !isNamed(bb.r.pkg.Info.TypeOf(expr), templPath, "SafeURL") {
		text = "b.url(" + text + ")"
	}
	bb.literal(" " + html.EscapeString(key.Name) + "=\"")
	bb.write("b.esc(" + text + ")")
	bb.literal("\"")
}

// templContext is templ's classification of an attribute (Classify in
// internal/htmlattr of templ v0.3.1118): event, style, animation, srcdoc,
// srcset, url or default.
func templContext(element, attr string) string {
	element, attr = lowerASCII(element), lowerASCII(attr)
	switch {
	case strings.HasPrefix(attr, "on") || strings.HasPrefix(attr, "hx-on") || strings.HasPrefix(attr, "data-hx-on"):
		return "event"
	case attr == "style":
		return "style"
	case (element == "" || element == "set" || element == "animate") && slices.Contains([]string{"to", "from", "values", "by"}, attr):
		return "animation"
	}
	name := attr
	if after, ok := strings.CutPrefix(name, "data-"); ok {
		name = after
	} else if prefix, local, ok := strings.Cut(name, ":"); ok {
		if prefix == "xmlns" {
			return "url"
		}
		name = local
	}
	switch name {
	case "srcdoc":
		return "srcdoc"
	case "srcset", "imagesrcset":
		return "srcset"
	case "action", "archive", "background", "cite", "classid", "codebase", "data", "formaction",
		"href", "icon", "longdesc", "manifest", "poster", "profile", "src", "usemap", "xmlns":
		return "url"
	}
	if strings.Contains(name, "src") || strings.Contains(name, "uri") || strings.Contains(name, "url") {
		return "url"
	}
	return "default"
}

// lowerASCII lowers the ASCII letters of s only, as the HTML tokenizer does.
func lowerASCII(s string) string {
	return strings.Map(func(r rune) rune {
		if 'A' <= r && r <= 'Z' {
			return r + 'a' - 'A'
		}
		return r
	}, s)
}

// spread writes a spread attribute: a marker of the framework, attributes
// the builder makes (blockspread.go), or a form's (blockform.go).
func (bb *blockBuilder) spread(element string, a *parser.SpreadAttributes) {
	expr := bb.expr(a.Expression)
	call, _ := ast.Unparen(expr).(*ast.CallExpr)
	if m := bb.r.nested[call]; m != nil {
		bb.marker(element, m, call, a.Expression.Range.From)
		return
	}
	if bb.selectedMarkSpread(call) {
		return
	}
	if v, key, ok := bb.attributesValue(expr); ok {
		bb.allow(key)
		bb.write(v)
		return
	}
	what := cmp.Or(bb.attributesFuncStop(call), stopSpread)
	if call != nil {
		if sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr); ok {
			if s := bb.r.pkg.Info.Selections[sel]; s != nil && s.Kind() == types.MethodVal && isNamed(s.Recv(), uiPath, "Form") {
				bb.formSpread(call, sel, s.Recv(), a.Expression.Range.From)
				return
			}
		}
	}
	bb.fail(a.Expression.Range.From, what)
}

// marker writes the marker call m on element ("" for one at the place of a
// node), written at at in the template.
func (bb *blockBuilder) marker(element string, m *nestedMarker, call *ast.CallExpr, at parser.Position) {
	bb.tables(m)
	args := call.Args
	pos := call.Pos()
	entry := func(i int) string {
		return transpile.Quote(m.refs[i]) + ", " + bb.captureList(m.js[i], pos)
	}
	switch m.m.kind {
	case textKind:
		bb.allow("valueMarker")
		if len(m.refs) == 1 {
			bb.write("b.text(" + entry(0) + ")")
			return
		}
		v, _ := bb.js(args[0], false)
		bb.write("b.plain(" + v + ")")
	case attrKind:
		bb.attrPart(element, args[0], args[1], m, new(int), pos)
	case attrsKind:
		k := 0
		for i := 0; i+1 < len(args); i += 2 {
			bb.attrPart(element, args[i], args[i+1], m, &k, pos)
		}
	case onKind, wrapKind:
		if text := bb.handlerText(m, call, at); text != "" {
			bb.write(text)
		}
	case triggerKind:
		if text := bb.triggerText(m, call, at); text != "" {
			bb.write(text)
		}
	case classKind, styleKind:
		bb.toggles(m, call)
	case bindKind:
		bb.bind(m, call, at)
	case effectKind:
		bb.allow("effectKeep")
		scoped := ""
		if bb.effects {
			scoped = ", true" // the scopes around it are named (blockRender.js b.effect)
		}
		bb.write("b.effect(" + transpile.Quote(m.refs[0]) + ", " + transpile.Quote(m.refs[1]) + ", " + bb.captureList(m.js[0], pos) + ", " + bb.captureList(m.js[1], pos) + scoped + ")")
	case keepKind:
		bb.allow("effectKeep")
		bb.everyTarget(args...)
		names := make([]string, len(args))
		for i, a := range args {
			names[i] = constant.StringVal(bb.r.pkg.Info.Types[a].Value)
		}
		bb.write("b.keep(" + transpile.Quote(strings.Join(names, " ")) + ")")
	case derivedKind:
		bb.fail(at, stopDerived)
	case leaveKind:
		bb.guard(m, call, at)
	case optionKind:
		bb.allow("boundSelect")
		v, _ := bb.js(args[0], true)
		bb.write("b.option(" + v + ")")
	}
}

// attrPart writes the attribute of a marker's name and value; *k counts the
// marker's entries used so far.
func (bb *blockBuilder) attrPart(element string, name, value ast.Expr, m *nestedMarker, k *int, pos token.Pos) {
	bb.allow("valueMarker")
	bb.everyTarget(name)
	n := constant.StringVal(bb.r.pkg.Info.Types[name].Value)
	// The rewrite refused a name templ writes in another context than the
	// default and the URL one (attrProblem).
	url := strconv.FormatBool(templContext(element, n) == "url")
	js, ok := bb.translate(value)
	switch {
	case !ok:
	case js.Reactive: // the rewrite added a table entry for it
		bb.write("b.attr(" + transpile.Quote(n) + ", " + url + ", " + transpile.Quote(m.refs[*k]) + ", " + bb.captureList(m.js[*k], pos) + ")")
		*k++
	default:
		bb.write("b.attrValue(" + transpile.Quote(n) + ", " + url + ", " + bb.apply(js, value.Pos()) + ")")
	}
}

// handlerText returns the JavaScript of a handler of package on, or "" when
// it stops the builder.
func (bb *blockBuilder) handlerText(m *nestedMarker, call *ast.CallExpr, at parser.Position) string {
	bb.allow("handler")
	t, inner, mm := target(0), call, m.m
	if m.m.kind == wrapKind {
		t = m.m.target
		inner, _ = ast.Unparen(call.Args[0]).(*ast.CallExpr)
		id, _, _ := callee(nil, nil, inner.Fun)
		mm, _ = bb.r.marker(id)
	}
	kind := handlerKind(t)
	event, options := mm.event, inner.Args[1:]
	if event == "" {
		name, ok := bb.r.eventName(inner.Args[0])
		if !ok {
			bb.fail(at, eventStop(inner.Args[0]))
			return ""
		}
		bb.eventTarget(inner.Args[0])
		event, options = name, inner.Args[2:]
	}
	var texts []string
	switch m.refForm() {
	case "ActiveHandlerRef":
		texts = append(texts, "active")
	case "ServerEventRef":
		texts = append(texts, "server") // serverevent.go
	}
	for _, o := range options {
		texts = append(texts, bb.optionText(o, at))
	}
	field := event
	if len(texts) > 0 {
		text, err := render.HandlerOptionsText(kind, texts)
		if err != nil {
			bb.fail(at, fmt.Sprintf(stopMarker, "handler options the browser cannot write"))
		}
		field += "/" + text
	}
	return "b.on(" + transpile.Quote(kind) + ", " + transpile.Quote(field) + ", " + transpile.Quote(m.refs[0]) + ", " + bb.captureList(m.js[0], call.Pos()) + ")"
}

// triggerText returns the JavaScript of a trigger of package on (triggers),
// or "" when it stops the builder.
func (bb *blockBuilder) triggerText(m *nestedMarker, call *ast.CallExpr, at parser.Position) string {
	bb.allow("trigger")
	name := triggers[m.m.form]
	var texts []string
	if name == "interval" { // on.Interval(d, f) takes no options
		bb.everyTarget(call.Args[0])
		ns, _ := constant.Int64Val(constant.ToInt(bb.r.pkg.Info.Types[call.Args[0]].Value))
		ms, _ := render.IntervalText(time.Duration(ns))
		texts = append(texts, "every:"+ms)
	} else {
		for _, o := range call.Args[1:] {
			texts = append(texts, bb.optionText(o, at))
		}
	}
	field, err := render.TriggerField(name, texts)
	if err != nil {
		bb.fail(at, fmt.Sprintf(stopMarker, "trigger options the browser cannot write"))
	}
	return "b.on(\"t\", " + transpile.Quote(field) + ", " + transpile.Quote(m.refs[0]) + ", " + bb.captureList(m.js[0], call.Pos()) + ")"
}

// optionText returns the text of the option o of package on, which the
// rewrite checked: a variable, or a call with constant arguments.
func (bb *blockBuilder) optionText(o ast.Expr, at parser.Position) string {
	info := bb.r.pkg.Info
	switch x := ast.Unparen(o).(type) {
	case *ast.CallExpr:
		id, _, _ := callee(nil, nil, x.Fun)
		bb.everyTarget(x.Args...)
		args := make([]string, len(x.Args))
		for i, a := range x.Args {
			v := info.Types[a].Value
			if v == nil {
				bb.fail(at, fmt.Sprintf(stopMarker, "an option the browser cannot write"))
				return ""
			}
			args[i] = v.ExactString()
			if v.Kind() == constant.String {
				args[i] = constant.StringVal(v)
			}
		}
		switch id.Name {
		case "Debounce", "Throttle":
			ns, _ := strconv.ParseInt(args[0], 10, 64)
			if id.Name == "Debounce" {
				return on.Debounce(time.Duration(ns)).String()
			}
			return on.Throttle(time.Duration(ns)).String()
		case "Keys":
			return on.Keys(args...).String()
		}
	default:
		if v := bb.r.optionVar(x); v != nil {
			return strings.ToLower(v.Name()[:1]) + v.Name()[1:]
		}
	}
	bb.fail(at, fmt.Sprintf(stopMarker, "an option the browser cannot write"))
	return ""
}

// toggles writes Class or Style.
func (bb *blockBuilder) toggles(m *nestedMarker, call *ast.CallExpr) {
	bb.allow("toggles")
	args := call.Args
	bb.everyTarget(args[0])
	static := constant.StringVal(bb.r.pkg.Info.Types[args[0]].Value)
	fn, first := "b.classes(", ""
	if m.m.kind == classKind {
		names, _ := render.StaticClasses(static)
		first = strings.Join(names, " ")
	} else {
		fn = "b.styles("
		first, _ = render.StaticDeclarations(static)
	}
	k := 0
	var parts []string
	for i := 1; i+1 < len(args); i += 2 {
		bb.everyTarget(args[i])
		name := transpile.Quote(constant.StringVal(bb.r.pkg.Info.Types[args[i]].Value))
		js, ok := bb.translate(args[i+1])
		switch {
		case !ok:
		case js.Reactive: // the rewrite added a table entry for it
			parts = append(parts, "["+name+", "+transpile.Quote(m.refs[k])+", "+bb.captureList(m.js[k], call.Pos())+"]")
			k++
		default:
			parts = append(parts, "["+name+", null, "+bb.apply(js, args[i+1].Pos())+"]")
		}
	}
	bb.write(fn + transpile.Quote(first) + ", [" + strings.Join(parts, ", ") + "])")
}

// bind writes Bind or BindGroup in the form the rewrite chose.
func (bb *blockBuilder) bind(m *nestedMarker, call *ast.CallExpr, at parser.Position) {
	if m.m.form == "BindFieldRef" || m.m.form == "BindAtRef" {
		bb.fieldBind(m, call, at)
		return
	}
	bb.allow("bind")
	args := call.Args
	form, radio, options := "", "null", args[1:]
	switch m.refForm() {
	case "OpenRef":
		form = "open"
	case "BindRef":
		form = "value"
		if bb.r.boolSignal(args[0]) {
			form = "checked"
		}
	case "BindContentRef":
		form = "content"
	case "BindGroupRef":
		form = "group"
		radio, _ = bb.js(args[1], false)
		options = nil
	default:
		id, _, _ := callee(nil, nil, call.Fun)
		bb.fail(at, fmt.Sprintf(stopMarker, id.Name))
		return
	}
	option := bb.bindOption(options, at)
	s, _ := bb.js(args[0], false)
	bb.write("b.bind(" + transpile.Quote(form) + ", " + s + ", " + radio + ", " + transpile.Quote(option) + ")")
}

// bindOption returns the text of the option of a binding among options, the
// arguments after its signal or its field: "" for none. One the generator
// cannot read (bindOptionText) stops the builder: the server writes the text
// of whatever value the expression gives at render.
func (bb *blockBuilder) bindOption(options []ast.Expr, at parser.Position) string {
	if len(options) == 0 {
		return ""
	}
	if text, ok := bindOptionText(bb.r.pkg.Info, options[0]); ok && len(options) == 1 {
		bb.everyTarget(options[0])
		return text
	}
	bb.fail(at, fmt.Sprintf(stopMarker, "a binding option the browser cannot write"))
	return ""
}

// bindOptionText returns the text of the option o of a binding, that of
// rx.Lazy, of rx.Debounce(d), d a constant, or of rx.BindOption{}; false for
// any other expression, whose value only the server knows.
func bindOptionText(info *types.Info, o ast.Expr) (string, bool) {
	switch x := ast.Unparen(o).(type) {
	case *ast.CallExpr:
		if rxCall(info, x) == "Debounce" && len(x.Args) == 1 {
			if v := info.Types[x.Args[0]].Value; v != nil {
				ns, _ := constant.Int64Val(constant.ToInt(v))
				return rx.Debounce(time.Duration(ns)).String(), true
			}
		}
	case *ast.CompositeLit:
		return "", isRxNamed(info.TypeOf(x), "BindOption")
	default:
		if v, ok := info.Uses[nameIn(o)].(*types.Var); ok && v.Pkg() != nil && v.Pkg().Path() == rxPath && v.Parent() == v.Pkg().Scope() && v.Name() == "Lazy" {
			return rx.Lazy.String(), true
		}
	}
	return "", false
}

func isIdent(e ast.Expr, name string) bool {
	id, ok := ast.Unparen(e).(*ast.Ident)
	return ok && id.Name == name
}

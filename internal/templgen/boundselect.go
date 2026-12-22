package templgen

import (
	"cmp"
	"go/ast"
	"go/token"
	"go/types"
	"html"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/a-h/templ/parser/v2"
)

// A bound select shows its value (docs/bindings.md, "A bound select or
// textarea"): the implicit pass makes every option it sees inside a select
// bound by Bind, BindAt, BindField or a form's Field (through if, for,
// switch, optgroup and the children given to a component) mark itself
// selected when it holds the select's value, on the server and in the
// browser alike:
//
//	value={ expr }          becomes  { templstackrx.OptionValue(expr)... }
//	value="text"            gets     { templstackref.OptionSelectedRef(ctx, "text")... } after it
//	<option>text</option>   gets     { templstackref.OptionTextRef(ctx, "text")... } last
//	<option>{ expr }</option>        { templstackref.OptionTextRef(ctx, expr)... } last
//
// An option with a value attribute compares it as written; one without
// compares its text, stripped and collapsed as HTML does.
//
// and writes {{ templstackref.OpenSelectRef(ctx) }} before the select's
// children and {{ templstackref.CloseSelectRef(ctx) }} after them, between
// which the render's state (render.Context.Bound) holds the value the
// binding recorded. A multiple select with a form's Field, written
// multiple outside a condition, gets
// {{ templstackref.OpenMultipleRef(ctx, disabled) }} instead: its options
// mark every text sent, and the selected their author writes, given
// { templstackref.MultipleInitialRef(ctx, on, disabled)... }, stays while
// no outcome shows, or the option is disabled; disabled is the condition of
// the select's own disabled (implicitPass.disabled), read only when an
// option writes selected of its own, else false. A bound textarea whose template
// writes no content gets { templstackref.BoundTextRef(ctx) }: the value,
// once, as text. An option
// a component makes is the component's: it writes OptionValue itself.

// insertColumn is where the source map places the code the pass inserts:
// beyond prefixColumn's range, a column of its own for each insertion.
const insertColumn = 2 * prefixColumn

// The selects whose options the pass marks: one bound by a binding; one
// with a form's Field and no binding, whose options keep the selected their
// author writes, the form's initial value, until a submission sent one
// (OptionInitialRef); and a multiple one with a form's Field and no
// binding, whose options keep it until the page shows an outcome of the
// form, which marks every option sent (OpenMultipleRef).
const (
	boundSelect = 1 + iota
	formSelect
	formMultiple
)

// selectKind returns which select the element n is whose options the pass
// marks, or 0: none, also a multiple one with a binding, which does not
// take it, or whose multiple is written by a condition.
func (p *implicitPass) selectKind(n *parser.Element) int {
	switch {
	case !strings.EqualFold(n.Name, "select"):
		return 0
	case hasAttr(n.Attributes, "multiple"):
		if slices.ContainsFunc(n.Attributes, plainMultiple) && !p.binds(n.Attributes) && p.formField(n.Attributes) {
			return formMultiple
		}
	case p.binds(n.Attributes):
		return boundSelect
	case p.formField(n.Attributes):
		return formSelect
	}
	return 0
}

// selectAttrs returns the attributes of the element n, a select, as the
// template writes them, before the pass makes a reactive one a spread: what
// the disabled of a form's multiple select is read from (boundContent);
// nil for another element.
func selectAttrs(n *parser.Element) []parser.Attribute {
	if !strings.EqualFold(n.Name, "select") {
		return nil
	}
	return slices.Clone(n.Attributes)
}

// plainMultiple reports whether a writes multiple always: multiple, or
// multiple="…", outside a condition.
func plainMultiple(a parser.Attribute) bool {
	switch a.(type) {
	case *parser.BoolConstantAttribute, *parser.ConstantAttribute:
		return attrName(a) == "multiple"
	}
	return false
}

// formField reports whether attrs spread the Field of a ui.Form.
func (p *implicitPass) formField(attrs []parser.Attribute) bool {
	for _, a := range attrs {
		spread, ok := a.(*parser.SpreadAttributes)
		if !ok {
			continue
		}
		expr, _, _ := p.goExpr(spread.Expression)
		call, ok := ast.Unparen(expr).(*ast.CallExpr)
		if !ok {
			continue
		}
		if sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr); ok {
			if s := p.info.Selections[sel]; s != nil && s.Kind() == types.MethodVal && s.Obj().Name() == "Field" && isNamed(s.Recv(), uiPath, "Form") {
				return true
			}
		}
	}
	return false
}

// boundContent writes what the binding of the element n, a select of kind
// (selectKind) or else, adds to its children, once the pass went through
// them: the open and the close of a bound select, a form's multiple one's
// with the condition of its disabled, read from attrs, its attributes as
// written, when initials, some option of it writes selected of its own
// (MultipleInitialRef), else false; the value of a bound textarea without
// content, and one line feed before the content of one with content, which
// the HTML parser drops after <textarea>, so a content that starts with a
// line break keeps it.
func (p *implicitPass) boundContent(n *parser.Element, kind int, attrs []parser.Attribute, initials bool) {
	switch {
	case kind != 0:
		open := &parser.GoCode{Expression: p.atElement(n, refAlias+".OpenSelectRef(ctx)")}
		if kind == formMultiple {
			disabled := "false"
			if initials {
				disabled, _ = p.disabled(attrs)
			}
			open = &parser.GoCode{Expression: p.inserted(n.Range.From, refAlias+".OpenMultipleRef(ctx, "+cmp.Or(disabled, "false")+")")}
		}
		end := &parser.GoCode{Expression: p.atElement(n, refAlias+".CloseSelectRef(ctx)")}
		n.Children = append(append([]parser.Node{open}, n.Children...), end)
	case !strings.EqualFold(n.Name, "textarea") || !p.binds(n.Attributes) && !p.formField(n.Attributes):
	case isEmpty(n.Children):
		n.Children = []parser.Node{&parser.StringExpression{Expression: p.atElement(n, refAlias+".BoundTextRef(ctx)")}}
	default:
		n.Children = append([]parser.Node{&parser.Text{Value: "\n"}}, n.Children...)
		p.edited = true
	}
}

// atElement returns the expression code, which the pass adds as a child of
// the element n, placed at the element: the builder knows it by its code
// (boundLines), and an error in it is the element's.
func (p *implicitPass) atElement(n *parser.Element, code string) parser.Expression {
	p.refs = true
	return parser.Expression{Value: code, Range: parser.Range{From: n.Range.From, To: n.Range.From}}
}

// isEmpty reports whether nodes write nothing but white space.
func isEmpty(nodes []parser.Node) bool {
	for _, n := range nodes {
		if t, ok := n.(*parser.Text); ok && strings.TrimSpace(t.Value) == "" {
			continue
		}
		if !isWhitespace(n) {
			return false
		}
	}
	return true
}

// inserted returns the expression code, which the pass adds on the element
// starting at at, on a column of its own that no template line reaches:
// the builder finds its Go there (findExpr).
func (p *implicitPass) inserted(at parser.Position, code string) parser.Expression {
	p.refs = true
	p.insertions++
	from := parser.Position{Index: at.Index, Line: at.Line, Col: insertColumn + uint32(p.insertions)<<12}
	to := from
	to.Col += uint32(len(code))
	return parser.Expression{Value: code, Range: parser.Range{From: from, To: to}}
}

// option makes the element n, an option of the bound select the pass is
// in, mark itself selected (see above). In a form's select the selected its
// author writes is the initial value (initial), moved last, after the mark:
// an option both initial and marked writes selected once; in a form's
// multiple select it keeps it while the option or the select is disabled
// (MultipleInitialRef), the option's disabled, as a checkbox's, its own
// (disabled), the select's evaluated as the select opens. It reports
// selected written by the author in a select bound by a binding, a value
// the generator cannot follow, and an option without a value whose text is
// not one text or one { expr }; an option that spreads OptionValue is its
// author's.
func (p *implicitPass) option(n *parser.Element) {
	if p.inSelect == 0 || !strings.EqualFold(n.Name, "option") {
		return
	}
	if p.inSelect == formSelect || p.inSelect == formMultiple {
		rest, initials := splitAttr(n.Attributes, "selected")
		switch {
		case p.inSelect == formSelect:
			p.initial(initials, "selected", "OptionInitialRef", "")
		case len(initials) > 0:
			p.initials++
			if disabled, ok := p.disabled(n.Attributes); ok {
				p.initial(initials, "selected", "MultipleInitialRef", ", "+disabled)
			}
		}
		n.Attributes = rest
		defer func() { n.Attributes = append(n.Attributes, initials...) }()
	}
	value, ok := -1, true
	for i, a := range n.Attributes {
		c, conditional := a.(*parser.ConditionalAttribute)
		name := attrName(a)
		selected := name == "selected" || conditional && hasAttr([]parser.Attribute{c}, "selected")
		switch {
		case name == "value":
			value = i
		case conditional && hasAttr([]parser.Attribute{c}, "value"):
			p.templError(c.Range.From, "an option of "+markedSelect+" writes its value once, outside a condition")
			ok = false
		case selected:
			p.templError(attrStart(a), removeSelected)
			ok = false
		case name == "":
			if s, spread := a.(*parser.SpreadAttributes); spread {
				if expr, _, _ := p.goExpr(s.Expression); rxCall(p.info, expr) == "OptionValue" {
					return
				}
			}
		}
	}
	if !ok {
		return
	}
	if value < 0 {
		if mark, ok := p.textMark(n); ok {
			n.Attributes = append(n.Attributes, mark)
		}
		return
	}
	switch a := n.Attributes[value].(type) {
	case *parser.ExpressionAttribute:
		expr, start, end := p.goExpr(a.Expression)
		if expr == nil || !p.optionType(expr) {
			return
		}
		if p.inBlock == 0 && p.readsState(expr) {
			p.warn(a.Expression, rendersOnce+"; an option's value in "+markedSelect+" is written once: to follow the state, write the options in a block inside the select, a for over the signal's list")
		}
		n.Attributes[value] = &parser.SpreadAttributes{Expression: p.wrap(a.Expression, rxAlias+".OptionValue(", start, end), Range: a.Range}
	case *parser.ConstantAttribute:
		n.Attributes = insertAttr(n.Attributes, value+1, p.mark(a.Range.From, "OptionSelectedRef", strconv.Quote(attrValue(a.Value))))
	case *parser.BoolConstantAttribute:
		n.Attributes = insertAttr(n.Attributes, value+1, p.mark(a.Range.From, "OptionSelectedRef", `""`))
	default:
		p.templError(attrStart(a), "an option of "+markedSelect+" writes its value as value=\"text\" or value={ expr }")
	}
}

// initial makes each attribute name among attrs, selected or checked, also
// inside a conditional attribute, the author's initial value of a form's
// select, radio group or checkbox: the spread of form, OptionInitialRef,
// CheckedInitialRef or CheckboxInitialRef, with more, its arguments after
// the condition, which decides whether to write it, its condition
// evaluated once.
func (p *implicitPass) initial(attrs []parser.Attribute, name, form, more string) {
	for i, a := range attrs {
		if c, ok := a.(*parser.ConditionalAttribute); ok {
			p.initial(c.Then, name, form, more)
			p.initial(c.Else, name, form, more)
			continue
		}
		if attrName(a) != name {
			continue
		}
		on := "true"
		if b, ok := a.(*parser.BoolExpressionAttribute); ok {
			_, start, end := p.goExpr(b.Expression)
			on = b.Expression.Value[start:end]
		}
		e := p.inserted(attrStart(a), refAlias+"."+form+"(ctx, "+on+more+")")
		attrs[i] = &parser.SpreadAttributes{Expression: e, Range: e.Range}
	}
}

// splitAttr returns attrs without the attributes that write name, also
// inside a conditional attribute that writes no value (its element reports
// that one), and those.
func splitAttr(attrs []parser.Attribute, name string) (rest, written []parser.Attribute) {
	for _, a := range attrs {
		if one := []parser.Attribute{a}; hasAttr(one, name) && !hasAttr(one, "value") {
			written = append(written, a)
		} else {
			rest = append(rest, a)
		}
	}
	return rest, written
}

// checked makes the checked its author writes on the element n, a radio
// or a checkbox with a form's Field and no binding, the initial value of
// the field: moved last, after Field's attributes. A radio's is written
// while the render knows no text sent for the field (CheckedInitialRef):
// once one was sent only the radio that holds it is checked, none for a
// text no radio holds. A checkbox's is written while the page shows no
// outcome of the form, or when the box is written disabled
// (CheckboxInitialRef): once it shows one a box is checked as sent, and one
// the visitor unchecked sent nothing.
func (p *implicitPass) checked(n *parser.Element) {
	typ := inputType(n.Attributes)
	if !strings.EqualFold(n.Name, "input") || typ != "radio" && typ != "checkbox" || !p.formField(n.Attributes) || p.binds(n.Attributes) {
		return
	}
	rest, initials := splitAttr(n.Attributes, "checked")
	if len(initials) == 0 {
		return
	}
	// disabled reads every attribute: one written inside the conditional
	// that writes checked is inside a condition too.
	if typ == "radio" {
		p.initial(initials, "checked", "CheckedInitialRef", "")
	} else if disabled, ok := p.disabled(n.Attributes); ok {
		p.initial(initials, "checked", "CheckboxInitialRef", ", "+disabled)
	}
	n.Attributes = append(rest, initials...)
}

// disabled returns the Go of the condition on which attrs write disabled,
// a checkbox's beside its own checked and a form's Field, or an option's
// with selected of its own in a form's multiple select, or that select's:
// "false" without one, "true" for disabled, cond for disabled?={ cond }, evaluated again,
// so without a call (twiceSafe). It reports
// disabled inside a conditional attribute and another condition. A
// disabled a spread writes is not seen: the box counts as enabled.
func (p *implicitPass) disabled(attrs []parser.Attribute) (string, bool) {
	cond := "false"
	for _, a := range attrs {
		switch a := a.(type) {
		case *parser.ConditionalAttribute:
			if hasAttr([]parser.Attribute{a}, "disabled") {
				p.templError(a.Range.From, disabledOwner+" writes disabled outside a condition: disabled?={ cond }")
				return "", false
			}
		case *parser.BoolExpressionAttribute:
			if attrName(a) != "disabled" {
				continue
			}
			expr, start, end := p.goExpr(a.Expression)
			if expr == nil || !twiceSafe(p.info, expr) {
				p.templError(a.Range.From, disabledOwner+` evaluates the condition of disabled?={ cond } twice, so it calls nothing there: write {{ ro := can(ctx, "edit") }} before the element and disabled?={ ro }`)
				return "", false
			}
			cond = a.Expression.Value[start:end]
		default:
			if attrName(a) == "disabled" {
				cond = "true"
			}
		}
	}
	return cond, true
}

// inputType returns the constant type attrs write, in lower case, or "".
func inputType(attrs []parser.Attribute) string {
	for _, a := range attrs {
		if c, ok := a.(*parser.ConstantAttribute); ok && attrName(c) == "type" {
			return strings.ToLower(c.Value)
		}
	}
	return ""
}

// textMark returns the mark of the option n without a value attribute,
// whose value is its text: one text, or one { expr }, or none.
func (p *implicitPass) textMark(n *parser.Element) (parser.Attribute, bool) {
	var children []parser.Node
	for _, c := range n.Children {
		if !isWhitespace(c) {
			children = append(children, c)
		}
	}
	if len(children) == 0 {
		return p.mark(n.Range.From, "OptionTextRef", `""`), true
	}
	if len(children) == 1 {
		switch c := children[0].(type) {
		case *parser.Text:
			return p.mark(n.Range.From, "OptionTextRef", strconv.Quote(html.UnescapeString(c.Value))), true
		case *parser.StringExpression:
			expr, start, end := p.goExpr(c.Expression)
			if expr != nil && !twiceSafe(p.info, expr) {
				p.errorAt(expr.Pos(), "an option of "+markedSelect+" without a value attribute evaluates its text twice, for its mark and as text, so the text calls nothing: write {{ t := label(c) }} before the option and { t } as its text, or value={ … }")
				return nil, false
			}
			if expr != nil && p.optionType(expr) {
				return p.mark(n.Range.From, "OptionTextRef", c.Expression.Value[start:end]), true
			}
			return nil, false
		}
	}
	p.templError(n.Range.From, "an option of "+markedSelect+" whose text is more than one text or one { expr } needs a value attribute: value=\"text\" or value={ expr }")
	return nil, false
}

// inputStream normalises newlines and NULs as the browser's input stream
// and attribute value states do.
var inputStream = strings.NewReplacer("\r\n", "\n", "\r", "\n", "\x00", "\uFFFD")

// attrValue returns the text of the attribute value raw as the browser
// reads it: html.UnescapeString's, but for the rule of attributes, by which
// a named reference without its ; followed by = or an ASCII letter or digit
// stays as written (&copy=2, &copy2, &notit;). The input stream's CRLF and
// CR are LF and a NUL is U+FFFD before that, as in the browser's tokenizer.
// A numeric reference out of Unicode's range (&#4294967361;) may decode
// otherwise than in browsers: left as Go's decoder reads it.
func attrValue(raw string) string {
	raw = inputStream.Replace(raw)
	var b strings.Builder
	for i := 0; i < len(raw); i++ {
		if raw[i] != '&' {
			b.WriteByte(raw[i])
			continue
		}
		j := i + 1
		for j < len(raw) && isAlnum(raw[j]) {
			j++
		}
		name, next := raw[i+1:j], byte(0)
		if j < len(raw) {
			next = raw[j]
		}
		// A whole reference with its ; is decoded; else the longest legacy
		// one is, one character, unless a letter, a digit or = follows it.
		legacy := html.UnescapeString("&" + name)
		_, size := utf8.DecodeRuneInString(legacy)
		whole := next == ';' && !strings.HasSuffix(html.UnescapeString("&"+name+";"), ";")
		if !whole && legacy != "&"+name && (len(legacy) > size || next == '=') {
			b.WriteString("&amp;")
			continue
		}
		b.WriteByte('&')
	}
	return html.UnescapeString(b.String())
}

// isAlnum reports an ASCII letter or digit.
func isAlnum(c byte) bool {
	return 'a' <= c && c <= 'z' || 'A' <= c && c <= 'Z' || '0' <= c && c <= '9'
}

// twiceSafe reports whether evaluating expr twice gives the same value and
// does nothing: it calls nothing, receives from no channel and makes no
// function. A constant, an identifier, a selector, an operator other than
// a receive, an index, a dereference or a conversion to a basic type, over
// operands that are such, in parentheses or not.
func twiceSafe(info *types.Info, expr ast.Expr) bool {
	expr = ast.Unparen(expr)
	if info.Types[expr].Value != nil {
		return true
	}
	switch x := expr.(type) {
	case *ast.Ident, *ast.BasicLit:
		return true
	case *ast.SelectorExpr:
		return twiceSafe(info, x.X)
	case *ast.UnaryExpr:
		return x.Op != token.ARROW && twiceSafe(info, x.X)
	case *ast.BinaryExpr:
		return twiceSafe(info, x.X) && twiceSafe(info, x.Y)
	case *ast.IndexExpr:
		return twiceSafe(info, x.X) && twiceSafe(info, x.Index)
	case *ast.StarExpr:
		return twiceSafe(info, x.X)
	case *ast.CallExpr:
		fun := info.Types[x.Fun]
		if !fun.IsType() || len(x.Args) != 1 {
			return false
		}
		_, basic := fun.Type.Underlying().(*types.Basic)
		return basic && twiceSafe(info, x.Args[0])
	}
	return false
}

// optionType reports whether expr, an option's value, is of a type whose
// text the binding compares: a string or an int, or a type based on one,
// without a String or Error method; it reports any other.
func (p *implicitPass) optionType(expr ast.Expr) bool {
	t := p.info.TypeOf(expr)
	if basic, ok := types.Unalias(t).Underlying().(*types.Basic); ok && !types.Implements(t, stringer) && !types.Implements(t, errorType) {
		switch basic.Kind() {
		case types.String, types.Int, types.UntypedString, types.UntypedInt:
			return true
		}
	}
	p.errorAt(expr.Pos(), "the value of an option of "+markedSelect+" has type "+types.TypeString(t, nil)+": write a string or an int, whose text the select compares: value={ int(v) } for another integer type, a string you format for any other")
	return false
}

// mark returns the spread of form, OptionSelectedRef or OptionTextRef,
// that writes selected on an option whose value is the Go expression
// value, at the option at at.
func (p *implicitPass) mark(at parser.Position, form, value string) parser.Attribute {
	e := p.inserted(at, refAlias+"."+form+"(ctx, "+value+")")
	return &parser.SpreadAttributes{Expression: e, Range: e.Range}
}

// insertAttr returns attrs with a inserted at i.
func insertAttr(attrs []parser.Attribute, i int, a parser.Attribute) []parser.Attribute {
	return append(attrs[:i], append([]parser.Attribute{a}, attrs[i:]...)...)
}

// hasAttr reports whether attrs write the attribute name, also inside a
// conditional attribute.
func hasAttr(attrs []parser.Attribute, name string) bool {
	for _, a := range attrs {
		if attrName(a) == name {
			return true
		}
		if c, ok := a.(*parser.ConditionalAttribute); ok && (hasAttr(c.Then, name) || hasAttr(c.Else, name)) {
			return true
		}
	}
	return false
}

// attrName returns the constant name of a, in lower case, or "" for a
// spread, a conditional attribute and a name computed at run time.
func attrName(a parser.Attribute) string {
	var key parser.AttributeKey
	switch a := a.(type) {
	case *parser.ConstantAttribute:
		key = a.Key
	case *parser.BoolConstantAttribute:
		key = a.Key
	case *parser.ExpressionAttribute:
		key = a.Key
	case *parser.BoolExpressionAttribute:
		key = a.Key
	}
	if k, ok := key.(parser.ConstantAttributeKey); ok {
		return strings.ToLower(k.Name)
	}
	return ""
}

// attrStart returns where the attribute a starts in the template.
func attrStart(a parser.Attribute) parser.Position {
	switch a := a.(type) {
	case *parser.ConstantAttribute:
		return a.Range.From
	case *parser.BoolConstantAttribute:
		return a.Range.From
	case *parser.ExpressionAttribute:
		return a.Range.From
	case *parser.BoolExpressionAttribute:
		return a.Range.From
	case *parser.ConditionalAttribute:
		return a.Range.From
	}
	return parser.Position{}
}

// templError reports msg at at, a position in the template.
func (p *implicitPass) templError(at parser.Position, msg string) {
	p.errs = append(p.errs, Error{File: p.f.templPath, Line: int(at.Line) + 1, Column: int(at.Col) + 1, Msg: msg})
}

// removeSelected is the error for selected written on an option of a bound
// select.
const removeSelected = "remove selected from this option: the binding of its select marks the option whose value the select holds"

// disabledOwner names the elements whose disabled the generator evaluates
// again (implicitPass.disabled), and markedSelect the selects whose options
// it marks.
const (
	disabledOwner = "a checkbox with checked of its own, or an option with selected of its own and its multiple select, with a form's Field,"
	markedSelect  = "a select with a binding or a form's Field"
)

// boundLines are the builder's JavaScript of the nodes the implicit pass
// inserts, by their code: the open and the close of a bound select, the
// content of a bound textarea.
var boundLines = map[string]string{
	refAlias + ".OpenSelectRef(ctx)":  "b.openSelect();",
	refAlias + ".CloseSelectRef(ctx)": "b.closeSelect();",
	refAlias + ".BoundTextRef(ctx)":   "o += b.esc(b.boundText());",
}

// boundNode writes n when the implicit pass inserted it, and reports
// whether it did.
func (bb *blockBuilder) boundNode(n parser.Node) bool {
	var code string
	switch n := n.(type) {
	case *parser.GoCode:
		code = n.Expression.Value
	case *parser.StringExpression:
		code = n.Expression.Value
	}
	line, ok := boundLines[code]
	if n, multiple := n.(*parser.GoCode); multiple && strings.HasPrefix(code, refAlias+".OpenMultipleRef(") {
		line, ok = bb.openMultiple(n), true
	}
	if ok {
		bb.allow("boundSelect")
		bb.line(line)
	}
	return ok
}

// openMultiple returns the builder's line of OpenMultipleRef, the open of a
// multiple select with a form's Field, n: its disabled condition evaluated.
func (bb *blockBuilder) openMultiple(n *parser.GoCode) string {
	disabled := "false"
	if list := bb.r.goStatements(n); len(list) == 1 {
		if s, ok := list[0].(*ast.ExprStmt); ok {
			if call, ok := s.X.(*ast.CallExpr); ok && len(call.Args) == 2 {
				disabled, _ = bb.js(call.Args[1], true)
			}
		}
	}
	return "b.openMultiple(" + disabled + ");"
}

// markMethods are the builder's methods of the marks the implicit pass
// writes on an option, by their form.
var markMethods = map[string]string{"OptionSelectedRef": "b.optionSelected", "OptionTextRef": "b.optionText", "OptionInitialRef": "b.optionInitial", "MultipleInitialRef": "b.multipleInitial", "CheckedInitialRef": "b.checkedInitial", "CheckboxInitialRef": "b.checkboxInitial"}

// selectedMarkSpread writes the spread of a mark the implicit pass wrote on
// an option, call, and reports whether it is one.
func (bb *blockBuilder) selectedMarkSpread(call *ast.CallExpr) bool {
	if call == nil {
		return false
	}
	sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if !ok || markMethods[sel.Sel.Name] == "" {
		return false
	}
	if fn, ok := bb.r.pkg.Info.Uses[sel.Sel].(*types.Func); !ok || !isFuncOf(fn, refPath) {
		return false
	}
	bb.allow("boundSelect")
	var args []string
	for _, a := range call.Args[1:] {
		v, _ := bb.js(a, true)
		args = append(args, v)
	}
	bb.write(markMethods[sel.Sel.Name] + "(" + strings.Join(args, ", ") + ")")
	return true
}

// optionValue returns the generated form of OptionValue, spread directly on
// an option that writes no value or selected of its own.
func (r *rewriter) optionValue(call *ast.CallExpr, typeArgs string) (string, bool) {
	el := r.spread(call)
	if el == nil || el.name != "option" {
		r.errorAt(call.Pos(), "OptionValue is spread directly on an option: <option { OptionValue(v)... }>")
		return "", false
	}
	for _, name := range []string{"value", "selected"} {
		if el.attrs[name] {
			r.errorAt(call.Pos(), "the option takes its "+name+" from OptionValue: remove the "+name+" attribute")
			return "", false
		}
	}
	if !r.ctx(call) {
		return "", false
	}
	return r.form("OptionValueRef", typeArgs, "ctx", r.text(call.Args[0])), true
}

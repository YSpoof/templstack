package templgen

import (
	"strconv"
	"strings"

	"github.com/a-h/templ/parser/v2"

	"github.com/yspoof/templstack/internal/render"
)

// tree walks the template's tree once: it records the element around each @
// call and each spread attribute, for the checks the marker rewrite makes,
// and reports attributes written with the framework's reserved prefix.
func (f *file) tree() {
	for _, n := range f.t.Nodes {
		if h, ok := n.(*parser.HTMLTemplate); ok {
			f.walk(h.Children, "", ancestry{})
		}
	}
}

// ancestry tells what encloses a node in its file: an element, and a head.
type ancestry struct{ element, head bool }

// walk visits nodes whose nearest enclosing element is parent, and whose
// elements up holds, in this file. Control flow
// is not an element in the page, so its children keep the parent; the
// children of a component call land wherever the component puts them, which
// is unknown here, except for the generator's own PlainChildren. Everything
// inside a plain element such as <textarea> or <title> is text to the
// browser, so their descendants keep them as parent.
//
// A <noscript> that has an element around it in this file, none of them a
// <head>, is reported: client navigation parses the next page with scripting
// off and loads a page whose body holds one as a document. One with no
// element around it is the top of a component, which may be placed in a head.
func (f *file) walk(nodes []parser.Node, parent string, up ancestry) {
	for _, n := range nodes {
		switch n := n.(type) {
		case *parser.Element:
			el := newElement(n.Name)
			el.node = n
			f.attributes(el, n.Attributes, false)
			name := strings.ToLower(n.Name)
			if name == "noscript" && up.element && !up.head {
				f.warns = append(f.warns, Error{
					File: f.templPath, Line: int(n.NameRange.From.Line) + 1, Column: int(n.NameRange.From.Col),
					Msg: noscriptInBody,
				})
			}
			if plainElements[parent] {
				name = parent
			}
			f.walk(n.Children, name, ancestry{element: true, head: up.head || name == "head"})
		case *parser.RawElement:
			f.attributes(newElement(n.Name), n.Attributes, false)
		case *parser.ScriptElement:
			f.attributes(newElement("script"), n.Attributes, false)
		case *parser.TemplElementExpression:
			f.ariaAttributes(n.Expression)
			// @Text(expr) is a component call without children.
			f.texts[at(n.Expression.Range.From)] = parent
			if n.Expression.Value == plainChildren {
				f.walk(n.Children, parent, up)
				continue
			}
			f.walk(n.Children, "", up)
		case *parser.CallTemplateExpression:
			f.texts[at(n.Expression.Range.From)] = parent
		case *parser.IfExpression:
			f.walk(n.Then, parent, up)
			for _, elseIf := range n.ElseIfs {
				f.walk(elseIf.Then, parent, up)
			}
			f.walk(n.Else, parent, up)
		case *parser.ForExpression:
			f.walk(n.Children, parent, up)
		case *parser.SwitchExpression:
			for _, c := range n.Cases {
				f.walk(c.Children, parent, up)
			}
		}
	}
}

// noscriptInBody is the warning for a <noscript> outside <head>.
const noscriptInBody = "a <noscript> element outside <head> makes every navigation to this page load the whole document; put it in <head> or leave it out (docs/navigation.md)"

// element is what the checks of spread attributes need to know about the
// element they stand on.
type element struct {
	name string // in lower case
	// node is the element in the template, nil for a raw element or a
	// script.
	node  *parser.Element
	attrs map[string]bool // the names of its other attributes, in lower case
	// fixed are those of attrs written whatever the data: not inside a
	// conditional attribute, and not name?={ ... }.
	fixed map[string]bool
	// values are the values of the first of its fixed attributes of each
	// name, as Go source: a quoted constant, `""` for one without a value,
	// or the expression as written.
	values map[string]string
	// exprs are those of values written as { expr }, as templ parsed them.
	exprs map[string]parser.Expression
	// spreads are where the Go code of its spread attributes starts in the
	// template.
	spreads []position
	// conditional are those of spreads written inside a conditional
	// attribute.
	conditional []position
	// computed are where its attribute names computed at run time start.
	computed []position
	// class and style count the Class and Style spreads the rewrite met.
	class, style int
}

func newElement(name string) *element {
	return &element{name: strings.ToLower(name), attrs: map[string]bool{}, fixed: map[string]bool{}, values: map[string]string{}, exprs: map[string]parser.Expression{}}
}

// attributes checks the attributes written on el and records its spread
// attributes and the names of the others; conditional tells that attrs
// stand inside a conditional attribute.
func (f *file) attributes(el *element, attrs []parser.Attribute, conditional bool) {
	for _, a := range attrs {
		var key parser.AttributeKey
		var value string
		var expr *parser.Expression
		fixed := !conditional
		switch a := a.(type) {
		case *parser.ConstantAttribute:
			key, value = a.Key, strconv.Quote(a.Value)
		case *parser.BoolConstantAttribute:
			key, value = a.Key, `""`
			f.ariaBare(a.Key)
		case *parser.ExpressionAttribute:
			key, value, expr = a.Key, strings.TrimSpace(a.Expression.Value), &a.Expression
		case *parser.BoolExpressionAttribute:
			key, fixed = a.Key, false
			f.ariaState(a.Key)
		case *parser.SpreadAttributes:
			f.ariaAttributes(a.Expression)
			pos := exprStart(a.Expression)
			f.spreads[pos] = el
			el.spreads = append(el.spreads, pos)
			if conditional {
				el.conditional = append(el.conditional, pos)
			}
		case *parser.ConditionalAttribute:
			f.attributes(el, a.Then, true)
			f.attributes(el, a.Else, true)
		}
		if e, ok := key.(parser.ExpressionAttributeKey); ok {
			el.computed = append(el.computed, exprStart(e.Expression))
		}
		k, ok := key.(parser.ConstantAttributeKey)
		if !ok {
			continue
		}
		lower := strings.ToLower(k.Name)
		el.attrs[lower] = true
		if _, seen := el.values[lower]; fixed && !seen {
			el.values[lower] = value
			if expr != nil {
				el.exprs[lower] = *expr
			}
		}
		el.fixed[lower] = el.fixed[lower] || fixed
		if strings.HasPrefix(lower, "data-ts-") {
			f.errs = append(f.errs, Error{
				File: f.templPath, Line: int(k.NameRange.From.Line) + 1, Column: int(k.NameRange.From.Col) + 1,
				Msg: "attribute " + k.Name + ": names starting with data-ts- are reserved for the bindings of templstack",
			})
		}
	}
}

func at(p parser.Position) position { return position{p.Line, p.Col} }

// exprStart returns where the Go code of e starts: templ's range starts at
// the white space and comments before it, if any.
func exprStart(e parser.Expression) position {
	p, v := at(e.Range.From), e.Value
	for {
		rest := strings.TrimLeft(v, " \t\r\n")
		end := 0
		switch {
		case strings.HasPrefix(rest, "//"):
			end = strings.IndexByte(rest, '\n')
		case strings.HasPrefix(rest, "/*"):
			// The comment's end is searched after its start: /*/ opens one.
			if end = strings.Index(rest[len("/*"):], "*/"); end >= 0 {
				end += len("/*") + len("*/")
			}
		}
		skipped := v[:len(v)-len(rest)+max(end, 0)]
		if i := strings.LastIndexByte(skipped, '\n'); i >= 0 {
			p.line += uint32(strings.Count(skipped, "\n"))
			p.col = uint32(len(skipped) - i - 1)
		} else {
			p.col += uint32(len(skipped))
		}
		if end <= 0 {
			return p
		}
		v = v[len(skipped):]
	}
}

// plainElements are the elements whose content the browser reads as text.
var plainElements = map[string]bool{
	"textarea": true, "title": true, "xmp": true, "plaintext": true,
	"iframe": true, "noembed": true, "noframes": true, "noscript": true,
}

// plainChildren is the call the generator puts around the content of a
// plain element that calls a component; see ref.PlainChildren.
const plainChildren = refAlias + ".PlainChildren()"

// plainRegions wraps the content of each plain element that calls
// a component in @templstackref.PlainChildren() { ... }, so that a reactive text
// the component renders there is written as plain text and an effect not
// at all; rx logs it when it happens, since most components there are
// static. It reports whether the tree changed.
func (f *file) plainRegions(nodes []parser.Node) bool {
	changed := false
	for _, n := range nodes {
		switch n := n.(type) {
		case *parser.Element:
			name := strings.ToLower(n.Name)
			if plainElements[name] && callsComponent(n.Children) {
				n.Children = []parser.Node{&parser.TemplElementExpression{
					Expression: parser.Expression{Value: plainChildren, Range: n.NameRange},
					Children:   n.Children,
				}}
				changed = true
				continue
			}
			changed = f.plainRegions(n.Children) || changed
		case parser.CompositeNode:
			changed = f.plainRegions(n.ChildNodes()) || changed
		}
	}
	return changed
}

// callsComponent reports whether nodes call a component, directly or in
// control flow.
func callsComponent(nodes []parser.Node) bool {
	for _, n := range nodes {
		switch n := n.(type) {
		case *parser.TemplElementExpression, *parser.CallTemplateExpression, *parser.ChildrenExpression:
			return true
		case parser.CompositeNode:
			if callsComponent(n.ChildNodes()) {
				return true
			}
		}
	}
	return false
}

// textPlaces says why a reactive text cannot stand directly inside an
// element: the browser's HTML parser would show its marker comments as text,
// or move them out of the element.
var textPlaces = map[string]string{
	"textarea":  "inside <textarea>, whose content the browser shows as text, comments included",
	"title":     "inside <title>, whose content the browser shows as text, comments included",
	"xmp":       "inside <xmp>, whose content the browser shows as text, comments included",
	"plaintext": "inside <plaintext>, whose content the browser shows as text, comments included",
	"iframe":    "inside <iframe>, whose content the browser reads as text, comments included, and does not show",
	"noembed":   "inside <noembed>, whose content the browser reads as text, comments included, and does not show",
	"noframes":  "inside <noframes>, whose content the browser reads as text, comments included, and does not show",
	"noscript":  "inside <noscript>, whose content the browser reads as text, comments included, while scripts run",
	"script":    "inside <script>, whose content is not HTML",
	"style":     "inside <style>, whose content is not HTML",
	"table":     "directly inside <table>, from where the browser's parser moves it out",
	"thead":     "directly inside <thead>, from where the browser's parser moves it out",
	"tbody":     "directly inside <tbody>, from where the browser's parser moves it out",
	"tfoot":     "directly inside <tfoot>, from where the browser's parser moves it out",
	"tr":        "directly inside <tr>, from where the browser's parser moves it out",
	"colgroup":  "directly inside <colgroup>, from where the browser's parser moves it out",
	"select":    "directly inside <select>, from where the browser's parser drops it",
}

// attrProblem says why a reactive attribute may not have name on element,
// or returns "". element is "" when unknown. Names that ui refuses for every
// element at run time are refused here too, so the mistake shows early.
func attrProblem(name, element string) string {
	lower := strings.ToLower(name)
	animated := lower == "to" || lower == "from" || lower == "values" || lower == "by"
	switch {
	case !validAttrName(name):
		return "it is no attribute name: a name holds no space, control character, quote, backtick, <, >, /, = or &"
	case render.SrcdocAttr(lower):
		return "a reactive srcdoc would load a document the browser does not check"
	case render.SrcsetAttr(lower):
		return "a reactive " + lower + " is refused: it holds a list of URLs, which the URL rule cannot check; write it as a constant or bind src"
	case loadAddresses[element+" "+lower]:
		return "a reactive " + lower + " on <" + element + "> is refused: the address of code or of a document the page embeds must be constant"
	case animated && (element == "set" || element == "animate"):
		return "a reactive " + lower + " on <" + element + "> could set an animation target such as a script URL"
	case animated:
		return "a reactive " + lower + " is refused at run time on every element, because the element is not known there"
	case isEventHandler(lower):
		return "an event handler is written with package on, { on.Click(...)... }, not as a reactive attribute"
	case lower == "style":
		return "a reactive style is written with Style, which checks each value"
	case lower == "class":
		return "a reactive class is written with Class, which toggles each name and owns the attribute"
	case strings.HasPrefix(lower, "data-ts-"):
		return "names starting with data-ts- are reserved for the bindings of templstack"
	}
	return ""
}

// validAttrName reports whether name can be an attribute's name, by the rule
// rx/ref's checkAttrName and the browser's mayBind follow (the shared
// table's boundAttributes).
func validAttrName(name string) bool {
	return name != "" && !strings.ContainsFunc(name, func(r rune) bool {
		return r <= ' ' || (r >= 0x7f && r <= 0x9f) || strings.ContainsRune("\"'>/=<`&", r)
	})
}

// loadAddresses are the attributes, as "element name", that hold the
// address of code or of a document the page embeds. The URL rule checks the
// scheme only, so a reactive one could load from another host.
var loadAddresses = map[string]bool{
	"script src": true, "script href": true, "script xlink:href": true,
	"iframe src": true, "embed src": true, "object data": true,
	"link href": true, "base href": true,
}

// isEventHandler reports whether templ treats the attribute name, in lower
// case, as an event handler, whose value is script.
func isEventHandler(lower string) bool {
	return strings.HasPrefix(lower, "on") || strings.HasPrefix(lower, "hx-on") || strings.HasPrefix(lower, "data-hx-on")
}

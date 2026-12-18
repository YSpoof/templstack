package templgen

import (
	"fmt"
	"go/ast"
	"go/types"
	"slices"
	"strings"

	"github.com/a-h/templ/parser/v2"

	"github.com/yspoof/templstack/internal/transpile"
)

// ui.Head in a page's view (design-pages-islands.md 2). The server renders
// each call's children and reads the elements back (readBlock in
// ui/pagehead.go); the view writes each child element with the builder's
// own writers into a list of [KEY, HTML], one list per call, handed to the
// render context, which writes nothing where the call stands:
//
//	{
//	const hd = [];
//	let o = "";
//	{
//	let o = "";
//	o += "<title>";
//	o += b.esc(...);
//	o += "</title>";
//	hd.push(["title", o]);
//	}
//	b.headBlock(hd);
//	}
//
// The browser merges the lists into the head region (browser/viewHead.js).
// KEY is computed here, as the server's tag.key does, so the attributes
// that decide it, and whether an element counts toward the head digest,
// must be constants. Anything the server refuses at render stops the view
// at generation with the server's reason. The inner let o shadows the
// page's: what the children write between their elements (white space)
// goes nowhere, as on the server.

// The stops of ui.Head, after "its body".
const (
	stopHeadBlock    = "calls ui.Head inside a block, which renders again in the browser: call it at page level, outside an if, a for or a switch over state"
	stopHeadElement  = "calls ui.Head with %s; it may hold only title, descriptive meta and link elements that load no stylesheet"
	stopHeadDigest   = "calls ui.Head with %s, which counts toward the head digest, so pages would load as documents; put it in the layout's head"
	stopHeadKey      = "calls ui.Head with %s whose %s is not a constant: write it as a constant, which decides the element's key"
	stopHeadEntity   = "calls ui.Head with %s whose %s holds a character reference: write the character itself"
	stopHeadReactive = "calls ui.Head with a reactive value, which the head does not update; pass a plain value"
	stopHeadText     = "calls ui.Head with text; it may hold only title, meta and link elements"
	stopHeadChild    = "calls ui.Head with %s among its children; write the head elements themselves"
	stopHeadData     = "calls ui.Head with <script type=%q>, a data block; put it in the page's body: a head that differs from page to page makes every navigation a document load"
)

// headKeyAttrs are the attributes that decide a head element's key or
// whether it counts toward the head digest (tag.key, tag.counts).
var headKeyAttrs = []string{"name", "property", "itemprop", "http-equiv", "rel", "as"}

// descriptiveNames and descriptivePrefixes are the twins of ui/head.go's:
// the meta names and properties that only describe the page
// (TestDescriptiveNamesTwin).
var (
	descriptiveNames = []string{
		"description", "keywords", "author", "generator", "robots",
		"title", "application-name", "google-site-verification",
		"apple-mobile-web-app-title",
	}
	descriptivePrefixes = []string{
		"og:", "twitter:", "article:", "profile:", "book:", "music:", "video:", "product:",
		"citation_", "dc.", "dcterms.", "msapplication-",
	}
)

// isUIFunc reports whether fun names the function name of package ui.
func isUIFunc(info *types.Info, fun ast.Expr, name string) bool {
	sel, ok := ast.Unparen(fun).(*ast.SelectorExpr)
	if !ok {
		return false
	}
	fn, ok := info.Uses[sel.Sel].(*types.Func)
	return ok && fn.Pkg() != nil && fn.Pkg().Path() == uiPath && fn.Name() == name
}

// headCall writes n, whose Go is call, when it calls ui.Head, and reports
// whether it does.
func (bb *blockBuilder) headCall(n *parser.TemplElementExpression, call *ast.CallExpr) bool {
	if !isUIFunc(bb.r.pkg.Info, call.Fun, "Head") {
		return false
	}
	if !bb.page {
		bb.fail(n.Expression.Range.From, stopHeadBlock)
		return true
	}
	bb.allow("head")
	bb.line("{")
	bb.depth++
	bb.line("const hd = [];")
	bb.line(`let o = "";`)
	bb.inHead = true
	bb.nodes(n.Children, nil, false)
	bb.inHead = false
	bb.line("b.headBlock(hd);")
	bb.depth--
	bb.line("}")
	return true
}

// headNode writes n, a node among the children of ui.Head, and reports
// whether it did: an if, a for or a switch that reads no state, and a
// declaration, are written as anywhere, their nodes again here.
func (bb *blockBuilder) headNode(n parser.Node) bool {
	switch n := n.(type) {
	case *parser.Element:
		bb.headElement(n)
	case *parser.Whitespace, *parser.GoComment, *parser.HTMLComment:
	case *parser.Text:
		if strings.Trim(n.Value, " \t\n\r\f") != "" {
			bb.fail(n.Range.From, stopHeadText)
		}
	case *parser.StringExpression:
		bb.fail(n.Expression.Range.From, stopHeadText)
	case *parser.TemplElementExpression:
		if bb.r.nested[bb.r.callAt(n.Expression)] != nil {
			bb.fail(n.Expression.Range.From, stopHeadReactive)
			break
		}
		bb.fail(n.Expression.Range.From, fmt.Sprintf(stopHeadChild, "@"+calledName(n)))
	case *parser.ScriptElement:
		typ, ok := dataBlockType(n.Attributes)
		if !ok {
			return false
		}
		bb.fail(n.Range.From, fmt.Sprintf(stopHeadData, typ))
	case *parser.IfExpression, *parser.ForExpression, *parser.SwitchExpression:
		c := bb.r.f.candidates[n]
		if c == nil {
			return false
		}
		bb.fail(c.at, stopHeadReactive)
	default:
		return false
	}
	return true
}

// headElement writes el, a child element of ui.Head, as one [KEY, HTML].
func (bb *blockBuilder) headElement(el *parser.Element) {
	at := el.Range.From
	key, stop := bb.headKey(el)
	if stop != "" {
		bb.fail(at, stop)
		return
	}
	for _, c := range el.Children {
		if call, ok := c.(*parser.TemplElementExpression); ok {
			if bb.r.nested[bb.r.callAt(call.Expression)] != nil {
				bb.fail(call.Expression.Range.From, stopHeadReactive)
				return
			}
		}
	}
	bb.line("{")
	bb.depth++
	bb.line(`let o = "";`)
	bb.inHead = false
	bb.element(el)
	bb.inHead = true
	bb.line("hd.push([" + transpile.Quote(key) + ", o]);")
	bb.depth--
	bb.line("}")
}

// dataBlockType returns the type of a script element with attrs, stripped
// of ASCII white space and in lower case, and whether it is a data block of
// the types the framework knows, application/ld+json or application/json,
// as the server's tag.dataBlock decides: its first constant type attribute.
func dataBlockType(attrs []parser.Attribute) (string, bool) {
	for _, a := range attrs {
		if c, ok := a.(*parser.ConstantAttribute); ok && lowerASCII(c.Key.String()) == "type" {
			typ := lowerASCII(strings.Trim(c.Value, " \t\n\f\r"))
			return typ, typ == "application/ld+json" || typ == "application/json"
		}
	}
	return "", false
}

// headAttr is an attribute of a head element with a constant value, its
// name in lower case.
type headAttr struct{ name, value string }

// headKey returns the key of el, a child of ui.Head, as the server's
// tag.key gives it for the element el renders, or the stop of an element
// the server refuses or whose key only rendering gives.
func (bb *blockBuilder) headKey(el *parser.Element) (key, stop string) {
	name := lowerASCII(el.Name)
	if name != "title" && name != "meta" && name != "link" {
		return "", fmt.Sprintf(stopHeadElement, "<"+name+">")
	}
	var attrs []headAttr // in order, repeats kept, as the server scans them
	var names []string
	for _, a := range el.Attributes {
		var attr, value string
		constant := true
		switch a := a.(type) {
		case *parser.AttributeComment:
			continue
		case *parser.ConstantAttribute:
			attr, value = lowerASCII(a.Key.String()), a.Value
		case *parser.BoolConstantAttribute:
			attr = lowerASCII(a.Key.String())
		case *parser.ExpressionAttribute:
			attr, constant = lowerASCII(a.Key.String()), false
		case *parser.BoolExpressionAttribute:
			attr, constant = lowerASCII(a.Key.String()), false
		case *parser.SpreadAttributes:
			if m := bb.r.nested[bb.r.callAt(a.Expression)]; m != nil && (m.m.kind == attrKind || m.m.kind == attrsKind) {
				return "", stopHeadReactive
			}
			return "", fmt.Sprintf(stopHeadChild, "a spread of attributes")
		default:
			return "", fmt.Sprintf(stopHeadChild, "a conditional attribute")
		}
		names = append(names, attr)
		tag := "<" + name + " " + attr + ">"
		switch {
		case !slices.Contains(headKeyAttrs, attr):
		case !constant:
			return "", fmt.Sprintf(stopHeadKey, tag, attr)
		case strings.Contains(value, "&"):
			return "", fmt.Sprintf(stopHeadEntity, tag, attr)
		}
		if constant {
			attrs = append(attrs, headAttr{attr, lowerASCII(value)})
		}
	}
	if stop := headCounts(name, attrs, names); stop != "" {
		return "", stop
	}
	return headKeyText(name, attrs), ""
}

// headValue returns the value of the first attribute attr among attrs,
// as the server's tag.get does.
func headValue(attrs []headAttr, attr string) (string, bool) {
	i := slices.IndexFunc(attrs, func(a headAttr) bool { return a.name == attr })
	if i < 0 {
		return "", false
	}
	return attrs[i].value, true
}

// headKeyText returns the key of a head element of name with attrs, the
// twin of the server's tag.key: "title"; "meta " and its name, else its
// property, else its itemprop, trimmed, or "meta"; "link " and its rel's
// tokens joined by one space.
func headKeyText(name string, attrs []headAttr) string {
	switch name {
	case "meta":
		for _, attr := range []string{"name", "property", "itemprop"} {
			if v, ok := headValue(attrs, attr); ok {
				return "meta " + strings.TrimSpace(v)
			}
		}
		return "meta"
	case "link":
		rel, _ := headValue(attrs, "rel")
		return "link " + strings.Join(strings.Fields(rel), " ")
	}
	return name
}

// headCounts returns the stop of a head element of name with attrs, its
// constant attributes, and names, the names of all its attributes, that
// counts toward the head digest, the twin of the server's tag.counts, or "".
func headCounts(name string, attrs []headAttr, names []string) string {
	switch name {
	case "link":
		rel, _ := headValue(attrs, "rel")
		as, _ := headValue(attrs, "as")
		on := slices.ContainsFunc(names, func(n string) bool { return strings.HasPrefix(n, "on") })
		if slices.Contains(strings.Fields(rel), "stylesheet") || strings.TrimSpace(as) == "style" || on {
			return fmt.Sprintf(stopHeadDigest, `<link rel="`+rel+`">`)
		}
	case "meta":
		described := false
		for _, a := range attrs {
			switch a.name {
			case "http-equiv":
				return fmt.Sprintf(stopHeadDigest, "<meta http-equiv>")
			case "itemprop":
				described = true
			case "name", "property":
				described = true
				if !descriptive(a.value) {
					return fmt.Sprintf(stopHeadDigest, `<meta `+a.name+`="`+a.value+`">`)
				}
			}
		}
		if !described {
			return fmt.Sprintf(stopHeadDigest, "<meta> without name, property or itemprop")
		}
	}
	return ""
}

// descriptive reports whether a meta name or property, in lower case,
// describes the page only (ui/head.go descriptiveName).
func descriptive(v string) bool {
	v = strings.TrimSpace(v)
	return slices.Contains(descriptiveNames, v) ||
		slices.ContainsFunc(descriptivePrefixes, func(prefix string) bool { return strings.HasPrefix(v, prefix) })
}

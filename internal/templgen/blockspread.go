package templgen

import (
	"fmt"
	"go/ast"
	"go/types"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/yspoof/templstack/internal/transpile"
)

// Attributes as values in a block or a page's view (blockjs.go): a value
// of templ.Attributes or templ.Attributer is the attribute text it writes,
// a JavaScript string, made where Go makes the value and written where it
// is spread, o += v. A parameter or a local of such a type always holds
// attribute text: the builder makes every value it passes or declares so.
//
// A templ.Attributes literal with constant keys is compiled to its text at
// generation, as templ's RenderAttributes writes it (runtime/attribute.go of
// templ v0.3.1118): the keys sorted by their bytes, each value escaped and,
// for a key in the URL context, sanitized; false and nil dropped, true a
// bare name, templ.KV(s, on) s when on. Its values are evaluated in the
// order written, as Go evaluates the literal:
//
//	templ.Attributes{"title": t, "hidden": h}
//	((a0, a1) => (a1 ? " hidden" : "") + " title=\"" + b.esc(a0) + "\"")(T, H)

// The phrases of attributes the builder cannot write; %s are the
// expression, or the key and what the browser cannot do with it.
const (
	stopAttrsValue    = "passes %s, attributes the browser cannot write: spread a ref's Attr or a templ.Attributes literal with constant keys"
	stopAttrsOutside  = "uses %s, attributes from outside the block or the view: a map does not travel; write the templ.Attributes literal inside it"
	stopValueUse      = "uses %s, a value the browser holds as markup, other than by spreading or rendering it, or passing it on"
	stopSpreadKey     = "spreads templ.Attributes with the key %s: write each key as a constant attribute name"
	stopSpreadContext = "spreads templ.Attributes with the key %q, an attribute in the %s context: %s"
	stopSpreadValue   = "spreads templ.Attributes with the key %q of type %s, which templ skips or the browser cannot write: give it a string, an int, a float64, a bool, a templ.SafeURL or templ.KV(string, bool)"
)

// contextRewrites are the rewrites of a spread key by its context.
var contextRewrites = map[string]string{
	"event":     "use a handler of package on",
	"style":     "use Style or a class",
	"srcset":    "write the attribute on the element",
	"srcdoc":    "write the attribute on the element",
	"animation": "write the attribute on the element",
}

// attributeName matches the keys a literal may spread: a subset of templ's
// valid names (htmlattr.IsValidName), which it writes as they are.
var attributeName = regexp.MustCompile(`^[A-Za-z_:][-A-Za-z0-9_:.]*$`)

// isAttributes reports whether t is templ.Attributes or templ.Attributer.
func isAttributes(t types.Type) bool {
	return isNamed(t, templPath, "Attributes", "Attributer")
}

// attributesValue returns the JavaScript of e, attributes spread or
// passed on, as attribute text, with the key of its construct, or false
// when it is none the builder makes: a ref's Attr, a templ.Attributes
// literal, or a parameter or a local of the template, which hold attribute
// text.
func (bb *blockBuilder) attributesValue(e ast.Expr) (js, key string, ok bool) {
	switch x := ast.Unparen(e).(type) {
	case *ast.CallExpr:
		if js, ok = bb.refAttr(x); ok {
			return js, "ref", true
		}
		return bb.attributesCall(x)
	case *ast.CompositeLit:
		if isNamed(bb.r.pkg.Info.TypeOf(x), templPath, "Attributes") {
			return bb.attributesLiteral(x), "spread", true
		}
	case *ast.Ident:
		obj := bb.r.pkg.Info.Uses[x]
		if name, ok := bb.locals[obj]; ok && obj != nil && isAttributes(obj.Type()) {
			bb.carriedStop(obj, x)
			return name, "spread", true
		}
		if _, ok := obj.(*types.Var); ok {
			bb.failGo(e.Pos(), fmt.Sprintf(stopAttrsOutside, x.Name))
			return "undefined", "spread", true
		}
	}
	return "", "", false
}

// attributesArgument returns the JavaScript of e, attributes passed on as
// an argument or declared, or stops the builder.
func (bb *blockBuilder) attributesArgument(e ast.Expr) string {
	if v, key, ok := bb.attributesValue(e); ok {
		bb.allow(key)
		return v
	}
	bb.failGo(e.Pos(), fmt.Sprintf(stopAttrsValue, types.ExprString(e)))
	return "undefined"
}

// attributesLiteral returns the JavaScript of the attribute text of lit, a
// templ.Attributes literal, or stops the builder.
func (bb *blockBuilder) attributesLiteral(lit *ast.CompositeLit) string {
	bb.allow("spread")
	type entry struct{ key, js string }
	var entries []entry
	var params, args []string
	// value binds the JavaScript of x, evaluated in the order written, to
	// a parameter and returns it.
	value := func(x ast.Expr) string {
		v, _ := bb.js(x, true)
		params = append(params, "a"+strconv.Itoa(len(params)))
		args = append(args, v)
		return params[len(params)-1]
	}
	for _, elt := range lit.Elts {
		kv, _ := elt.(*ast.KeyValueExpr)
		if kv == nil {
			bb.failGo(elt.Pos(), fmt.Sprintf(stopSpreadKey, types.ExprString(elt)))
			return "undefined"
		}
		key, ok := bb.r.constString(kv.Key)
		if !ok || !attributeName.MatchString(key) {
			bb.failGo(kv.Key.Pos(), fmt.Sprintf(stopSpreadKey, types.ExprString(kv.Key)))
			return "undefined"
		}
		bb.everyTarget(kv.Key)
		context := templContext("", key)
		if context != "default" && context != "url" {
			bb.failGo(kv.Key.Pos(), fmt.Sprintf(stopSpreadContext, key, context, contextRewrites[context]))
			return "undefined"
		}
		js, ok := bb.attributeEntry(key, context == "url", kv.Value, value)
		if !ok {
			return "undefined"
		}
		entries = append(entries, entry{key, js})
	}
	slices.SortFunc(entries, func(a, b entry) int { return strings.Compare(a.key, b.key) })
	parts := []string{`""`}
	for _, e := range entries {
		if e.js != "" {
			parts = append(parts, e.js)
		}
	}
	if len(parts) > 1 {
		parts = parts[1:]
	}
	body := strings.Join(parts, " + ")
	if len(params) == 0 {
		return "(" + body + ")"
	}
	return "((" + strings.Join(params, ", ") + ") => " + body + ")(" + strings.Join(args, ", ") + ")"
}

// attributeEntry returns the JavaScript of the text of the entry key: x,
// in the URL context when url, its values bound by value; "" for nil, which
// templ drops. A value of another type stops the builder.
func (bb *blockBuilder) attributeEntry(key string, url bool, x ast.Expr, value func(ast.Expr) string) (string, bool) {
	info := bb.r.pkg.Info
	named := func(text string) string {
		return transpile.Quote(" "+key+`="`) + " + b.esc(" + text + ") + " + transpile.Quote(`"`)
	}
	sanitized := func(text string) string {
		if url {
			return "b.url(" + text + ")"
		}
		return text
	}
	if call, ok := ast.Unparen(x).(*ast.CallExpr); ok && len(call.Args) == 2 && templCall(info, call) == "KV" {
		k, on := call.Args[0], call.Args[1]
		if isExactly(info.TypeOf(k), types.String) && isExactly(info.TypeOf(on), types.Bool) {
			text := value(k)
			return "(" + value(on) + " ? " + named(sanitized(text)) + ` : "")`, true
		}
	}
	t := info.TypeOf(x)
	switch {
	case t == nil || types.Identical(t, types.Typ[types.UntypedNil]):
		return "", true
	case isExactly(t, types.String):
		return named(sanitized(value(x))), true
	case isNamed(t, templPath, "SafeURL"):
		return named(value(x)), true
	case isExactly(t, types.Int):
		return named("String(" + value(x) + ")"), true
	case isExactly(t, types.Float64):
		return named("b.float(" + value(x) + ")"), true
	case isExactly(t, types.Bool):
		return "(" + value(x) + " ? " + transpile.Quote(" "+key) + ` : "")`, true
	}
	bb.failGo(x.Pos(), fmt.Sprintf(stopSpreadValue, key, types.TypeString(t, bb.r.qualifier)))
	return "", false
}

// isExactly reports whether t, or its default type for an untyped constant,
// is exactly the basic type kind: no named type based on it.
func isExactly(t types.Type, kind types.BasicKind) bool {
	return t != nil && types.Identical(types.Default(t), types.Typ[kind])
}

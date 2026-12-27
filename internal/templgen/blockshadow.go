package templgen

import (
	"go/ast"
	"slices"
	"strings"

	"github.com/a-h/templ/parser/v2"
)

// A declared shadow root (blockjs.go element): only the parser of a
// document attaches the root of a <template shadowrootmode>. The browser
// parses what it renders through a template's innerHTML
// (browser/shardRequest.js parse), which leaves an inert <template> where
// the server's document shows the root's content. The HTML of templ.Raw
// declares one too: a constant is read, a value only the render knows is not.

// shadowRootAttr is the attribute that declares a shadow root.
const shadowRootAttr = "shadowrootmode"

// stopShadowRoot stops a <template> that has shadowRootAttr, or may have it.
const stopShadowRoot = "writes a <template> that has, or through a spread may have, shadowrootmode: only a document's own markup attaches a declared shadow root; render it on the server: keep the element outside the block, or attach the shadow root from a script"

// mayDeclareShadowRoot reports whether attrs, a <template>'s, may write
// shadowRootAttr. What stops the builder by itself, as a computed name, is
// left to its own stop.
func (bb *blockBuilder) mayDeclareShadowRoot(attrs []parser.Attribute) bool {
	return slices.ContainsFunc(attrs, func(a parser.Attribute) bool {
		switch a := a.(type) {
		case *parser.BoolConstantAttribute:
			return isShadowRootAttr(a.Key.String())
		case *parser.ConstantAttribute:
			return isShadowRootAttr(a.Key.String())
		case *parser.BoolExpressionAttribute:
			return isShadowRootAttr(a.Key.String())
		case *parser.ExpressionAttribute:
			return isShadowRootAttr(a.Key.String())
		case *parser.ConditionalAttribute:
			return bb.mayDeclareShadowRoot(a.Then) || bb.mayDeclareShadowRoot(a.Else)
		case *parser.SpreadAttributes:
			return bb.maySpreadShadowRoot(bb.r.goExprAt(a.Expression))
		}
		return false
	})
}

func isShadowRootAttr(name string) bool { return lowerASCII(name) == shadowRootAttr }

// knownHTML returns what the generator knows of x, the HTML of templ.Raw: its
// value, a constant, or those of the constant parts of a concatenation, with
// a word for each part only the render knows: an attribute or its value,
// where one stands in a tag.
func (r *rewriter) knownHTML(x ast.Expr) string {
	x = ast.Unparen(x)
	if html, ok := r.constString(x); ok {
		return html
	}
	if sum, ok := x.(*ast.BinaryExpr); ok {
		return r.knownHTML(sum.X) + r.knownHTML(sum.Y)
	}
	return " x "
}

// declaresShadowRoot reports whether html holds the tag of a <template> with
// the attribute shadowRootAttr, read as an HTML tokenizer reads a tag's
// attributes; a tag that html does not end counts as far as it goes.
func declaresShadowRoot(html string) bool {
	const space = " \t\n\r\f"
	html = lowerASCII(html)
	for {
		_, rest, found := strings.Cut(html, "<template")
		if !found {
			return false
		}
		html = rest
		if rest == "" || !strings.Contains(space+"/", rest[:1]) {
			continue // the end of its tag, or a longer name
		}
		for {
			rest = strings.TrimLeft(rest, space+"/")
			if rest == "" || rest[0] == '>' {
				break
			}
			// An "=" where a name starts is its first character.
			end := 1 + strings.IndexAny(rest[1:]+">", space+"/=>")
			if rest[:end] == shadowRootAttr {
				return true
			}
			rest = strings.TrimLeft(rest[end:], space)
			value, ok := strings.CutPrefix(rest, "=")
			if !ok {
				continue
			}
			value = strings.TrimLeft(value, space)
			if value != "" && (value[0] == '"' || value[0] == '\'') {
				_, rest, _ = strings.Cut(value[1:], value[:1])
			} else {
				rest = value[strings.IndexAny(value+">", space+">"):]
			}
		}
	}
}

// maySpreadShadowRoot reports whether the attributes e may hold
// shadowRootAttr: a literal, Attr or Attrs that names it, a Join of such, or
// a parameter or a local, whose names are unknown here. The other markers,
// a ref's Attr and a form's attributes write names of their own.
func (bb *blockBuilder) maySpreadShadowRoot(e ast.Expr) bool {
	names := func(x ast.Expr) bool {
		name, _ := bb.r.constString(x)
		return isShadowRootAttr(name)
	}
	switch x := ast.Unparen(e).(type) {
	case *ast.Ident:
		return bb.locals[bb.r.pkg.Info.Uses[x]] != ""
	case *ast.CompositeLit:
		return slices.ContainsFunc(x.Elts, func(elt ast.Expr) bool {
			kv, ok := elt.(*ast.KeyValueExpr)
			return ok && names(kv.Key)
		})
	case *ast.CallExpr:
		switch rxCall(bb.r.pkg.Info, x) {
		case "Join":
			return slices.ContainsFunc(x.Args, bb.maySpreadShadowRoot)
		case "Attr", "Attrs": // name, value, …
			for i := 0; i < len(x.Args); i += 2 {
				if names(x.Args[i]) {
					return true
				}
			}
		}
	}
	return false
}

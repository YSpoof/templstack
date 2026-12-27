package templgen

import (
	"go/ast"
	"go/types"

	"github.com/a-h/templ/parser/v2"

	"github.com/yspoof/templstack/internal/transpile"
)

// Raw HTML in blocks and views (design-universal-forms 3): @templ.Raw(s)
// of a string the browser computes (a resource's field, a parameter, a
// constant, a function the translator translates) is written as templ
// writes it, unescaped: b.raw(s). HTML computed by Go at render, a
// templ.Component made in Go, stays on the server.

// The stops of templ.Raw.
const (
	stopRawValue  = "writes templ.Raw of HTML the browser cannot compute (%s): return the HTML from a resource, or place it through a shard"
	stopRawErrors = "writes templ.Raw with errors: pass the HTML alone, and handle the errors where it is made"
)

// isTemplRaw reports whether fn is templ.Raw.
func isTemplRaw(fn *types.Func) bool {
	return fn != nil && fn.Pkg() != nil && fn.Pkg().Path() == templPath && fn.Name() == "Raw"
}

// raw writes @templ.Raw(s), call, at at.
func (bb *blockBuilder) raw(call *ast.CallExpr, at parser.Position) {
	if len(call.Args) != 1 || call.Ellipsis.IsValid() {
		bb.fail(at, stopRawErrors)
		return
	}
	if declaresShadowRoot(bb.r.knownHTML(call.Args[0])) {
		bb.fail(at, stopShadowRoot)
	}
	if bb.stop != nil {
		return
	}
	js, ok := bb.translateAs(call.Args[0], stopRawValue)
	if !ok || !bb.protect(js, call.Args[0].Pos()) {
		return
	}
	bb.allow("raw")
	bb.write("b.raw(" + bb.apply(js, call.Args[0].Pos()) + ")")
}

// translateAs translates expr, or stops the builder with the translator's
// message in format.
func (bb *blockBuilder) translateAs(expr ast.Expr, format string) (transpile.JS, bool) {
	hoisted, ok := bb.hoistSignals(expr)
	if !ok {
		return transpile.JS{}, false
	}
	js, err := transpile.Expr(bb.r.pkg.Fset, bb.r.pkg.Info, bb.r.pkg.Files, expr, transpile.Sources(bb.r.f.sources), hoisted)
	if err != nil {
		bb.translationStop(err, expr, format)
		return js, false
	}
	return js, true
}

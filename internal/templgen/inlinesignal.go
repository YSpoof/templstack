package templgen

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"slices"
	"strings"

	"github.com/yspoof/templstack/internal/transpile"
)

// Page signals written where they are used (docs/urlstate.md): a call of
// Query, QueryFlag, a storage signal or Snapshot inside an expression,
// @Pager(Query(ctx, "page", 1)), is declared by a page's view before the
// expression, as {{ page := Query(ctx, "page", 1) }} declares it
// (pageSignal), and the expression reads that declaration:
//
//	const v_page = $.query(b, ("page"), "i", (1n), true);
//	o += c_Pager(b, v_page);
//
// The server evaluates the call where it stands, in the same order among
// the page's statements; each call is a signal of its own, as each
// declaration is. A call is declared only where the page evaluates it
// exactly once, unconditionally, at that place: elsewhere (the right of &&
// or ||, an else if's statement and condition, a case's values, a loop's
// condition, post statement and body, a body of if or switch, a
// conditional attribute's attributes, a component's children, a shard's
// fallback: lazy) it stops, and in a block, which renders again in the
// browser, it stops as a declaration there does. A component's own body is
// its own place, as for a declaration.
// A call in a function literal is the translator's: it runs later, if ever.

// stopInlinePartial: a page signal where the page does not evaluate it
// exactly once, a stop of class query, storage or snapshot as
// stopDeclaredBlock (pagestops.go). The format names it twice.
const stopInlinePartial = "calls %s where the page evaluates it not exactly once (the right of && or ||, an else if, a case, a loop, a branch, a component's children, a shard's fallback): declare it at page level, {{ x := %s(ctx, …) }}, and use x there"

// hoistSignals declares, for a page's view, each page signal expr calls
// outside function literals, and returns the option that makes the
// translator read each declaration for its call; false when it stopped
// the builder.
func (bb *blockBuilder) hoistSignals(expr ast.Expr) (transpile.Option, bool) {
	info := bb.r.pkg.Info
	var calls []*ast.CallExpr
	var partial *ast.CallExpr
	var visit func(n ast.Node, lazy bool)
	visit = func(n ast.Node, lazy bool) {
		ast.Inspect(n, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.FuncLit:
				return false
			case *ast.BinaryExpr:
				if n.Op == token.LAND || n.Op == token.LOR {
					visit(n.X, lazy)
					visit(n.Y, true)
					return false
				}
			case *ast.CallExpr:
				if !slices.Contains(pageSignals, rxCall(info, n)) {
					return true
				}
				if lazy && partial == nil {
					partial = n
				}
				calls = append(calls, n)
				return false // its arguments are translated with its declaration
			}
			return true
		})
	}
	visit(expr, false)
	if len(calls) == 0 {
		return transpile.Hoisted(nil), true
	}
	if !bb.page {
		bb.failGo(calls[0].Pos(), fmt.Sprintf(stopDeclaredBlock, rxCall(info, calls[0])))
		return nil, false
	}
	if partial == nil && bb.lazy > 0 {
		partial = calls[0]
	}
	if partial != nil {
		name := rxCall(info, partial)
		bb.failGo(partial.Pos(), fmt.Sprintf(stopInlinePartial, name, name))
		return nil, false
	}
	hoisted := map[*ast.CallExpr]*types.Var{}
	for _, call := range calls {
		v := types.NewVar(call.Pos(), bb.r.pkg.Types, inlineName(info, call), info.TypeOf(call))
		value := bb.pageSignal(rxCall(info, call), call)
		bb.line("const " + bb.local(v) + " = " + value + ";")
		hoisted[call] = v
	}
	return transpile.Hoisted(hoisted), true
}

// lazily runs write with bb.lazy raised: what it writes the page evaluates
// not exactly once. The deferred lowering holds when a node's building
// panics and the builder that collects every stop goes on.
func (bb *blockBuilder) lazily(write func()) {
	bb.lazy++
	defer func() { bb.lazy-- }()
	write()
}

// inlineName is the name of the variable that stands for call: its key
// when that is a constant Go identifier, else the function's name.
func inlineName(info *types.Info, call *ast.CallExpr) string {
	if v := info.Types[call.Args[1]].Value; v != nil && v.Kind() == constant.String && token.IsIdentifier(constant.StringVal(v)) {
		return constant.StringVal(v)
	}
	name := rxCall(info, call)
	return strings.ToLower(name[:1]) + name[1:]
}

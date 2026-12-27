package templgen

import (
	"fmt"
	"go/ast"
	"go/types"
	"slices"
	"strings"

	"github.com/a-h/templ/parser/v2"
)

// State that no call of a block shows: it runs in a component value, given to
// ui.NotFound or to a component that gives it on (blockBuilder.hidden). The
// scopes around the call that makes the value or renders it are named, so
// that each has slots of its own, and nothing else changes: what stops a
// block for its State (declaresState) does not see this one, except in a
// shard (failHidden).

// hidesState reports whether a State or a Ref may run, among nodes or below,
// in a component value: one that a call written there makes (writtenCalls),
// also in the components they call, of other packages too
// (componentForm.hidden).
func (r *rewriter) hidesState(nodes []parser.Node) bool {
	return r.anyNode(nodes, true, func(r *rewriter, n parser.Node) bool {
		var direct *ast.CallExpr
		if el, ok := n.(*parser.TemplElementExpression); ok {
			direct = r.callAt(el.Expression)
		}
		return slices.ContainsFunc(r.writtenCalls(n), func(call *ast.CallExpr) bool {
			if call != direct {
				return r.makesState(call)
			}
			f, stale := r.foreignValue(call)
			return stale || f != nil && f.hidden
		})
	})
}

// failHidden stops a block of a shard at at, where it calls the component
// name, whose body hides a State or a Ref: the server numbers a shard's state
// in render order at each answer, and a block keeps its own by branch and row,
// so an answer would give a State the value of another
// (browser/test/runtime.shardBlockState.test.mjs). Its caller has the form
// built first: a stop or an error of the component's own counts before this
// one, that of a package with stale files too, whose State is unknown.
func (bb *blockBuilder) failHidden(name string, at parser.Position) {
	bb.fail(at, fmt.Sprintf(stopCallee, name, stopShardState))
}

// makesState reports whether a State or a Ref may run in the component that
// call makes.
func (r *rewriter) makesState(call *ast.CallExpr) bool {
	owner, h := r.templateOf(call)
	if h == nil {
		return r.foreignState(call)
	}
	return owner.anyCalled(h.Children, (*rewriter).writtenCalls, func(r *rewriter, n parser.Node) bool {
		if gc, ok := n.(*parser.GoCode); ok && r.declaresState([]parser.Node{gc}) {
			return true
		}
		return slices.ContainsFunc(r.writtenCalls(n), r.foreignState)
	})
}

// foreignState reports whether a State or a Ref may run in the component of
// another package that call calls.
func (r *rewriter) foreignState(call *ast.CallExpr) bool {
	f, stale := r.foreignValue(call)
	return stale || f != nil && (f.state || f.hidden)
}

// hiddenKey returns the JavaScript of the key of a row of body for a State
// that may run hidden in it: the row's (rowKey), or that of the component the
// row gives to ui.NotFound; "" when it has none, or one that the generator
// cannot express, which stops no block for a State it only may hold. No key
// it tries reads a variable declared after the row's first State (keyReads):
// a row that declares one has stopped the loop that found it no key
// (forStatement).
func (bb *blockBuilder) hiddenKey(body []parser.Node) string {
	key := bb.rowKey(body)
	if key == nil {
		key = bb.valueKey(body)
	}
	if key == nil || bb.stop != nil {
		return ""
	}
	cycle := bb.cycle
	text := key()
	if bb.stop != nil {
		bb.stop, bb.cycle = nil, cycle
		return ""
	}
	return text
}

// valueKey is rowKey for a row of body that starts with
// @ui.NotFound(F(...)): the key of the element the component F starts with.
func (bb *blockBuilder) valueKey(body []parser.Node) func() string {
	n, ok := rowNode(body).(*parser.TemplElementExpression)
	if !ok {
		return nil
	}
	call := bb.r.callAt(n.Expression)
	if call == nil || len(call.Args) != 1 {
		return nil
	}
	fn := funcOf(bb.r.pkg.Info, call)
	inner, ok := ast.Unparen(call.Args[0]).(*ast.CallExpr)
	if !ok || fn == nil || !isFuncOf(fn, uiPath) || fn.Name() != "NotFound" {
		return nil
	}
	name, _, _ := strings.Cut(types.ExprString(inner), "(")
	errs := len(bb.r.errs)
	key := bb.callKey(inner, name, n.Expression.Range.From)
	bb.r.errs = bb.r.errs[:errs] // the call's own to raise (foreignValue)
	return key
}

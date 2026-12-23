package templgen

import (
	"go/ast"
	"go/token"
	"slices"

	"github.com/a-h/templ/parser/v2"
)

// What a layout's frame counts of a key (docs/layouts.md, "The rule"). The
// frame digest leaves URL state out where a marker the browser follows
// renders it (internal/render/live.go), so a change of the key keeps the
// layouts on screen, unless a layout uses it otherwise. The generator tells
// these uses: one the browser does not follow (signalVar.read); and, of
// those it follows, the header of an if, a for or a switch, also one opted
// out, whose body the frame counts; a use inside a block that is no marker
// (a statement, a component's argument); a shard's argument; the binding of
// a select or a textarea, whose value stands in no marker; an attribute
// templ writes itself (class, style, a bool as text, a condition); and
// attributes a Go function makes. A component the generator does not read
// counts: it may hold any of these. Whether a change of the key changes what
// a counted use renders is not told (q.Get() != "" is the same for two
// words).

// framedBy records the traced signals among reads as counted by the frame.
func framedBy(reads []*signalVar) {
	for _, v := range reads {
		v.framed = true
	}
}

// framed records the traced signals the expression x, nil for none, reads
// outside function literals as counted by the frame.
func (p *implicitPass) framed(x ast.Expr) {
	if x != nil && p.tracing() {
		framedBy(p.traced(x))
	}
}

// framedHeader is framed for e, the header of an if, a for, a switch or a
// conditional attribute, which may be a statement.
func (p *implicitPass) framedHeader(e parser.Expression) {
	start, ok := p.target(e)
	if !ok || !p.tracing() {
		return
	}
	end := start + token.Pos(len(e.Value))
	ast.Inspect(p.ast, func(n ast.Node) bool {
		if n == nil || n.End() <= start || n.Pos() >= end {
			return false
		}
		if n.Pos() < start || n.End() > end { // around the header
			return true
		}
		framedBy(p.traced(n))
		return false
	})
}

// framedSpread is framed for e, the attributes an element spreads: what
// they read outside the calls of package on and the markers, which carry it
// for the browser.
func (p *implicitPass) framedSpread(e parser.Expression) {
	expr, _, _ := p.goExpr(e)
	if expr == nil || !p.tracing() {
		return
	}
	ast.Inspect(expr, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.FuncLit:
			return false
		case *ast.CallExpr:
			_, marker := markers[rxCall(p.info, n)]
			if fn := funcOf(p.info, n); marker || fn != nil && isOnFunc(fn) {
				return false
			}
			if v := p.keyCall(n); v != nil {
				v.framed = true
			}
		case *ast.Ident:
			if v := p.vars[p.info.Uses[n]]; v != nil {
				v.framed = true
			}
		}
		return true
	})
}

// framedBind records the signal that call, a binding, binds as
// counted by the frame when its element is a select or a textarea.
func (p *implicitPass) framedBind(call *ast.CallExpr) {
	v := p.signalOf(call.Args[0])
	at, ok := p.f.sourcePosition(p.tf.Position(call.Pos()))
	if v == nil || !ok {
		return
	}
	if el := p.f.spreads[at]; el != nil && (el.name == "select" || el.name == "textarea") {
		v.framed = true
	}
}

// framed reports whether the frame of a layout that uses v, a signal traced
// in the file of r, may count it: itself, through a value Derived from it,
// or in a component it is given to (seen once each).
func (r *rewriter) framed(v *signalVar, seen map[*signalVar]bool) bool {
	if seen[v] {
		return false
	}
	seen[v] = true
	if v.framed || v.read != nil {
		return true
	}
	for _, d := range v.dependents {
		if r.framed(d, seen) {
			return true
		}
	}
	return slices.ContainsFunc(slices.Concat(v.passes, v.blockPasses), func(to passedTo) bool {
		owner := r.pf.owners[to.name]
		if to.unread || to.other || owner == nil || owner.f.renderKeys == nil {
			return true
		}
		params := owner.f.renderKeys.params[to.name]
		return to.index >= len(params) || params[to.index] == nil || owner.framed(params[to.index], seen)
	})
}

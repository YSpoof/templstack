package templgen

import (
	"go/ast"
	"go/types"
	"slices"

	"github.com/yspoof/templstack/internal/transpile"
)

// rowWrites records the writes of js, a handler's translation, that run
// after the handler waited (transpile.JS.LateWrites), for rowWarnings.
func (r *rewriter) rowWrites(js transpile.JS) {
	r.lateRows = append(r.lateRows, js.LateWrites...)
}

// rowWarnings warns for each recorded write that sets a signal the
// template declares with State inside a loop: such state follows the row's
// position, so when the list changes while the call waits, the write lands
// on another row's state. A component called per row is not followed. A
// loop the browser renders (a block) keeps its rows' state by key, so a
// write there reaches its own row: silent.
func (r *rewriter) rowWarnings() {
	for _, w := range r.lateRows {
		if r.rowState(w.Signal) {
			name := w.Signal.Name()
			r.warnAt(w.Pos, name+" is set after the handler waited for a procedure call, a stream, ui.CopyText or a resource read, and "+name+
				" is State declared inside a loop, which follows the row's position: when the list changes while the call waits, "+
				"the write lands on another row's state; keep row state in the list's signal (BindAt) or refresh the shard from the procedure (cx.Refresh)")
		}
	}
}

// rowState reports whether v is declared as {{ v := State(ctx, ...) }}
// inside a loop of the template.
func (r *rewriter) rowState(v *types.Var) bool {
	var decl ast.Node
	var loops []ast.Node
	ast.Inspect(r.ast, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.ForStmt, *ast.RangeStmt:
			loops = append(loops, n)
		case *ast.AssignStmt:
			for i, lhs := range n.Lhs {
				if id, ok := lhs.(*ast.Ident); ok && r.pkg.Info.Defs[id] == v && i < len(n.Rhs) && isStateCall(rxCall(r.pkg.Info, n.Rhs[i])) {
					decl = n
				}
			}
		}
		return true
	})
	if decl == nil || slices.ContainsFunc(r.built, func(b ast.Stmt) bool { return within(decl, b) }) {
		return false
	}
	return slices.ContainsFunc(loops, func(loop ast.Node) bool { return within(decl, loop) })
}

// within reports whether n lies inside outer.
func within(n, outer ast.Node) bool {
	return outer.Pos() <= n.Pos() && n.End() <= outer.End()
}

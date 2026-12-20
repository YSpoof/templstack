package templgen

import (
	"fmt"
	"go/ast"
)

// The rewrite's side of render keys (renderkeys.go): once every file of the
// package was walked and its blocks built, a traced signal's uses are
// judged across the components it is given to and the blocks that stop.

// renderReason returns the first use of v, a signal traced in the file of
// r, that the browser does not follow, through the Derived values of it
// and the components it is given to, or "" when every use is followed.
// v.unread then tells that the reason is a component the generator does
// not read.
func (r *rewriter) renderReason(v *signalVar) string {
	if v.resolved || v.resolving {
		return v.reason
	}
	v.resolving = true
	reason, unread := v.read, false
	for _, n := range v.blocks {
		if pb := r.pageBlocks[n]; reason == "" && pb != nil && pb.stop != nil {
			reason = "a read in a block that stops, which the server alone renders"
		}
	}
	for _, to := range v.passes {
		if reason == "" {
			reason, unread = r.passReason(to)
		}
	}
	for _, d := range v.dependents {
		if reason == "" {
			reason, unread = r.renderReason(d), d.unread
		}
	}
	v.resolving, v.resolved, v.reason, v.unread = false, true, reason, unread
	return reason
}

// passReason returns why a signal given to the component to is a render
// key: the component's own first use of the parameter the browser does not
// follow; or, conservatively, that the generator does not read the
// component (one of another package or module, a method, a component
// value), unread true.
func (r *rewriter) passReason(to passedTo) (reason string, unread bool) {
	cannot := fmt.Sprintf("given to %s, which the generator does not read (a component of another package or module, a method or a component value)", to.text)
	owner := r.pf.owners[to.name]
	if to.unread || to.other || owner == nil || owner.f.renderKeys == nil {
		return cannot, true
	}
	params := owner.f.renderKeys.params[to.name]
	if to.index >= len(params) || params[to.index] == nil {
		return cannot, true
	}
	v := params[to.index]
	if reason := owner.renderReason(v); reason != "" {
		return reason + " in " + to.name, v.unread
	}
	return "", false
}

// renderKey reports whether call, a Query or QueryFlag call of the file,
// declares a render key.
func (r *rewriter) renderKey(call *ast.CallExpr) bool {
	if r.f.renderKeys == nil {
		return false
	}
	at := r.source(call.Pos())
	for _, v := range r.f.renderKeys.keys {
		if v.at == at {
			return r.renderReason(v) != ""
		}
	}
	return false
}

// renderKeyEdits returns the edits that write each Query and QueryFlag call
// of a render key as templstackref.RenderKey(call), and adds the warnings
// of the Sets of render keys and the fields bound to them.
func (r *rewriter) renderKeyEdits() []edit {
	if r.f.renderKeys == nil {
		return nil
	}
	var edits []edit
	ast.Inspect(r.ast, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		if name := rxCall(r.pkg.Info, call); (name == "Query" || name == "QueryFlag") && r.renderKey(call) {
			start, end := r.offset(call.Pos()), r.offset(call.End())
			edits = append(edits, edit{start, start, refAlias + ".RenderKey("}, edit{end, end, ")"})
		}
		return true
	})
	for _, w := range r.f.renderKeys.warns {
		if reason := r.renderReason(w.v); reason != "" {
			format := w.format
			if w.v.unread {
				format = unreadFormats[format]
			}
			w.at.Msg = fmt.Sprintf(format, w.name, w.v.key, reason)
			r.warns = append(r.warns, w.at)
		}
	}
	return edits
}

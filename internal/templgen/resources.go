package templgen

import (
	"cmp"
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"slices"

	"github.com/a-h/templ/parser/v2"

	"github.com/yspoof/templstack/internal/transpile"
)

// Resources: a read of a resource, res.Get(ctx, args...), is state for the
// generator (isState): an expression that reads one becomes a browser
// binding, and an if, a for or a switch a block. On the server the read runs
// the resource's function; the page carries the arguments and the whole
// result of the reads the browser follows, so it binds them without asking.
// Those reads, and only those, are written with a consumer's context,
// res.Get(templstackref.Consumed(ctx), args...): a read in the expression
// of a marker that becomes a binding (a text, an attribute, a toggle, a
// derived value, an Effect's value, a leave guard's condition) and a read
// in a block, header or body. A read the server alone makes, in a {{ }}
// statement outside a block, a structure opted out or a component's
// argument, keeps the plain context and carries nothing. A read in a
// handler or an Effect's function is the browser's own request: it keeps
// the plain context too, and its Go never runs on the server.

// resourceGet reports whether call is a resource's Get, res.Get(ctx, ...).
func resourceGet(info *types.Info, call *ast.CallExpr) bool {
	sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if !ok || len(call.Args) == 0 {
		return false
	}
	s := info.Selections[sel]
	return s != nil && s.Kind() == types.MethodVal && s.Obj().Name() == "Get" && transpile.IsResource(s.Recv())
}

// resourceReads returns, for each read of a resource in the generated Go
// whose context is a variable, the edit that writes it as a consumer's
// read: ctx becomes templstackref.Consumed(ctx). The rewrite applies only
// those of the reads the browser follows (followedReads, blockReads).
func (r *rewriter) resourceReads() []edit {
	var edits []edit
	ast.Inspect(r.ast, func(n ast.Node) bool {
		if call, ok := n.(*ast.CallExpr); ok && resourceGet(r.pkg.Info, call) {
			if id, ok := ast.Unparen(call.Args[0]).(*ast.Ident); ok {
				edits = append(edits, edit{r.offset(id.Pos()), r.offset(id.End()), refAlias + ".Consumed(" + id.Name + ")"})
			}
		}
		return true
	})
	return edits
}

// followedReads returns the consumer edits of the reads in the expression
// src[start:end] of a marker that becomes a binding, relative to start,
// but for those inside the edits beside, which replace their text.
func (r *rewriter) followedReads(start, end int, beside []edit) []edit {
	var out []edit
	for _, e := range r.consumers {
		if start <= e.start && e.end <= end {
			out = append(out, edit{e.start - start, e.end - start, e.text})
		}
	}
	out = outside(out, beside)
	for _, e := range out {
		r.follow(start + e.start)
	}
	return out
}

// follow records that the read whose context starts at offset is a
// consumer's.
func (r *rewriter) follow(offset int) {
	if r.followed == nil {
		r.followed = map[int]bool{}
	}
	r.followed[offset] = true
}

// followedText returns the text of n, an expression the browser follows,
// with its form calls rewritten and its resource reads a consumer's.
func (r *rewriter) followedText(n ast.Node) string {
	start, end := r.offset(n.Pos()), r.offset(n.End())
	forms := r.innerForms(start, end)
	return string(apply(r.f.src[start:end], append(forms, r.followedReads(start, end, forms)...)))
}

// blockReads returns the consumer edits of the reads inside the statement
// of a block, from start to end in the generated Go.
func (r *rewriter) blockReads(start, end int) []edit {
	return slices.DeleteFunc(slices.Clone(r.consumers), func(e edit) bool { return e.start < start || end < e.end })
}

// outside returns the edits of list that no edit of others replaces: one
// inside a marker call's or a form call's text is applied in that text, or
// not at all.
func outside(list, others []edit) []edit {
	return slices.DeleteFunc(list, func(e edit) bool {
		return slices.ContainsFunc(others, func(o edit) bool { return o.start < o.end && o.start <= e.start && e.end <= o.end })
	})
}

// waitStops is the warning for a derived value of a resource read in a
// handler, an Effect's function or a ui.After function; %s are the read,
// the resource and the derived value.
const waitStops = "%s reads a value derived from the resource %s: while the value waits for the resource's answer, the read stops this function; read the resource here (%s.Get, which waits for it), or show %s on the page"

// derivedWaits warns for each read, in the function literal of a handler,
// a trigger or an Effect, of a derived value whose expression reads a
// resource, directly or through other derived values, when the file reads
// it nowhere else: the browser loads the value only for a binding that
// shows it, so the read would stop the function.
func (r *rewriter) derivedWaits() {
	info := r.pkg.Info
	values := map[types.Object]ast.Expr{} // each derived value's expression
	ast.Inspect(r.ast, func(n ast.Node) bool {
		if as, ok := n.(*ast.AssignStmt); ok && len(as.Lhs) == len(as.Rhs) {
			for i, rhs := range as.Rhs {
				if id, ok := as.Lhs[i].(*ast.Ident); ok && rxCall(info, rhs) == "Derived" {
					values[info.ObjectOf(id)] = ast.Unparen(rhs).(*ast.CallExpr).Args[1]
				}
			}
		}
		return true
	})
	if len(values) == 0 {
		return
	}
	var handlers []ast.Node
	for call := range r.nested {
		for _, fl := range r.handlerLiterals(call) {
			handlers = append(handlers, fl)
		}
	}
	inHandler := func(p token.Pos) bool {
		return slices.ContainsFunc(handlers, func(h ast.Node) bool { return h.Pos() <= p && p < h.End() })
	}
	// A derived value is shown when the file reads it outside a handler and
	// outside the expressions of derived values, or in the expression of
	// one that is shown.
	shown := map[types.Object]bool{}
	feeds := map[types.Object][]types.Object{} // the derived values whose expression reads each
	for id, obj := range info.Uses {
		if values[obj] == nil || inHandler(id.Pos()) || int(id.Pos()) < r.tf.Base() || r.tf.Base()+r.tf.Size() < int(id.Pos()) {
			continue
		}
		reader := types.Object(nil)
		for d, v := range values {
			if v.Pos() <= id.Pos() && id.Pos() < v.End() {
				reader = d
			}
		}
		if reader == nil {
			shown[obj] = true
		} else {
			feeds[obj] = append(feeds[obj], reader)
		}
	}
	var isShown func(obj types.Object, seen map[types.Object]bool) bool
	isShown = func(obj types.Object, seen map[types.Object]bool) bool {
		seen[obj] = true
		return shown[obj] || slices.ContainsFunc(feeds[obj], func(d types.Object) bool { return !seen[d] && isShown(d, seen) })
	}
	var resourceOf func(obj types.Object, seen map[types.Object]bool) string
	resourceOf = func(obj types.Object, seen map[types.Object]bool) string {
		name := ""
		seen[obj] = true
		ast.Inspect(values[obj], func(n ast.Node) bool {
			if call, ok := n.(*ast.CallExpr); ok && name == "" {
				sel, _ := ast.Unparen(call.Fun).(*ast.SelectorExpr)
				switch {
				case resourceGet(info, call):
					name = types.ExprString(sel.X)
				case sel != nil && sel.Sel.Name == "Get":
					if x, ok := ast.Unparen(sel.X).(*ast.Ident); ok && values[info.Uses[x]] != nil && !seen[info.Uses[x]] {
						name = resourceOf(info.Uses[x], seen)
					}
				}
			}
			return name == ""
		})
		return name
	}
	var reads []*ast.CallExpr
	for _, h := range handlers {
		ast.Inspect(h, func(n ast.Node) bool {
			if call, ok := n.(*ast.CallExpr); ok {
				reads = append(reads, call)
			}
			return true
		})
	}
	slices.SortFunc(reads, func(a, b *ast.CallExpr) int { return cmp.Compare(a.Pos(), b.Pos()) })
	reads = slices.Compact(reads)
	for _, call := range reads {
		sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
		if !ok || sel.Sel.Name != "Get" || len(call.Args) != 0 {
			continue
		}
		x, ok := ast.Unparen(sel.X).(*ast.Ident)
		if !ok || values[info.Uses[x]] == nil || isShown(info.Uses[x], map[types.Object]bool{}) {
			continue
		}
		if res := resourceOf(info.Uses[x], map[types.Object]bool{}); res != "" && !readFirst(info, handlers, call, res) {
			r.warnAt(call.Pos(), fmt.Sprintf(waitStops, types.ExprString(call), res, res, x.Name))
		}
	}
}

// readFirst reports whether the handler around read reads the resource res
// itself before it, the warning's remedy: that read waits for the answer.
func readFirst(info *types.Info, handlers []ast.Node, read *ast.CallExpr, res string) bool {
	found := false
	for _, h := range handlers {
		if h.Pos() > read.Pos() || read.Pos() >= h.End() {
			continue
		}
		ast.Inspect(h, func(n ast.Node) bool {
			if call, ok := n.(*ast.CallExpr); ok && call.Pos() < read.Pos() && resourceGet(info, call) {
				found = found || types.ExprString(ast.Unparen(call.Fun).(*ast.SelectorExpr).X) == res
			}
			return !found
		})
	}
	return found
}

// resourceArgOnce is the warning for a resource read in a component's
// argument outside a block; %s are the read and its text.
const resourceArgOnce = "%s is read once here: a component given the value does not show a later refresh or argument change; read the resource in the component, or keep the first value with {{ v := %s }}"

// resourceArg warns at arg, an argument of a component call that stands at
// offset in the value of e, outside a block, when it reads a resource
// outside a function literal: the server reads it alone.
func (p *implicitPass) resourceArg(e parser.Expression, offset int, arg ast.Expr) {
	if p.inBlock > 0 || p.static > 0 {
		return
	}
	read := firstCall(arg, func(call *ast.CallExpr) bool { return resourceGet(p.info, call) })
	if read == nil {
		return
	}
	if clause, said := p.readOnce(arg.Pos(), noRenderAgain); said {
		text := types.ExprString(read)
		p.warnAt(shifted(e.Range.From, e.Value, offset+int(read.Pos()-arg.Pos())), fmt.Sprintf(resourceArgOnce, text, text)+clause)
	}
}

// firstCall returns the first call in arg, outside function literals, that
// match reports, or nil.
func firstCall(arg ast.Expr, match func(*ast.CallExpr) bool) *ast.CallExpr {
	var found *ast.CallExpr
	ast.Inspect(arg, func(n ast.Node) bool {
		if _, lit := n.(*ast.FuncLit); lit || found != nil {
			return false
		}
		if call, ok := n.(*ast.CallExpr); ok && match(call) {
			found = call
		}
		return found == nil
	})
	return found
}

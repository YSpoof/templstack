package templgen

import (
	"cmp"
	"go/ast"
	"go/constant"
	"go/types"
	"strconv"

	"github.com/yspoof/templstack/internal/transpile"
)

// handler returns the generated form of call, a call of a handler function
// of package on, which binds its handler to the element that spread is
// spread on, or, inside on.Window or on.Document, to t. spread is call
// itself for an element's handler, and the wrapper's call otherwise. A
// handler with options is written as HandlerRef, which keeps them; one that
// calls e.PreventDefault() as ActiveHandlerRef.
func (r *rewriter) handler(spread, call *ast.CallExpr, typeArgs string, m marker, t target) (string, bool) {
	if !r.placed(spread) {
		r.errorAt(spread.Pos(), "a handler of package on can only be spread directly into an element, as <button { on.Click(...)... }>"+forwarded)
		return "", false
	}
	args := call.Args
	event, handler, options, name := strconv.Quote(m.event), args[0], args[1:], m.event
	if m.event == "" && isUIEvent(r.pkg.Info.TypeOf(args[0])) {
		return r.serverEvent(call, typeArgs, t)
	}
	if m.event == "" { // on.Event(name, handler, options...)
		if !r.constantName(args[0], "event name", "my-event") {
			return "", false
		}
		problem, warning := customEventProblem(constant.StringVal(r.pkg.Info.Types[args[0]].Value), t, r.capturing(args[2:]))
		if problem != "" {
			r.errorAt(args[0].Pos(), problem)
			return "", false
		}
		if warning != "" {
			r.warnAt(args[0].Pos(), warning)
		}
		event, handler, options, name = r.text(args[0]), args[1], args[2:], constant.StringVal(r.pkg.Info.Types[args[0]].Value)
	} else if problem := targetProblem(m.event, m.target, t, r.capturing(args[1:])); problem != "" {
		r.errorAt(call.Pos(), problem)
		return "", false
	}
	prevents := r.preventsDefault(r.handlerBody(handler))
	opts, ok := r.handlerOptions(call, options, name, m.event == "", t, prevents)
	if !ok || t != 0 && !r.readsNoElement(handler, t) {
		return "", false
	}
	js, ok := r.translateHandler(handler)
	if !ok {
		return "", false
	}
	r.rowWrites(js)
	expr, ok := r.wrapped(handler, js)
	if !ok {
		return "", false
	}
	if !r.ctx(call) {
		return "", false
	}
	ref := strconv.Quote(r.add(js))
	if js.PreventsDefault {
		// The listener must not be passive: the marker carries active.
		opts = cmp.Or(opts, r.form("Options", ""))
		return r.form("ActiveHandlerRef", typeArgs, append([]string{"ctx", strconv.Quote(handlerKind(t)), event, ref, opts, expr}, js.CaptureExprs...)...), true
	}
	if opts != "" {
		return r.form("HandlerRef", typeArgs, append([]string{"ctx", strconv.Quote(handlerKind(t)), event, ref, opts, expr}, js.CaptureExprs...)...), true
	}
	return r.form(handlerForm(t), typeArgs, append([]string{"ctx", event, ref, expr}, js.CaptureExprs...)...), true
}

// serverEvent returns the generated form of on.Event(ev, handler,
// options...) for ev of type ui.Event, a server event (ui.NewEvent): a
// window handler written as ServerEventRef, whose marker carries the option
// server. The name is the value's, checked by the render; a server event
// arrives on the window and has no default action.
func (r *rewriter) serverEvent(call *ast.CallExpr, typeArgs string, t target) (string, bool) {
	ev, handler, options := call.Args[0], call.Args[1], call.Args[2:]
	if t != onWindow {
		r.errorAt(ev.Pos(), "a server event arrives on the window: write { on.Window(on.Event("+r.text(ev)+", func(e Event) { ... }))... }")
		return "", false
	}
	if prevents := r.preventsDefault(r.handlerBody(handler)); prevents != nil {
		r.errorAt(prevents.Pos(), "a server event has no default action to prevent: remove "+r.text(prevents))
		return "", false
	}
	opts, ok := r.handlerOptions(call, options, r.text(ev), true, t, nil)
	if !ok || !r.readsNoElement(handler, t) {
		return "", false
	}
	js, ok := r.translateHandler(handler)
	if !ok {
		return "", false
	}
	expr, ok := r.wrapped(handler, js)
	if !ok || !r.ctx(call) {
		return "", false
	}
	opts = cmp.Or(opts, r.form("Options", ""))
	ref := strconv.Quote(r.add(js))
	return r.form("ServerEventRef", typeArgs, append([]string{"ctx", "string(" + r.text(ev) + ")", ref, opts, expr}, js.CaptureExprs...)...), true
}

// isUIEvent reports whether t is ui.Event, a server event's type.
func isUIEvent(t types.Type) bool {
	named, ok := types.Unalias(t).(*types.Named)
	return ok && named.Obj().Pkg() != nil && named.Obj().Pkg().Path() == uiPath && named.Obj().Name() == "Event"
}

// handlerForm returns the generated form of a handler bound to t.
func handlerForm(t target) string {
	switch t {
	case onWindow:
		return "OnWindowRef"
	case onDocument:
		return "OnDocumentRef"
	}
	return "OnRef"
}

// wrapper returns the generated form of on.Window(h) or on.Document(h),
// whose target is t: the form of the handler call h, bound to t.
func (r *rewriter) wrapper(call *ast.CallExpr, t target) (string, bool) {
	inner, ok := ast.Unparen(call.Args[0]).(*ast.CallExpr)
	var m marker
	if ok {
		id, _, typeArgs := callee(r.f.src, r.tf, inner.Fun)
		if m, ok = r.marker(id); ok && m.kind == onKind {
			r.remove(id, inner.Fun)
			return r.handler(call, inner, typeArgs, m, t)
		}
		if ok && m.kind == triggerKind && valueTriggers[triggers[m.form]] {
			r.errorAt(inner.Pos(), "on."+m.form+" needs no wrapper: the runtime calls it for what it announces on the document, wherever its element stands; spread { on."+m.form+"(...)... } on the element")
			return "", false
		}
		if ok && m.kind == triggerKind {
			r.errorAt(inner.Pos(), "on."+m.form+" is a trigger of its element, not an event of "+t.noun()+": spread { on."+m.form+"(...)... } on the element")
			return "", false
		}
	}
	example := "on.Window(on.KeyDown(func(e Event) { ... }))"
	if t == onDocument {
		example = "on.Document(on.VisibilityChange(func() { ... }))"
	}
	r.errorAt(call.Args[0].Pos(), t.wrapper()+" takes one handler of package on, written inside it, as "+example)
	return "", false
}

// translateHandler translates the function of a handler or a trigger: a
// shared function given by name (transpile.Handler) or an expression.
func (r *rewriter) translateHandler(handler ast.Expr) (transpile.JS, bool) {
	id, ok := ast.Unparen(handler).(*ast.Ident)
	if !ok {
		return r.translate(handler)
	}
	js, err := transpile.Handler(r.pkg.Fset, r.pkg.Info, r.pkg.Files, id, transpile.Sources(r.f.sources))
	if err != nil {
		translationErrors(err, id.Pos(), r.errorAt, r.where)
		return transpile.JS{}, false
	}
	return js, true
}

// handlerBody is the function literal a handler runs: handler itself, or
// the literal of a shared function given by name. A name that is no
// shared function is returned as it is; translateHandler rejects it.
func (r *rewriter) handlerBody(handler ast.Expr) ast.Expr {
	if id, ok := ast.Unparen(handler).(*ast.Ident); ok {
		if lit := transpile.SharedLiteral(r.pkg.Info, r.pkg.Files, id); lit != nil {
			return lit
		}
	}
	return handler
}

// elementReaders are the methods of an rx.Event that read the element a
// handler is on.
var elementReaders = map[string]bool{
	"Value": true, "Checked": true, "Open": true, "ScrollLeft": true, "ScrollTop": true, "ScrollWidth": true,
	"ScrollHeight": true, "ClientWidth": true, "ClientHeight": true,
}

// readsNoElement reports whether the handler of a wrapper of target t
// leaves alone the elementReaders of its Event; it reports the error
// otherwise, at the name of a shared function given as the handler.
func (r *rewriter) readsNoElement(handler ast.Expr, t target) bool {
	ok := true
	body := r.handlerBody(handler)
	ast.Inspect(body, func(n ast.Node) bool {
		sel, isSel := n.(*ast.SelectorExpr)
		if !isSel || !elementReaders[sel.Sel.Name] {
			return true
		}
		if s := r.pkg.Info.Selections[sel]; s != nil && isRxEvent(s.Recv()) {
			msg := r.text(sel) + "() reads the element a handler is on, but a handler of " + t.wrapper() + " listens on " + t.noun() +
				", which has no element to read; keep what it needs in state"
			if body != handler {
				r.errorAt(handler.Pos(), "in function "+types.ExprString(handler)+": "+msg+" (at "+r.where(sel.Pos())+")")
			} else {
				r.errorAt(sel.Pos(), msg)
			}
			ok = false
		}
		return true
	})
	return ok
}

// preventsDefault returns the first call of PreventDefault on an rx.Event
// in handler, or nil. The translator checks where it stands.
func (r *rewriter) preventsDefault(handler ast.Expr) *ast.CallExpr {
	var found *ast.CallExpr
	ast.Inspect(handler, func(n ast.Node) bool {
		if c, ok := n.(*ast.CallExpr); ok && found == nil {
			if sel, ok := ast.Unparen(c.Fun).(*ast.SelectorExpr); ok && sel.Sel.Name == "PreventDefault" {
				if s := r.pkg.Info.Selections[sel]; s != nil && isRxEvent(s.Recv()) {
					found = c
				}
			}
		}
		return found == nil
	})
	return found
}

// isRxEvent reports whether t is rx.Event.
func isRxEvent(t types.Type) bool {
	named, ok := types.Unalias(t).(*types.Named)
	return ok && named.Obj().Pkg() != nil && named.Obj().Pkg().Path() == rxPath && named.Obj().Name() == "Event"
}

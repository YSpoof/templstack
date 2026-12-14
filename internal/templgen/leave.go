package templgen

import (
	"go/ast"
	"go/types"
	"strconv"
)

// leave rewrites ConfirmLeave(condition, message) to ConfirmLeaveRef(ctx,
// "ref", condition, message, captures...). The condition is always in the
// expression table, also one that reads no state: the browser reads it when
// a navigation starts. The message is rendered once on the server.
func (r *rewriter) leave(call *ast.CallExpr) (string, bool) {
	if r.spread(call) == nil {
		r.errorAt(call.Pos(), "ConfirmLeave can only be spread directly into an element, as <form { ConfirmLeave(...)... }>")
		return "", false
	}
	condition, message := call.Args[0], call.Args[1]
	if t := r.pkg.Info.Types[condition].Type; !isBasic(t, types.Bool) {
		r.errorAt(condition.Pos(), "the condition of ConfirmLeave has type "+types.TypeString(t, nil)+"; it takes a bool")
		return "", false
	}
	if t := r.pkg.Info.Types[message].Type; !isBasic(t, types.String) {
		r.errorAt(message.Pos(), "the message of ConfirmLeave has type "+types.TypeString(t, nil)+"; it takes a string")
		return "", false
	}
	// The message need not translate: it runs on the server only. The rule
	// for state is the translator's, by the types.
	if (&implicitPass{info: r.pkg.Info}).readsState(message) {
		r.errorAt(message.Pos(), "the message of ConfirmLeave is rendered once on the server; it cannot read state")
		return "", false
	}
	js, ok := r.translate(condition)
	if !ok {
		return "", false
	}
	text, ok := r.wrapped(condition, js)
	if !ok || !r.ctx(call) {
		return "", false
	}
	args := append([]string{"ctx", strconv.Quote(r.add(js)), text, r.text(message)}, js.CaptureExprs...)
	return r.form("ConfirmLeaveRef", "", args...), true
}

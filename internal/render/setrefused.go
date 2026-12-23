package render

// The ways out that the errors of a signal set while a template renders
// name: the server's panics (package rx) and the generator's errors and
// warnings (internal/templgen) give the same.

// SetLocal is the first: a local, clamped when the signal holds a number.
func SetLocal(number bool) string {
	if number {
		return "clamp into a local, as {{ n := min(p.Get(), last) }}, and render from n"
	}
	return "compute a local from its value and render from that"
}

// SetRedirect is the second, for URL state.
const SetRedirect = "or redirect to the corrected address: @ui.Redirect(to) in a page marked //templstack:server, a layout, an error page or a shard, cx.Redirect(to) in a resource"

// setArgument is a signal that the shard named shard received, while it
// renders (HoldArguments).
type setArgument struct {
	shard string
	id    ID
}

// HoldArguments marks the signals among args as arguments of the shard
// named shard, until release is called once its content is rendered: the
// shard may not Set them (rx.Signal.Set). In a render again they are signals
// rebuilt from the request, whose change the page never learns of.
func (rc *Context) HoldArguments(shard string, args []any) (release func()) {
	held := len(rc.arguments)
	for _, a := range args {
		if id, _, ok := SignalOf(a); ok {
			rc.arguments = append(rc.arguments, setArgument{shard, id})
		}
	}
	return func() { rc.arguments = rc.arguments[:held] }
}

// ArgumentOf returns the innermost shard under way that received the
// signal id as an argument.
func (rc *Context) ArgumentOf(id ID) (shard string, ok bool) {
	if rc == nil {
		return "", false
	}
	for i := len(rc.arguments) - 1; i >= 0; i-- {
		if a := rc.arguments[i]; a.id.Instance == id.Instance && a.id.N == id.N {
			return a.shard, true
		}
	}
	return "", false
}

package api

// PeekCases are reads with Peek: the value, untracked.
var PeekCases = map[string]any{
	"peekHandler": func() { label.Set(label.Peek() + "!") },
	"peekEffect":  func(v int) { count.Set(v + count.Peek()) },
	"peekDerived": total.Peek() + n,
	"peekBeside":  count.Get() + count.Peek(),
	// The receiver is evaluated as any expression, outside the untracked
	// read: what it reads on the way is followed, the signal it names is
	// not.
	"peekReceiver": opts.Value.Peek() + label.Get(),
}

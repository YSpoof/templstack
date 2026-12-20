package transpile_test

import "testing"

// Peek translates to $.peek, the browser's untracked read
// (browser/expr.js): a handler or an Effect's function reads the value
// without subscribing, and an expression that reads state only through Peek
// is not reactive: nothing follows it.
func TestPeek(t *testing.T) {
	for key, want := range map[string]struct {
		source   string
		reactive bool
	}{
		"peekHandler":  {`(label) => () => { label.set(($.peek(label) + "!")); }`, false},
		"peekEffect":   {`(count) => (v) => { count.set($.add(v, $.peek(count))); }`, false},
		"peekDerived":  {`(total, n) => $.add($.peek(total), n)`, false},
		"peekBeside":   {`(count) => $.add(count.get(), $.peek(count))`, true},
		"peekReceiver": {"(opts_Value, label) => ($.peek(opts_Value) + label.get())", true},
	} {
		js, err := apiCase(t, key)
		if err != nil {
			t.Errorf("%s: %v", key, err)
			continue
		}
		if js.Source != want.source || js.Reactive != want.reactive {
			t.Errorf("%s:\n got %s (reactive %v)\nwant %s (reactive %v)", key, js.Source, js.Reactive, want.source, want.reactive)
		}
	}
}

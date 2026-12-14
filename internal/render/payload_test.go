package render

import (
	"strings"
	"testing"
)

// A signal or derived value of interface type that holds nil is refused
// with an error, as a nil capture is, not with a panic.
func TestPayloadNilSignalValue(t *testing.T) {
	oldSignal, oldDerived := SignalOf, DerivedOf
	t.Cleanup(func() { SignalOf, DerivedOf = oldSignal, oldDerived })
	SignalOf = func(c any) (ID, any, bool) { return ID{N: 1}, nil, c == "signal" }
	DerivedOf = func(c any) (ID, any, string, []any, bool) { return ID{Key: 2, N: 2}, nil, "", nil, c == "derived" }
	for _, c := range []any{"signal", "derived"} {
		_, err := Payload([]any{c})
		if err == nil || !strings.Contains(err.Error(), "not a value of the reactive vocabulary") {
			t.Errorf("%s holding nil: %v", c, err)
		}
	}
}

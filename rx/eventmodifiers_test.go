package rx_test

import (
	"testing"

	"github.com/yspoof/templstack/rx"
)

// Requirement "Modifier keys of the event": on the server no modifier key
// is held.
func TestEventModifiersOnTheServer(t *testing.T) {
	e := rx.Event{}
	if e.CtrlKey() || e.ShiftKey() || e.AltKey() || e.MetaKey() {
		t.Error("a server event holds a modifier key")
	}
}

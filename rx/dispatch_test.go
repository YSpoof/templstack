package rx_test

import (
	"strings"
	"testing"

	"github.com/yspoof/templstack/rx"
)

// Scenario "Dispatch on the server".
func TestDispatchOnTheServerPanics(t *testing.T) {
	message := mustPanic(t, func() { rx.Dispatch("todo:saved", "x") })
	if !strings.Contains(message, "rx.Dispatch") {
		t.Errorf("panic %q does not name rx.Dispatch", message)
	}
}

// A detail that is not a text panics on the server as a text does.
func TestDispatchOfAStructOnTheServerPanics(t *testing.T) {
	message := mustPanic(t, func() { rx.Dispatch("app:state", struct{ Peer string }{"a"}) })
	if !strings.Contains(message, "rx.Dispatch") {
		t.Errorf("panic %q does not name rx.Dispatch", message)
	}
}

// On the server DetailOf returns its fallback.
func TestDetailOfOnTheServer(t *testing.T) {
	type pairing struct{ State string }
	if got := rx.DetailOf(rx.Event{}, pairing{"none"}); got != (pairing{"none"}) {
		t.Errorf("DetailOf = %v", got)
	}
	if got := rx.DetailOf(rx.Event{}, "x"); got != "x" {
		t.Errorf("DetailOf = %q", got)
	}
}

// On the server an event's detail is empty.
func TestEventDetailOnTheServer(t *testing.T) {
	if got := (rx.Event{}).Detail(); got != "" {
		t.Errorf("Detail() = %q", got)
	}
}

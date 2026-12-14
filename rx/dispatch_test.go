package rx_test

import (
	"strings"
	"testing"

	"github.com/yspoof/templstack/rx"
)

// Scenario "Dispatch on the server".
func TestDispatchOnTheServerPanics(t *testing.T) {
	message := func() (message string) {
		defer func() { message, _ = recover().(string) }()
		rx.Dispatch("todo:saved", "x")
		return ""
	}()
	if !strings.Contains(message, "rx.Dispatch") {
		t.Errorf("panic %q does not name rx.Dispatch", message)
	}
}

// On the server an event's detail is empty.
func TestEventDetailOnTheServer(t *testing.T) {
	if got := (rx.Event{}).Detail(); got != "" {
		t.Errorf("Detail() = %q", got)
	}
}

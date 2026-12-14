package rx_test

import (
	"testing"

	"github.com/yspoof/templstack/rx"
)

func TestIf(t *testing.T) {
	if got := rx.If(true, "shown", "hidden"); got != "shown" {
		t.Errorf("If(true) = %q, want %q", got, "shown")
	}
	if got := rx.If(false, "shown", "hidden"); got != "hidden" {
		t.Errorf("If(false) = %q, want %q", got, "hidden")
	}
}

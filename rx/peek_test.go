package rx_test

import (
	"context"
	"testing"

	"github.com/yspoof/templstack/rx"
	"github.com/yspoof/templstack/ui"
)

// On the server Peek reads what Get reads: the signal's current value, also
// after a Set, and a derived value's.
func TestPeekReadsAsGet(t *testing.T) {
	ctx := ui.NewContext(context.Background())
	count := rx.State(ctx, 41)
	if got := count.Peek(); got != 41 {
		t.Errorf("Peek() = %d, want 41", got)
	}
	count.Set(42)
	if got, want := count.Peek(), count.Get(); got != want {
		t.Errorf("Peek() = %d, Get() = %d", got, want)
	}
	total := rx.Derived(ctx, count.Get()*2)
	if got := total.Peek(); got != 84 {
		t.Errorf("Computed Peek() = %d, want 84", got)
	}
}

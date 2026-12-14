package rx_test

import (
	"context"
	"strings"
	"testing"

	"github.com/yspoof/templstack/rx"
	"github.com/yspoof/templstack/ui"
)

func TestSignalReadAfterWrite(t *testing.T) {
	count := rx.State(ui.NewContext(context.Background()), 41)
	count.Set(count.Get() + 1)
	if got := count.Get(); got != 42 {
		t.Fatalf("Get() = %d, want 42", got)
	}
}

func TestSignalCopySharesValue(t *testing.T) {
	name := rx.State(ui.NewContext(context.Background()), "a")
	alias := name
	alias.Set("b")
	if got := name.Get(); got != "b" {
		t.Fatalf("Get() = %q, want %q", got, "b")
	}
}

func TestSignalsOfOneRenderHaveDistinctIdentities(t *testing.T) {
	ctx := ui.NewContext(context.Background())
	first, second := rx.State(ctx, 1), rx.State(ctx, 1)
	first.Set(2)
	if second.Get() != 1 {
		t.Fatalf("second signal changed with the first")
	}
}

func TestStateWithoutRenderContextPanics(t *testing.T) {
	defer func() {
		p, _ := recover().(string)
		if !strings.Contains(p, "ui.Page") || !strings.Contains(p, "rx.State") {
			t.Errorf("panic %q, want one naming rx.State and ui.Page", p)
		}
	}()
	rx.State(context.Background(), 1)
}

// Scenario "Called in a render": SetOptimistic panics on the server, names
// itself, and leaves the signal as it was.
func TestSetOptimisticOnTheServerPanics(t *testing.T) {
	done := rx.State(ui.NewContext(context.Background()), false)
	message := func() (message string) {
		defer func() { message, _ = recover().(string) }()
		done.SetOptimistic(true)
		return ""
	}()
	if !strings.Contains(message, "SetOptimistic") || !strings.Contains(message, "browser only") {
		t.Errorf("panic %q does not name SetOptimistic and the browser", message)
	}
	if done.Get() {
		t.Error("the signal changed")
	}
}

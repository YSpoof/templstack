package rx_test

import (
	"context"
	"strconv"
	"strings"
	"testing"

	wire "github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/rx"
	"github.com/yspoof/templstack/rx/ref"
	"github.com/yspoof/templstack/ui"
)

// payloadJSON returns the payload a render without a signal table writes
// for captures.
func payloadJSON(t *testing.T, captures ...any) string {
	t.Helper()
	payload, err := wire.Payload(captures)
	if err != nil {
		t.Fatal(err)
	}
	return payload
}

func TestDerivedWithoutReference(t *testing.T) {
	ctx := ui.NewContext(context.Background())
	first := rx.State(ctx, 1)
	total := rx.Derived(ctx, first.Get()*2)
	if got := total.Get(); got != 2 {
		t.Errorf("Get() = %d, want 2", got)
	}
	// Not rewritten: a signal entry of its own identity, which the browser
	// keeps constant.
	if got, want := payloadJSON(t, total), `[[1,"i","2"]]`; got != want {
		t.Errorf("payload %s, want %s", got, want)
	}
}

func TestDerivedIsNotASignal(t *testing.T) {
	ctx := ui.NewContext(context.Background())
	count := rx.State(ctx, 4)
	for _, d := range []any{rx.Derived(ctx, 1), ref.DerivedRef(ctx, "3f2a.1", 1, count)} {
		if _, _, ok := wire.SignalOf(d); ok {
			t.Errorf("%T looks like a signal to the payload writer", d)
		}
	}
}

func TestDerivedRefEntry(t *testing.T) {
	ctx := ui.NewContext(context.Background())
	count := rx.State(ctx, 4)
	step := 3
	total := ref.DerivedRef(ctx, "3f2a.1", count.Get()+step, count, step)
	if got := total.Get(); got != 7 {
		t.Errorf("Get() = %d, want 7", got)
	}
	// In full, then later in the same payload the short form.
	if got, want := payloadJSON(t, total, total), `[[1,"=","3f2a.1",[[0,"i","4"],"3"]],[1,"="]]`; got != want {
		t.Errorf("payload %s, want %s", got, want)
	}
}

// TestDerivedChainIsLinear writes a chain of 30 derived values, each using
// the previous one twice (a diamond at every step). Written in full at
// every use, the entry would double with each step.
func TestDerivedChainIsLinear(t *testing.T) {
	ctx := ui.NewContext(context.Background())
	var d any = rx.State(ctx, 1)
	for k := range 30 {
		d = ref.DerivedRef(ctx, "a.0", k, d, d)
	}
	got := payloadJSON(t, d)
	if len(got) > 30*40 {
		t.Fatalf("entry of %d bytes for 30 steps", len(got))
	}
	for id := 1; id <= 30; id++ {
		full := "[" + strconv.Itoa(id) + `,"=","a.0",`
		short := "[" + strconv.Itoa(id) + `,"="]`
		if strings.Count(got, full) != 1 || (id < 30 && strings.Count(got, short) != 1) {
			t.Errorf("identity %d: %d full and %d short entries in %s", id, strings.Count(got, full), strings.Count(got, short), got)
		}
	}
	// The first occurrence comes first in the text, where the browser
	// reads it before the short form.
	if strings.Index(got, `[1,"=","a.0"`) > strings.Index(got, `[1,"="]`) {
		t.Errorf("short form before the full entry: %s", got)
	}
}

// TestDerivedOfAnotherRender captures a signal of another render in a
// derived value: creating it fails, before its entry could carry the
// foreign identity.
func TestDerivedOfAnotherRender(t *testing.T) {
	shared := rx.State(ui.NewContext(context.Background()), 1)
	ctx := ui.NewContext(context.Background())
	if msg := mustPanic(t, func() { ref.DerivedRef(ctx, "3f2a.1", shared.Get()+1, shared) }); !strings.Contains(msg, "another render") || !strings.HasPrefix(msg, "rx.Derived: ") {
		t.Errorf("panic %q", msg)
	}
}

package rx_test

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/yspoof/templstack/rx"
	"github.com/yspoof/templstack/rx/ref"
)

// Use called twice for one handle in one render declares two signals of
// one key, as the direct call twice does: no panic, two signals with two
// entries that differ in their id alone, and a third that disagrees still
// panics.
func TestStoredUseTwice(t *testing.T) {
	ctx := pageAt("/")
	a, b := sharedPlaying.Use(ctx), sharedPlaying.Use(ctx)
	entry := func(ctx context.Context, s any) string {
		items := ref.AttrRef(ctx, "title", "00000a5e.0", "x", s).Items()
		return fmt.Sprint(items[1].Value)
	}
	for id, s := range []any{a, b} {
		want := fmt.Sprintf(`[[%d,"t","",["m","playing"]]]`, id)
		if got := entry(ctx, s); !strings.HasSuffix(got, " b title "+want) {
			t.Errorf("signal %d: entry %q, want it to end in %q", id, got, want)
		}
	}
	if got := mustPanic(t, func() { rx.Memory(ctx, "playing", "x") }); !strings.Contains(got, `key "playing" declared in this render with another type or initial value`) {
		t.Errorf("panic %q", got)
	}
}

package rx_test

import (
	"context"
	"fmt"
	"strings"
	"testing"

	irender "github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/rx"
	"github.com/yspoof/templstack/rx/ref"
)

// sharedPlaying, sharedTheme, sharedSeen and sharedCart are handles as a package declares
// them once.
var (
	sharedPlaying = rx.NewMemoryState("playing", "")
	sharedTheme   = rx.NewLocalState("theme", "light")
	sharedSeen    = rx.NewSessionState("seen", false)
	sharedCart    = rx.NewBroadcastState("cart", 0)
)

// Use is the direct declaration of the handle's kind, key and initial: the
// same value, the same binding in the entry, one signal with a direct call
// that agrees, and the same panic for one that does not.
func TestStoredUseIsTheDirectCall(t *testing.T) {
	for _, c := range []struct {
		name   string
		use    func(ctx context.Context) any
		direct func(ctx context.Context) any
		other  func(ctx context.Context)
		want   string
	}{
		{"Memory",
			func(ctx context.Context) any { return sharedPlaying.Use(ctx) },
			func(ctx context.Context) any { return rx.Memory(ctx, "playing", "") },
			func(ctx context.Context) { rx.Memory(ctx, "playing", "x") },
			`Memory: key "playing" declared in this render with another type or initial value`},
		{"LocalStorage",
			func(ctx context.Context) any { return sharedTheme.Use(ctx) },
			func(ctx context.Context) any { return rx.LocalStorage(ctx, "theme", "light") },
			func(ctx context.Context) { rx.LocalStorage(ctx, "theme", 1) },
			`LocalStorage: key "theme" declared in this render with another type or initial value`},
		{"SessionStorage",
			func(ctx context.Context) any { return sharedSeen.Use(ctx) },
			func(ctx context.Context) any { return rx.SessionStorage(ctx, "seen", false) },
			func(ctx context.Context) { rx.SessionStorage(ctx, "seen", true) },
			`SessionStorage: key "seen" declared in this render with another type or initial value`},
		{"Broadcast",
			func(ctx context.Context) any { return sharedCart.Use(ctx) },
			func(ctx context.Context) any { return rx.Broadcast(ctx, "cart", 0) },
			func(ctx context.Context) { rx.Broadcast(ctx, "cart", 1) },
			`Broadcast: key "cart" declared in this render with another type or initial value`},
	} {
		// entry is the marker's payload, without the render's own prefix.
		entry := func(ctx context.Context, s any) string {
			items := ref.AttrRef(ctx, "title", "00000a5e.0", "x", s).Items()
			if len(items) != 2 {
				t.Fatalf("%s: items %v", c.name, items)
			}
			_, payload, _ := strings.Cut(fmt.Sprint(items[1].Value), " ")
			return payload
		}
		viaHandle, viaCall := pageAt("/"), pageAt("/")
		if got, want := entry(viaHandle, c.use(viaHandle)), entry(viaCall, c.direct(viaCall)); got != want {
			t.Errorf("%s: entry %q, want the direct call's %q", c.name, got, want)
		}
		ctx := pageAt("/")
		c.use(ctx)
		c.direct(ctx) // agrees: one signal
		if got := mustPanic(t, func() { c.use(ctx); c.other(ctx) }); !strings.Contains(got, c.want) {
			t.Errorf("%s: panic %q, want %q", c.name, got, c.want)
		}
		ctx = pageAt("/")
		if got := mustPanic(t, func() { c.other(ctx); c.use(ctx) }); !strings.Contains(got, c.want) {
			t.Errorf("%s, handle second: panic %q, want %q", c.name, got, c.want)
		}
	}
	if got := sharedPlaying.Use(pageAt("/")).Get(); got != "" {
		t.Errorf("value %q", got)
	}
}

// A constructor checks the key and the initial value when the package
// starts, with the messages of the direct call under its own name.
func TestStoredConstructorChecks(t *testing.T) {
	for _, c := range []struct {
		name string
		f    func()
		want string
	}{
		{"key rule", func() { rx.NewMemoryState("templstack:x", 0) }, `NewMemoryState: key "templstack:x" is not an ASCII letter followed by ASCII letters, digits, ., _, - and :, at most 64 bytes, not starting with templstack`},
		{"empty key", func() { rx.NewLocalState("", 0) }, `NewLocalState: key "" is not`},
		{"outside the vocabulary", func() { rx.NewSessionState("k", int64(1)) }, `NewSessionState: key "k": type int64 is not a value of the reactive vocabulary`},
		{"cannot travel", func() { rx.NewLocalState("m", map[string]int{}) }, `NewLocalState: key "m": `},
		{"too long", func() { rx.NewMemoryState("big", strings.Repeat("a", irender.StoredBytes)) }, `NewMemoryState: key "big": its initial value is longer than 65536 bytes`},
	} {
		if got := mustPanic(t, c.f); !strings.Contains(got, c.want) {
			t.Errorf("%s: panic %q, want %q", c.name, got, c.want)
		}
	}
}

// A zero StoredHandle, which no constructor made, declares nothing: Use panics
// at the key rule.
func TestStoredZeroValue(t *testing.T) {
	var zero rx.StoredHandle[int]
	if got := mustPanic(t, func() { zero.Use(pageAt("/")) }); !strings.Contains(got, `key "" is not`) {
		t.Errorf("panic %q", got)
	}
}

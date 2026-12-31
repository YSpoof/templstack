package rx_test

import (
	"context"
	"strings"
	"testing"

	irender "github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/rx"
	"github.com/yspoof/templstack/rx/ref"
)

// tabEntry returns the marker of an attribute that reads s.
func tabEntry(t *testing.T, ctx context.Context, s any) any {
	t.Helper()
	items := ref.AttrRef(ctx, "title", "00000a5e.0", "x", s).Items()
	if len(items) != 2 {
		t.Fatalf("items %v", items)
	}
	return items[1].Value
}

// Broadcast is a storage kind of its own, b, with the key rule, the type
// rules, the size limit and the agreement of Memory; a key of Broadcast and
// the same key of any other kind are two signals.
func TestBroadcastDeclarations(t *testing.T) {
	ctx := pageAt("/")
	cart := rx.Broadcast(ctx, "cart", []string{})
	rx.Broadcast(ctx, "cart", []string{})
	rx.Memory(ctx, "cart", "")
	rx.LocalStorage(ctx, "cart", 0)
	rx.Leader(ctx, "cart")
	if len(cart.Get()) != 0 {
		t.Errorf("value %v", cart.Get())
	}
	if got, want := tabEntry(t, ctx, cart), irender.Marker(ctx, `b title [[0,"[t]",[],["b","cart"]]]`); got != want {
		t.Errorf("got %v, want %q", got, want)
	}
	const disagree = `Broadcast: key "n" declared in this render with another type or initial value`
	for _, c := range []struct {
		name string
		f    func(ctx context.Context)
		want string
	}{
		{"another initial", func(ctx context.Context) { rx.Broadcast(ctx, "n", 1); rx.Broadcast(ctx, "n", 2) }, disagree},
		{"another type", func(ctx context.Context) { rx.Broadcast(ctx, "n", 1); rx.Broadcast(ctx, "n", "1") }, disagree},
		{"another field", func(ctx context.Context) {
			rx.Broadcast(ctx, "n", memTrack{"a", nil, 1})
			rx.Broadcast(ctx, "n", memTrack{"a", nil, 2})
		}, disagree},
		{"outside the vocabulary", func(ctx context.Context) { rx.Broadcast(ctx, "n", int64(1)) }, `Broadcast: key "n": type int64 is not a value of the reactive vocabulary`},
		{"cannot travel", func(ctx context.Context) { rx.Broadcast(ctx, "m", map[string]int{}) }, `Broadcast: key "m": `},
		{"too long", func(ctx context.Context) { rx.Broadcast(ctx, "big", strings.Repeat("a", irender.StoredBytes)) }, `Broadcast: key "big": its initial value is longer than 65536 bytes`},
		{"key rule", func(ctx context.Context) { rx.Broadcast(ctx, "templstack:x", 0) }, `Broadcast: key "templstack:x" is not an ASCII letter followed by ASCII letters, digits, ., _, - and :, at most 64 bytes, not starting with templstack`},
		{"empty key", func(ctx context.Context) { rx.Broadcast(ctx, "", 0) }, `Broadcast: key "" is not`},
		{"set on the server", func(ctx context.Context) { rx.Broadcast(ctx, "n", 0).Set(1) }, `rx.Signal.Set: broadcast signal "n": the server cannot set a signal the browser's tabs share; set it in an event handler or an Effect function, which run in the browser`},
		{"a guess on the server", func(ctx context.Context) { rx.Broadcast(ctx, "n", 0).SetOptimistic(1) }, `rx.Signal.SetOptimistic: optimistic values are set in the browser only`},
	} {
		if got := mustPanic(t, func() { c.f(pageAt("/")) }); !strings.Contains(got, c.want) {
			t.Errorf("%s: panic %q, want %q", c.name, got, c.want)
		}
	}
}

// Leader is a storage kind of its own, e: false on the server, no initial
// value, a name by the storage key rule, any number of declarations of a
// name, and no method that sets it.
func TestLeaderDeclarations(t *testing.T) {
	ctx := pageAt("/")
	leads := rx.Leader(ctx, "sync:orders")
	rx.Leader(ctx, "sync:orders")
	rx.Broadcast(ctx, "sync:orders", 1)
	if leads.Get() {
		t.Error("the server leads")
	}
	if got, want := tabEntry(t, ctx, leads), irender.Marker(ctx, `b title [[0,"b",false,["e","sync:orders"]]]`); got != want {
		t.Errorf("got %v, want %q", got, want)
	}
	for _, c := range []struct {
		name string
		f    func(ctx context.Context)
		want string
	}{
		{"name rule", func(ctx context.Context) { rx.Leader(ctx, "a b") }, `Leader: key "a b" is not an ASCII letter followed by ASCII letters, digits, ., _, - and :, at most 64 bytes, not starting with templstack`},
		{"empty name", func(ctx context.Context) { rx.Leader(ctx, "") }, `Leader: key "" is not`},
		{"Set", func(ctx context.Context) { rx.Leader(ctx, "n").Set(true) }, `rx.Signal.Set: the leader signal "n" is the browser's alone: no code sets it`},
		{"SetOptimistic", func(ctx context.Context) { rx.Leader(ctx, "n").SetOptimistic(true) }, `rx.Signal.SetOptimistic: the leader signal "n" is the browser's alone: no code sets it`},
	} {
		if got := mustPanic(t, func() { c.f(pageAt("/")) }); !strings.Contains(got, c.want) {
			t.Errorf("%s: panic %q, want %q", c.name, got, c.want)
		}
	}
}

// Neither is held in the table of a shard's render, nor started from a value
// a request sent for its identity, as the storage signals are not.
func TestTabSignalsNotHeldInAShard(t *testing.T) {
	ctx := pageAt("/")
	rc := irender.From(ctx)
	rc.KeepTable()
	rc.Restore(map[string]irender.Sent{
		"1:0": {Type: "t", Value: []byte(`"forged"`)},
		"1:1": {Type: "b", Value: []byte(`true`)},
	})
	scope := irender.ShardScope(ctx, "1", "x.s")
	shared, leads := rx.Broadcast(scope, "k", ""), rx.Leader(scope, "k")
	if shared.Get() != "" || leads.Get() {
		t.Errorf("restored from the request: %q, %v", shared.Get(), leads.Get())
	}
	if table := rc.SignalTable(); strings.Contains(table, `"1:`) {
		t.Errorf("held in the table: %s", table)
	}
}

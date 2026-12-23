package rx_test

import (
	"context"
	"reflect"
	"testing"

	irender "github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/rx"
)

// The ways out as the panics write them: a number is clamped, and any other
// value computed.
const (
	clampOut    = "clamp into a local, as {{ n := min(p.Get(), last) }}, and render from n"
	localOut    = "compute a local from its value and render from that"
	redirectOut = "or redirect to the corrected address: @ui.Redirect(to) in a page marked //templstack:server, a layout, an error page or a shard, cx.Redirect(to) in a resource"
)

// A Set or a SetOptimistic of URL state on the server, where only a render
// runs, panics, however the key is declared, and names the key and the ways
// out; the value stays the address's.
func TestQuerySetWhileRenderingPanics(t *testing.T) {
	number, flag := rx.NewQueryState("q", 1), rx.NewQueryFlagState("q")
	for name, c := range map[string]struct {
		set         func(ctx context.Context)
		method, out string
	}{
		"Query":      {func(ctx context.Context) { rx.Query(ctx, "q", 1).Set(2) }, "Set", clampOut},
		"float":      {func(ctx context.Context) { rx.Query(ctx, "q", 1.5).Set(2) }, "Set", clampOut},
		"text":       {func(ctx context.Context) { rx.Query(ctx, "q", "").Set("x") }, "Set", localOut},
		"QueryFlag":  {func(ctx context.Context) { rx.QueryFlag(ctx, "q").Set(true) }, "Set", localOut},
		"handle":     {func(ctx context.Context) { number.Use(ctx).Set(2) }, "Set", clampOut},
		"flag":       {func(ctx context.Context) { flag.Use(ctx).Set(true) }, "Set", localOut},
		"same":       {func(ctx context.Context) { q := rx.Query(ctx, "q", 1); q.Set(q.Get()) }, "Set", clampOut},
		"optimistic": {func(ctx context.Context) { rx.Query(ctx, "q", 1).SetOptimistic(2) }, "SetOptimistic", clampOut},
	} {
		want := "rx.Signal." + c.method + `: URL state "q": a render cannot write the address, and a navigation in place to it would show another page than a load of it; ` + c.out + ", " + redirectOut
		if got := mustPanic(t, func() { c.set(pageAt("/?q=99")) }); got != want {
			t.Errorf("%s: panic %q, want %q", name, got, want)
		}
	}
	q := rx.Query(pageAt("/?q=99"), "q", 1)
	mustPanic(t, func() { q.Set(2) })
	if q.Get() != 99 {
		t.Errorf("after the panic: %d", q.Get())
	}
}

// A signal that is not URL state is still set while rendering: its entry
// carries the final value.
func TestStateSetWhileRendering(t *testing.T) {
	ctx := pageAt("/?q=99")
	n, s := rx.State(ctx, 1), rx.Snapshot(ctx, "draft", "")
	n.Set(2)
	s.Set("x")
	if _, value, _ := irender.SignalOf(n); value != 2 || s.Get() != "x" {
		t.Errorf("got %v and %q", value, s.Get())
	}
}

// A signal a shard received as an argument, made by the page or rebuilt from
// a request, is not Set while the shard renders, whatever its kind, nor once
// a shard inside received it too; before and after the shard's content, and
// beside it, a State is.
func TestShardArgumentSetWhileRenderingPanics(t *testing.T) {
	ctx := pageAt("/")
	rc := irender.From(ctx)
	n, other := rx.State(ctx, 1), rx.State(ctx, "")
	rebuilt := irender.MakeSignal(reflect.TypeFor[rx.Signal[string]](), rc, rc.KnownID("", 7), reflect.ValueOf("a")).Interface().(rx.Signal[string])
	want := func(method, out string) string {
		return "rx.Signal." + method + `: an argument of the shard "x.s", set while the shard renders: a request for the shard alone cannot change the page's signal, and the two would show different values; ` + out + ", or set the signal in an event handler, or in the page before it places the shard"
	}
	n.Set(2)
	release := rc.HoldArguments("x.s", []any{n, 5, rebuilt})
	inner := rc.HoldArguments("x.inner", []any{other})
	inner()
	other.Set("free")
	for _, c := range []struct {
		set  func()
		want string
	}{
		{func() { n.Set(3) }, want("Set", clampOut)},
		{func() { rebuilt.Set("b") }, want("Set", localOut)},
		{func() { rebuilt.SetOptimistic("b") }, want("SetOptimistic", localOut)},
	} {
		if got := mustPanic(t, c.set); got != c.want {
			t.Errorf("panic %q, want %q", got, c.want)
		}
	}
	release()
	if n.Get() != 2 || rebuilt.Get() != "a" || other.Get() != "free" {
		t.Errorf("got %d, %q and %q", n.Get(), rebuilt.Get(), other.Get())
	}
	n.Set(4)
}

package ref_test

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/on"
	"github.com/yspoof/templstack/rx"
	"github.com/yspoof/templstack/rx/ref"
	"github.com/yspoof/templstack/ui"
)

// A handler with options writes them after its event, in the canonical
// order whatever the order of the call.
func TestHandlerOptionMarkers(t *testing.T) {
	ctx := ui.NewContext(context.Background())
	for _, c := range []struct {
		a    templ.Attributer
		want string
	}{
		{ref.HandlerRef(ctx, "e", "keydown", "0000000a.0", ref.Options(on.Prevent, on.Keys("s", "ctrl")), func() {}, 5), `e keydown/prevent,keys:ctrl+s ["5"]`},
		{ref.HandlerRef(ctx, "e", "input", "0000000a.0", ref.Options(on.Debounce(300*time.Millisecond), on.Stop), func() {}), `e input/stop,debounce:300 []`},
		{ref.HandlerRef(ctx, "w", "keydown", "0000000a.0", ref.Options(on.Keys("escape"), on.Once), func() {}), `w keydown/once,keys:escape []`},
		{ref.HandlerRef(ctx, "d", "scroll", "0000000a.0", ref.Options(on.Throttle(time.Second), on.Passive, on.Capture), func() {}), `d scroll/capture,passive,throttle:1000 []`},
		{ref.HandlerRef(ctx, "e", "click", "0000000a.0", ref.Options(on.Outside, on.Once), func() {}), `e click/once,outside []`},
		{ref.HandlerRef(ctx, "w", "keydown", "0000000a.0", ref.Options(on.NotEditable, on.Keys("space"), on.Prevent), func() {}), `w keydown/prevent,keys:space,notEditable []`},
		// A handler that calls e.PreventDefault(): active, among the others.
		{ref.ActiveHandlerRef(ctx, "e", "keydown", "0000000a.0", ref.Options(), func(rx.Event) {}), `e keydown/active []`},
		{ref.ActiveHandlerRef(ctx, "w", "keydown", "0000000a.0", ref.Options(on.Keys("enter"), on.Stop), func(rx.Event) {}, 5), `w keydown/stop,active,keys:enter ["5"]`},
	} {
		items := c.a.Items()
		if len(items) != 1 || items[0].Value != render.Marker(ctx, c.want) {
			t.Errorf("got %v, want %q", items, c.want)
		}
	}
	for _, options := range [][]on.Option{
		{on.Passive, on.Prevent},
		{on.Prevent, on.Prevent},
		{on.Debounce(time.Second), on.Throttle(time.Second)},
		{on.Debounce(1500 * time.Microsecond)},
		{on.Keys("return")},
		{on.Outside, on.Stop},
		{{}},
	} {
		mustPanic(t, func() { ref.HandlerRef(ctx, "e", "click", "0000000a.0", options, func() {}) })
	}
	for _, options := range [][]on.Option{{on.Prevent}, {on.Passive}, {on.Outside}, {on.Debounce(time.Second)}, {on.Throttle(time.Second)}} {
		mustPanic(t, func() { ref.ActiveHandlerRef(ctx, "e", "click", "0000000a.0", options, func(rx.Event) {}) })
	}
	mustPanic(t, func() { ref.HandlerRef(ctx, "w", "click", "0000000a.0", ref.Options(on.Self), func() {}) })
	mustPanic(t, func() { ref.HandlerRef(ctx, "e", "a/b", "0000000a.0", ref.Options(on.Self), func() {}) })
}

// A binding with an option writes it after the payload; one without stays
// as it was.
func TestBindOptionMarkers(t *testing.T) {
	ctx := ui.NewContext(context.Background())
	q := rx.State(ctx, "x")
	n := rx.State(ctx, 2)
	b := rx.State(ctx, true)
	for _, c := range []struct {
		a    templ.Attributer
		want string
	}{
		{ref.BindRef(ctx, q), `[[0,"t","x"]]`},
		{ref.BindRef(ctx, q, rx.Debounce(300*time.Millisecond)), `[[0,"t","x"]] debounce:300`},
		{ref.BindRef(ctx, n, rx.Lazy), `[[1,"i","2"]] lazy`},
		{ref.BindContentRef(ctx, q, rx.Lazy), `[[0,"t","x"]] lazy`},
	} {
		items := c.a.Items()
		last := items[len(items)-1]
		if last.Key != "data-ts-model" || last.Value != render.Marker(ctx, c.want) {
			t.Errorf("got %v, want %q", items, c.want)
		}
	}
	mustPanic(t, func() { ref.BindRef(ctx, q, rx.Lazy, rx.Lazy) })
	mustPanic(t, func() { ref.BindRef(ctx, q, rx.Debounce(0)) })
	mustPanic(t, func() { ref.BindRef(ctx, q, rx.BindOption{}) })
	mustPanic(t, func() { ref.BindRef(ctx, b, rx.Lazy) })
}

// mustPanic fails the test unless f panics with a message of rx or ref.
func mustPanic(t *testing.T, f func()) {
	t.Helper()
	if msg := recoverText(f); !strings.HasPrefix(msg, "r") {
		t.Errorf("panic %q", msg)
	}
}

// recoverText runs f and returns the text of its panic, "" when it does
// not panic.
func recoverText(f func()) (message string) {
	defer func() {
		if p := recover(); p != nil {
			message = fmt.Sprint(p)
		}
	}()
	f()
	return ""
}

// A trigger writes kind t with its name and options, in the canonical
// order, the interval as every:MS.
func TestTriggerMarkers(t *testing.T) {
	ctx := ui.NewContext(context.Background())
	for _, c := range []struct {
		a    templ.Attributer
		want string
	}{
		{ref.TriggerRef(ctx, "visible", "0000000a.0", 0, nil, func() {}, 5), `t visible ["5"]`},
		{ref.TriggerRef(ctx, "visible", "0000000a.0", 0, ref.Options(on.Once), func() {}), `t visible/once []`},
		{ref.TriggerRef(ctx, "size", "0000000a.0", 0, ref.Options(on.Throttle(16*time.Millisecond)), func(int, int) {}), `t size/throttle:16 []`},
		{ref.TriggerRef(ctx, "interval", "0000000a.0", 5*time.Second, nil, func() {}), `t interval/every:5000 []`},
		{ref.TriggerRef(ctx, "leave", "0000000a.0", 0, nil, func() {}), `t leave []`},
		{ref.TriggerRef(ctx, "leave", "0000000a.0", 0, ref.Options(on.BeforeFetch), func() {}), `t leave/beforeFetch []`},
		{ref.TriggerRef(ctx, "mount", "0000000a.0", 0, nil, func() {}), `t mount []`},
	} {
		items := c.a.Items()
		if len(items) != 1 || items[0].Value != render.Marker(ctx, c.want) {
			t.Errorf("got %v, want %q", items, c.want)
		}
	}
	for _, f := range []func(){
		func() { ref.TriggerRef(ctx, "visible", "0000000a.0", 0, ref.Options(on.Prevent), func() {}) },
		func() { ref.TriggerRef(ctx, "size", "0000000a.0", 0, ref.Options(on.Once), func() {}) },
		func() { ref.TriggerRef(ctx, "interval", "0000000a.0", 0, nil, func() {}) },
		func() { ref.TriggerRef(ctx, "interval", "0000000a.0", 50*time.Millisecond, nil, func() {}) },
		func() { ref.TriggerRef(ctx, "hidden", "0000000a.0", 0, nil, func() {}) },
		func() { ref.TriggerRef(ctx, "leave", "0000000a.0", 0, ref.Options(on.Once), func() {}) },
		func() { ref.TriggerRef(ctx, "mount", "0000000a.0", 0, ref.Options(on.Once), func() {}) },
		func() { ref.TriggerRef(ctx, "mount", "0000000a.0", 0, ref.Options(on.BeforeFetch), func() {}) },
		func() { ref.TriggerRef(ctx, "visible", "0000000a.0", 0, ref.Options(on.BeforeFetch), func() {}) },
	} {
		mustPanic(t, f)
	}
}

// A capture of another render is refused by its kind: a ref, a derived
// value or a signal.
func TestForeignCaptureNamesItsKind(t *testing.T) {
	other := ui.NewContext(context.Background())
	ctx := ui.NewContext(context.Background())
	for _, c := range []struct {
		capture any
		want    string
	}{
		{rx.Ref(other), "capture 0 is an element reference created by another render; an element reference belongs to"},
		{rx.State(other, 1), "capture 0 is a signal created by another render; a signal belongs to"},
	} {
		msg := recoverText(func() { ref.OnRef(ctx, "click", "0000000a.0", func() {}, c.capture) })
		if !strings.Contains(msg, c.want) {
			t.Errorf("panic %q, want %q", msg, c.want)
		}
	}
}

// An element reference that no render made, a zero one or an ElementByID,
// is refused where a render's own is captured, when the marker or the
// derived value is made: one that is never spread or written fails too.
func TestUnsetRefCaptureRefusedAtOnce(t *testing.T) {
	ref.RegisterCaptures("0e1e0000", [][]string{{"r"}})
	ctx := ui.NewContext(context.Background())
	const want = "capture 0 is an element reference made by no render, "
	for name, unset := range map[string]rx.ElementRef{"zero": {}, "by id": rx.ElementByID("x")} {
		for form, f := range map[string]func(r rx.ElementRef){
			"handler":       func(r rx.ElementRef) { ref.OnRef(ctx, "click", "0000000a.0", func() {}, r) },
			"typed handler": func(r rx.ElementRef) { ref.OnRef(ctx, "click", "0e1e0000.0", func() {}, r) },
			"trigger":       func(r rx.ElementRef) { ref.TriggerRef(ctx, "mount", "0000000a.0", 0, nil, func() {}, r) },
			"class toggle":  func(r rx.ElementRef) { ref.ClassRef(ctx, "", ref.Toggle("on", "0000000a.0", true, r)) },
			"derived value": func(r rx.ElementRef) { ref.DerivedRef(ctx, "0000000a.0", 1, r) },
		} {
			if msg := recoverText(func() { f(unset) }); !strings.Contains(msg, want) {
				t.Errorf("%s, %s: panic %q, want %q", form, name, msg, want)
			}
			if msg := recoverText(func() { f(rx.Ref(ctx)) }); msg != "" {
				t.Errorf("%s with a ref of the render: panic %q", form, msg)
			}
		}
	}
}

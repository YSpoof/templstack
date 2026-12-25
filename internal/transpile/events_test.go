package transpile_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/yspoof/templstack/internal/transpile"
)

// Requirement "Translating Dispatch and Detail": rx.Dispatch becomes
// $.dispatch with the handler's event view, a parameter the root literal
// gets when it declares none; e.Detail() becomes e.detail().
// Requirement "Translating PreventDefault": e.PreventDefault() becomes
// e.preventDefault() and sets PreventsDefault.
func TestEventSources(t *testing.T) {
	for key, want := range map[string]string{
		"dispatchNoEvent":    `() => (e$) => { $.dispatch(e$, "todo:saved"); }`,
		"dispatchWithEvent":  `(label) => (e) => { $.dispatch(e, "todo:saved", e.value()); label.set(e.detail()); }`,
		"dispatchBlankEvent": `(label) => (_) => { $.dispatch(_, "app:x", label.get()); }`,
		"dispatchUnnamed":    `() => (_) => { $.dispatch(_, "app:x"); }`,
		"dispatchConstant":   `() => (e$) => { $.dispatch(e$, "todo:saved", "7"); }`,
		"dispatchNested":     `() => (e$) => { let later = () => { $.dispatch(e$, "app:later"); }; later(); }`,
		"dispatchAfterCall":  `(count, double) => async (e$) => { count.set((await double.call(1n))); $.dispatch(e$, "app:done"); }`,
		"detail":             `(label) => (e) => { label.set(e.detail()); }`,
		"scrollAt":           `(count) => (e) => { count.set($.div(e.scrollLeft(), e.clientWidth())); }`,
		"scrollBox":          `(count) => (e) => { count.set($.add($.add($.add(e.scrollTop(), e.scrollWidth()), e.scrollHeight()), e.clientHeight())); }`,
		"open":               `(flag) => (e) => { if ((!e.open())) { flag.set(true); } }`,
		"dispatchShadow":     `(count) => (e$) => { let e = 1n; count.set(e); $.dispatch(e$, "app:x"); }`,
		"targetMatches":      `(count) => (e) => { if (e.targetMatches("button, a")) { count.set(1n); } }`,
		"targetData":         `(label) => (e) => { label.set(e.targetData("li[data-key]", "track-id2")); }`,
		"pointerFacts":       `(count) => (e) => { if ((e.pointerType() === "pen")) { count.set($.add(e.button(), e.buttons())); } }`,
		"modifiedClick":      `(count) => (e) => { if (((((e.targetMatches("a") && (!e.ctrlKey())) && (!e.metaKey())) && (!e.shiftKey())) || e.altKey())) { count.set(1n); } }`,
		"longPressDown":      `(held, flag) => (e$, run$) => { held.set(true); $.after(run$, 1, 600, () => { if (held.get()) { flag.set(true); } }); }`,
		"longPressUp":        `(held) => () => { held.set(false); }`,
		"pointer":            `(count) => (e) => { count.set($.add($.add($.add(e.clientX(), e.clientY()), e.pageX()), e.pageY())); }`,
		// Requirement "Translating Dispatch in an Effect function": the run
		// carries the element the Effect or trigger stands in.
		"dispatchEffect":          `() => (v, run$) => { $.dispatch(run$, "app:status", v); }`,
		"dispatchSize":            `() => (w, h, run$) => { $.dispatch(run$, "app:size"); }`,
		"dispatchEffectAfterCall": `(count, double) => async (v, run$) => { count.set((await double.call(v))); $.dispatch(run$, "app:done"); }`,
		"dispatchEffectNested":    `() => (v, run$) => { let later = () => { $.dispatch(run$, "app:later"); }; later(); }`,
		"preventIf":               `(open, count) => (e) => { if ((open && (e.key() === "Enter"))) { e.preventDefault(); return; } count.set(1n); }`,
		"preventBeforeCall":       `(count, double) => async (e) => { e.preventDefault(); count.set((await double.call(1n))); }`,
		"preventInLoop":           `() => (e) => { for (let i = 0n; (i < 2n); i = $.add(i, 1n)) { e.preventDefault(); } }`,
		"preventElseWait":         `(open, count, double) => async (e) => { if (open) { e.preventDefault(); } else { count.set((await double.call(1n))); } }`,
		"preventThenEach":         `(feedAll, count) => async (e) => { e.preventDefault(); (await feedAll.each((n) => { count.set(n); })); }`,
	} {
		js, err := apiCase(t, key)
		if err != nil {
			t.Errorf("%s: %v", key, err)
			continue
		}
		if js.Source != want {
			t.Errorf("%s:\n got %s\nwant %s", key, js.Source, want)
		}
		if prevents := strings.HasPrefix(key, "prevent"); js.PreventsDefault != prevents {
			t.Errorf("%s: PreventsDefault %v, want %v", key, js.PreventsDefault, prevents)
		}
	}
}

// TestDetailSources: rx.DetailOf(e, fallback) becomes $.detailOf with the
// event view, the fallback and the descriptor of its type; rx.Dispatch takes
// one detail of any type that travels, written as the value itself.
func TestDetailSources(t *testing.T) {
	const pairing, track = `{State:t,Peer:t,LAN:b}`, `{ID:i,Title:?t}`
	const none = `({State: "", Peer: "", LAN: false})`
	for key, want := range map[string]string{
		"detailStruct":         `(label) => (e) => { label.set($.detailOf(e, ({State: "none", Peer: "", LAN: false}), "` + pairing + `").State); }`,
		"detailSlice":          `(count) => (e) => { count.set($.length($.detailOf(e, [], "[` + track + `]"))); }`,
		"detailNilSlice":       `(count) => (e) => { count.set($.length($.detailOf(e, [], "[` + track + `]"))); }`,
		"detailString":         `(label) => (e) => { label.set($.detailOf(e, "", "t")); }`,
		"detailInt":            `(count) => (e) => { count.set($.detailOf(e, 7n, "i")); }`,
		"detailNested":         `(label) => (e) => { label.set($.detailOf(e, ({By: ` + none + `, Tracks: [], Price: 0}), "{By:` + pairing + `,Tracks:[` + track + `],Price:f}").By.Peer); }`,
		"detailLater":          `(label) => (e) => { let read = () => { return $.detailOf(e, ` + none + `, "` + pairing + `").Peer; }; label.set(read()); }`,
		"dispatchStruct":       `() => (e$) => { $.dispatch(e$, "app:state", ({State: "paired", Peer: "", LAN: true})); }`,
		"dispatchSlice":        `() => (e$) => { $.dispatch(e$, "app:tracks", [({ID: 1n, Title: null})]); }`,
		"dispatchInt":          `(count) => (e$) => { $.dispatch(e$, "app:count", count.get()); }`,
		"dispatchConsts":       `() => (e$) => { $.dispatch(e$, "app:n", 1n); $.dispatch(e$, "app:n", 1.5); $.dispatch(e$, "app:n", true); }`,
		"dispatchOptional":     `() => (e$) => { let t = ({ID: 2n, Title: null}); $.dispatch(e$, "app:title", t.Title); }`,
		"dispatchStructEffect": `() => (v, run$) => { $.dispatch(run$, "app:state", ({State: v, Peer: "", LAN: false})); }`,
	} {
		js, err := apiCase(t, key)
		if err != nil {
			t.Errorf("%s: %v", key, err)
			continue
		}
		if js.Source != want {
			t.Errorf("%s:\n got %s\nwant %s", key, js.Source, want)
		}
	}
}

// Requirements "Handlers of a framework value" and "Framework value
// handlers are handlers": the function of on.Flash or on.Failure, marked by
// transpile.ValueHandler, takes its value as an object, and Reset and
// Cancel translate there; unmarked, the same literal is an Effect function,
// which refuses them; rx.Dispatch is refused with a message of its own.
func TestValueHandlers(t *testing.T) {
	for key, want := range map[string]string{
		"flashReset":     `(label, signup) => (f) => { label.set(((f.Kind + ":") + f.Text)); signup.reset(); }`,
		"failureCancel":  `(count, signup) => (f) => { count.set($.div(f.Status, 100n)); signup.cancel(); }`,
		"failureReset":   `(signup) => (f) => { signup.reset(); }`,
		"failureUnnamed": `(count) => (_) => { count.set($.add(count.get(), 1n)); }`,
		"failureCall":    `(count, double) => async (f) => { count.set((await double.call(f.Status))); }`,
		"flashAssign":    `(label) => (f) => { f = $.put("x", f, "Text"); label.set(f.Text); }`,
	} {
		js, err := caseIn(t, apiPackage, key, transpile.ValueHandler)
		if err != nil {
			t.Errorf("%s: %v", key, err)
			continue
		}
		if js.Source != want {
			t.Errorf("%s:\n got %s\nwant %s", key, js.Source, want)
		}
	}
	for key, want := range map[string]string{
		"flashReset":    "signup.Reset: Reset belongs in a handler",
		"failureCancel": "signup.Cancel: Cancel belongs in a handler",
	} {
		if _, err := apiCase(t, key); err == nil || err.Error() != want {
			t.Errorf("%s unmarked: %v, want %q", key, err, want)
		}
	}
	for _, key := range []string{"flashDispatch", "failureNested"} {
		const want = "rx.Dispatch needs the event of an element; on.Flash and on.Failure have none"
		if _, err := caseIn(t, apiPackage, key, transpile.ValueHandler); err == nil || err.Error() != want {
			t.Errorf("%s: %v, want %q", key, err, want)
		}
	}
}

// Requirement "Translating ui.CopyText": an awaited call that makes the
// root literal async, as a procedure call does, in a handler or an Effect
// function, and passes the run, which stops there once its page is left;
// e.PreventDefault() before it stands. Requirement "Translating
// ui.After": the run, a number per call site, the delay in milliseconds and
// the literal, nested literals included.
func TestDeviceCalls(t *testing.T) {
	for key, want := range map[string]string{
		"copyIf":           `(label, flag) => async (e$, run$) => { if ((await $.copyText(run$, label.get()))) { flag.set(true); } else { flag.set(false); } }`,
		"copyStatement":    `(count) => async (e$, run$) => { (await $.copyText(run$, "x")); count.set(1n); }`,
		"exitFullscreen":   `() => () => { $.exitFullscreen(); }`,
		"copyEffect":       `() => async (v, run$) => { (await $.copyText(run$, v)); }`,
		"afterKeyed":       `(flag) => (e$, run$) => { flag.set(true); $.afterKeyed(run$, "hold", 3000, () => { flag.set(false); }); }`,
		"afterKeyedEffect": `(count) => (v, run$) => { $.afterKeyed(run$, "a-b", 1000, () => { count.set(v); }); }`,
		"afterRevert":      `(flag) => (e$, run$) => { flag.set(true); $.after(run$, 1, 2500, () => { flag.set(false); }); }`,
		"afterTwo":         `(count, label) => (e, run$) => { $.after(run$, 1, 1000, () => { count.set(1n); }); $.after(run$, 2, 3600000, () => { label.set(e.key()); }); }`,
		"afterEffect":      `(count) => (v, run$) => { $.after(run$, 1, 100, () => { count.set(v); }); }`,
		"afterNested":      `(count) => (e$, run$) => { $.after(run$, 1, 1000, () => { $.after(run$, 2, 1000, () => { count.set(1n); }); }); }`,
		"vibratePattern":   `() => () => { $.vibrate([100, 50, 100]); }`,
		"postMount":        `(label) => () => { $.postToWorker(("warm:" + label.get())); }`,
		"copyThenCall":     `(flag, count, double) => async (e, run$) => { e.preventDefault(); flag.set((await $.copyText(run$, e.value()))); count.set((await double.call(1n))); }`,
	} {
		js, err := apiCase(t, key)
		if err != nil {
			t.Errorf("%s: %v", key, err)
			continue
		}
		if js.Source != want {
			t.Errorf("%s:\n got %s\nwant %s", key, js.Source, want)
		}
	}
	// Requirement "Translating ui.Vibrate": in the handler of on.Flash too.
	const flash = `(label) => (f) => { $.vibrate([20]); label.set(f.Text); }`
	if js, err := caseIn(t, apiPackage, "vibrateFlash", transpile.ValueHandler); err != nil || js.Source != flash {
		t.Errorf("vibrateFlash: %v\n got %s\nwant %s", err, js.Source, flash)
	}
}

// TestLateWrites: a Set whose argument waits, or that follows a wait, is a
// late write of its captured signal; one before the first wait, or in a
// handler that does not wait, is not.
func TestLateWrites(t *testing.T) {
	for key, want := range map[string][]string{
		"dispatchAfterCall": {"count"},
		"procSequence":      {"count", "label"},
		"preventBeforeCall": {"count"},
		"preventIf":         nil,
		"longPressDown":     nil,
	} {
		js, err := apiCase(t, key)
		if err != nil {
			t.Errorf("%s: %v", key, err)
			continue
		}
		var got []string
		for _, w := range js.LateWrites {
			got = append(got, w.Signal.Name())
		}
		if !slices.Equal(got, want) {
			t.Errorf("%s: late writes %v, want %v", key, got, want)
		}
	}
}

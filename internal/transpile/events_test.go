package transpile_test

import (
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
		"dispatchShadow":     `(count) => (e$) => { let e = 1n; count.set(e); $.dispatch(e$, "app:x"); }`,
		"preventIf":          `(open, count) => (e) => { if ((open && (e.key() === "Enter"))) { e.preventDefault(); return; } count.set(1n); }`,
		"preventBeforeCall":  `(count, double) => async (e) => { e.preventDefault(); count.set((await double.call(1n))); }`,
		"preventInLoop":      `() => (e) => { for (let i = 0n; (i < 2n); i = $.add(i, 1n)) { e.preventDefault(); } }`,
		"preventElseWait":    `(open, count, double) => async (e) => { if (open) { e.preventDefault(); } else { count.set((await double.call(1n))); } }`,
		"preventThenEach":    `(feedAll, count) => async (e) => { e.preventDefault(); (await feedAll.each((n) => { count.set(n); })); }`,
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

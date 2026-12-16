//go:build e2e

package e2e_test

import (
	_ "embed"
	"net/http"
	"reflect"
	"testing"

	"github.com/yspoof/templstack/ui"
	"github.com/yspoof/templstack/ui/gen"
)

//go:embed abilitiesE2e.js
var abilitiesDriver string

// abilitiesKey is the script key of this test's hand-written expression
// table, in the form the translator gives (internal/transpile tests).
const abilitiesKey = "e2eab111"

// abilitiesExpressions is the table; the comment on each line gives its index.
const abilitiesExpressions = `[` +
	`[(n) => n.get(), ["si"]],` + // 0: an int as text
	`[(opens, closes) => (e) => { if (e.open()) { opens.set($.add(opens.get(), 1n)); } else { closes.set($.add(closes.get(), 1n)); } }, ["si", "si"]],` + // 1: on.Toggle
	`[(copied, failed) => async (e$, run$) => { if ((await $.copyText(run$, "templstack"))) { copied.set($.add(copied.get(), 1n)); } else { failed.set($.add(failed.get(), 1n)); } }, ["si", "si"]],` + // 2: ui.CopyText
	`[(shown) => (e$, run$) => { shown.set(true); $.after(run$, 1, 2500, () => { shown.set(false); }); }, ["sb"]],` + // 3: ui.After
	`[(b) => String(b.get()), ["sb"]],` + // 4: a bool as text
	`[(n) => (e) => { if (e.targetMatches("my-item")) { n.set($.add(n.get(), 1n)); } }, ["si"]]` + // 5: e.TargetMatches
	`]`

// abilityText writes a reactive text of the table that shows text at first.
func abilityText(index, payload, text string) string {
	return `<!--ts$ ` + pageToken + ` ` + abilitiesKey + `.` + index + ` ` + payload + `-->` + text + `<!--/ts$ ` + pageToken + `-->`
}

var abilitiesPage = `<!DOCTYPE html><html lang="en"><head><meta charset="utf-8"><title>Abilities</title>` +
	`<script src="/e2e/recorder.js"></script>` +
	`<script type="module" src="` + ui.AssetsPath + `runtime.js" data-templstack-token="` + pageToken + `" data-templstack-build="abilities1"></script></head><body>` +
	`<div id="tip" popover` + optionsMarkerOf(abilitiesKey, "1", "e", "toggle", `[[0,"i","0"],[1,"i","0"]]`) + `>tip</div>` +
	`<span id="opens">` + abilityText("0", `[[0,"i","0"]]`, "0") + `</span>` +
	`<span id="closes">` + abilityText("0", `[[1,"i","0"]]`, "0") + `</span>` +
	`<button id="copy"` + optionsMarkerOf(abilitiesKey, "2", "e", "click", `[[2,"i","0"],[3,"i","0"]]`) + `>copy</button>` +
	`<span id="copied">` + abilityText("0", `[[2,"i","0"]]`, "0") + `</span>` +
	`<span id="copyFailed">` + abilityText("0", `[[3,"i","0"]]`, "0") + `</span>` +
	`<button id="check"` + optionsMarkerOf(abilitiesKey, "3", "e", "click", `[[4,"b",false]]`) + `>check</button>` +
	`<span id="shown">` + abilityText("4", `[[4,"b",false]]`, "false") + `</span>` +
	`<ul id="items"` + optionsMarkerOf(abilitiesKey, "5", "e", "click", `[[5,"i","0"]]`) + `><li id="plain">plain</li></ul>` +
	`<span id="matched">` + abilityText("0", `[[5,"i","0"]]`, "0") + `</span>` +
	`<script type="module" src="/e2e/abilities.js"></script></body></html>`

// TestAbilitiesInTheBrowser runs the browser abilities of handlers in
// Chrome: a popover's toggle handler takes its close branch only on close;
// ui.CopyText runs exactly one branch once: which one is Chrome's choice,
// as the driver's click carries no user activation and the suite starts
// Chrome without a way to grant the clipboard permission, while a focused
// tab may be allowed the write (both branches are tested in
// browser/test/device.test.mjs); ui.After
// reverts a signal after its delay, which a second click restarts;
// e.TargetMatches("my-item") on a list counts a click on a button inside a
// custom element's open shadow root as one on the element, and not a click
// on another item. Chrome runs in real time: under a virtual time budget
// the driver's timers would run ahead of the clipboard's answer.
func TestAbilitiesInTheBrowser(t *testing.T) {
	gen.RegisterScript(abilitiesKey, abilitiesExpressions)
	mux := http.NewServeMux()
	script := func(body string) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
			w.Write([]byte(body))
		}
	}
	mux.Handle(ui.AssetsPath, ui.Assets())
	mux.Handle("/e2e/recorder.js", script(recorder))
	mux.Handle("/e2e/abilities.js", script(abilitiesDriver))
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write([]byte(abilitiesPage))
	})
	seen := realTimeResult(t, mux, "/")
	want := map[string]any{
		"ready":       true,
		"toggleShown": []any{"1", "0"}, "toggleHidden": []any{"1", "1"},
		"copyOneBranch": true,
		"afterShown":    "true", "afterStill": "true", "afterRestarted": "true", "afterReverted": "false",
		"targetMatches": []any{"1", "1"},
		"errors":        []any{},
	}
	if !reflect.DeepEqual(seen, want) {
		t.Errorf("saw %v\nwant %v", seen, want)
	}
}

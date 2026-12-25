//go:build e2e

package e2e_test

import (
	_ "embed"
	"encoding/json/v2"
	"fmt"
	"html"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/yspoof/templstack/ui"
	"github.com/yspoof/templstack/ui/gen"
)

//go:embed liveStateE2e.js
var liveStateDriver string

// liveStateKey is the script key of this test's expression table: 0 counts
// the shard's version up, 1 to 3 tell whether a string is a, b or c.
const liveStateKey = "e2e5a7e1"

const liveStateExpressions = `[[(v) => () => { v.set($.add(v.get(), 1n)); }, "s"],` +
	`[(s) => s.get() === "a", ["st"]],[(s) => s.get() === "b", ["st"]],[(s) => s.get() === "c", ["st"]]]`

// liveStateToken is the page's token.
const liveStateToken = "LIVESTATETOKENLIVESTATETO2"

// liveToken is the token of render version, the page's or an answer's.
func liveToken(version int) string {
	if version == 0 {
		return liveStateToken
	}
	return fmt.Sprintf("ANSWER%020d", version)
}

// liveStep is one thing the visitor does: "type" replaces the field's text
// with value, "key" presses the key value on the focused control, "click" and
// "ctrlClick" click the element.
type liveStep struct{ do, selector, value string }

// liveRow is one control of the shard. renders is its markup in the page and
// in each answer; beside, when set, is that of radio buttons of the same name
// in another shard, which never renders again. steps is what the visitor does before the first answer and
// left what the control shows then. shows is what it showed after each answer
// and fresh what that answer loaded as a page shows. kept says whether the
// visitor's change survived: "yes", "added" (still selected, with more),
// "no", or "" for an untouched control. likeText says whether the row ends as
// a text input's would: the visitor's change stays, an untouched control
// follows the answer.
type liveRow struct {
	id           string
	renders      []string
	beside       string
	steps        []liveStep
	left         string
	shows, fresh []string
	kept         string
	likeText     bool
}

func liveText(kind, value string) string {
	return `<input type="` + kind + `" value="` + value + `">`
}

func liveArea(text string) string { return `<textarea>` + text + `</textarea>` }

func liveBox(checked bool) string {
	if checked {
		return `<input type="checkbox" checked="">`
	}
	return `<input type="checkbox">`
}

// liveRadios is the group of values, those in marked with checked, each under
// its value as key. Its name is the row's id.
func liveRadios(values, marked string) string {
	var b strings.Builder
	for value := range strings.FieldsSeq(values) {
		checked := ""
		if strings.Contains(marked, value) {
			checked = ` checked=""`
		}
		b.WriteString(`<input type="radio" name="$id" value="` + value + `" data-templstack-key="` + value + `"` + checked + `>`)
	}
	return b.String()
}

// liveOneWay is a group of a, b and c, the one of marked checked, whose
// checked a signal that holds b writes one way.
func liveOneWay(marked string) string {
	var b strings.Builder
	for i, value := range []string{"a", "b", "c"} {
		binding := ` data-ts-` + liveStateKey + `.` + strconv.Itoa(i+1) + `="` + html.EscapeString(`$token b checked [[1,"t","b"]]`) + `"`
		b.WriteString(strings.Replace(liveRadios(value, marked), `<input`, `<input`+binding, 1))
	}
	return b.String()
}

// liveSelect is a select of list, written as optionCase.optionList reads it.
func liveSelect(attributes, list string) string {
	return `<select` + attributes + `>` + normalOptions(optionCase{}.optionList(list)) + `</select>`
}

func radioStep(value string) liveStep {
	return liveStep{do: "click", selector: `input[value="` + value + `"]`}
}

func firstFormStep(value string) liveStep {
	return liveStep{do: "click", selector: `form:first-child input[value="` + value + `"]`}
}

func optionStep(do, value string) liveStep {
	return liveStep{do: do, selector: `option[value="` + value + `"]`}
}

var (
	arrowDown = liveStep{do: "key", selector: "select", value: "ArrowDown"}
	arrowUp   = liveStep{do: "key", selector: "select", value: "ArrowUp"}
	boxClick  = liveStep{do: "click", selector: "input"}
)

var liveRows = []liveRow{
	{id: "textTyped", renders: []string{liveText("text", "a"), liveText("text", "b")},
		steps: []liveStep{{do: "type", selector: "input", value: "mine"}}, left: "mine",
		shows: []string{"mine"}, fresh: []string{"b"}, kept: "yes", likeText: true}, // fresh page: b
	{id: "textUntouched", renders: []string{liveText("text", "a"), liveText("text", "b")}, left: "a",
		shows: []string{"b"}, fresh: []string{"b"}, likeText: true}, // fresh page: b
	{id: "areaTyped", renders: []string{liveArea("a"), liveArea("b")},
		steps: []liveStep{{do: "type", selector: "textarea", value: "mine"}}, left: "mine",
		shows: []string{"mine"}, fresh: []string{"b"}, kept: "yes", likeText: true}, // fresh page: b
	{id: "areaUntouched", renders: []string{liveArea("a"), liveArea("b")}, left: "a",
		shows: []string{"b"}, fresh: []string{"b"}, likeText: true}, // fresh page: b
	{id: "numberTyped", renders: []string{liveText("number", "1"), liveText("number", "2")},
		steps: []liveStep{{do: "type", selector: "input", value: "7"}}, left: "7",
		shows: []string{"7"}, fresh: []string{"2"}, kept: "yes", likeText: true}, // fresh page: 2
	{id: "numberUntouched", renders: []string{liveText("number", "1"), liveText("number", "2")}, left: "1",
		shows: []string{"2"}, fresh: []string{"2"}, likeText: true}, // fresh page: 2
	{id: "rangeMoved", renders: []string{liveText("range", "10"), liveText("range", "20")},
		steps: []liveStep{{do: "key", selector: "input", value: "End"}}, left: "100",
		shows: []string{"100"}, fresh: []string{"20"}, kept: "yes", likeText: true}, // fresh page: 20
	{id: "rangeUntouched", renders: []string{liveText("range", "10"), liveText("range", "20")}, left: "10",
		shows: []string{"20"}, fresh: []string{"20"}, likeText: true}, // fresh page: 20

	// Checkbox: checked added, then removed.
	{id: "boxChecked", renders: []string{liveBox(false), liveBox(true), liveBox(false)},
		steps: []liveStep{boxClick}, left: "on",
		shows: []string{"on", "on"}, fresh: []string{"on", "off"}, kept: "yes", likeText: true}, // fresh page: on, off
	// Checked by default and unchecked: the mark stays, goes, returns.
	{id: "boxUnchecked", renders: []string{liveBox(true), liveBox(true), liveBox(false), liveBox(true)},
		steps: []liveStep{boxClick}, left: "off",
		shows: []string{"off", "off", "off"}, fresh: []string{"on", "off", "on"}, kept: "yes", likeText: true}, // fresh page: on, off, on
	{id: "boxUntouched", renders: []string{liveBox(false), liveBox(true), liveBox(false)}, left: "off",
		shows: []string{"on", "off"}, fresh: []string{"on", "off"}, likeText: true}, // fresh page: on, off

	// Radios: none marked, C newly marked.
	{id: "radioNewMark", renders: []string{liveRadios("a b c", ""), liveRadios("a b c", "c")},
		steps: []liveStep{radioStep("b")}, left: "b",
		shows: []string{"b"}, fresh: []string{"c"}, kept: "yes", likeText: true}, // fresh page: c
	// The mark moves from A to C.
	{id: "radioMarkMoved", renders: []string{liveRadios("a b c", "a"), liveRadios("a b c", "c")},
		steps: []liveStep{radioStep("b")}, left: "b",
		shows: []string{"b"}, fresh: []string{"c"}, kept: "yes", likeText: true}, // fresh page: c
	{id: "radioMarkOnChoice", renders: []string{liveRadios("a b c", "a"), liveRadios("a b c", "b")},
		steps: []liveStep{radioStep("b")}, left: "b",
		shows: []string{"b"}, fresh: []string{"b"}, kept: "yes", likeText: true}, // fresh page: b
	{id: "radioMarkGone", renders: []string{liveRadios("a b c", "a"), liveRadios("a b c", "")},
		steps: []liveStep{radioStep("b")}, left: "b",
		shows: []string{"b"}, fresh: []string{"none"}, kept: "yes", likeText: true}, // fresh page: none
	// The default mark goes and returns.
	{id: "radioMarkReturns", renders: []string{liveRadios("a b c", "a"), liveRadios("a b c", ""), liveRadios("a b c", "a")},
		steps: []liveStep{radioStep("b")}, left: "b",
		shows: []string{"b", "b"}, fresh: []string{"none", "a"}, kept: "yes", likeText: true}, // fresh page: none, a
	// A, picked before B, newly marked.
	{id: "radioMarkPickedBefore", renders: []string{liveRadios("a b c", ""), liveRadios("a b c", "a")},
		steps: []liveStep{radioStep("a"), radioStep("b")}, left: "b",
		shows: []string{"b"}, fresh: []string{"a"}, kept: "yes", likeText: true}, // fresh page: a
	// A radio the answer adds with checked.
	{id: "radioAddedMarked", renders: []string{liveRadios("a b c", ""), liveRadios("a b c d", "d")},
		steps: []liveStep{radioStep("b")}, left: "b",
		shows: []string{"b"}, fresh: []string{"d"}, kept: "yes", likeText: true}, // fresh page: d
	{id: "radioUntouched", renders: []string{liveRadios("a b c", "a"), liveRadios("a b c", "c"), liveRadios("a b c", "")}, left: "a",
		shows: []string{"c", "none"}, fresh: []string{"c", "none"}, likeText: true}, // fresh page: c, none
	{id: "radioUntouchedNone", renders: []string{liveRadios("a b c", ""), liveRadios("a b c", "c")}, left: "none",
		shows: []string{"c"}, fresh: []string{"c"}, likeText: true}, // fresh page: c
	// The mark moves and comes back: a browser may call A dirty by then, since
	// C took its place.
	{id: "radioUntouchedMarkBack", renders: []string{liveRadios("a b c", "a"), liveRadios("a b c", "c"), liveRadios("a b c", "a"), liveRadios("a b c", "")}, left: "a",
		shows: []string{"c", "a", "none"}, fresh: []string{"c", "a", "none"}, likeText: true}, // fresh page: c, a, none
	{id: "radioKeptThroughMarks", renders: []string{liveRadios("a b c", "a"), liveRadios("a b c", "c"), liveRadios("a b c", "a"), liveRadios("a b c d", "d")},
		steps: []liveStep{radioStep("b")}, left: "b",
		shows: []string{"b", "b", "b"}, fresh: []string{"c", "a", "d"}, kept: "yes", likeText: true}, // fresh page: c, a, d
	// B, the page's mark, left and picked again; the mark moves to C.
	{id: "radioPickedMarkedOne", renders: []string{liveRadios("a b c", "b"), liveRadios("a b c", "c")},
		steps: []liveStep{radioStep("a"), radioStep("b")}, left: "b",
		shows: []string{"b"}, fresh: []string{"c"}, kept: "yes", likeText: true}, // fresh page: c

	// The answer drops the radio the visitor picked: the group shows what a
	// page loaded now does, and follows the answers after it.
	{id: "radioRemoved", renders: []string{liveRadios("a b c", "a"), liveRadios("a c", "a"), liveRadios("a c", "c")},
		steps: []liveStep{radioStep("b")}, left: "b",
		shows: []string{"a", "c"}, fresh: []string{"a", "c"}, kept: "no"}, // fresh page: a, c
	{id: "radioRemovedNewMark", renders: []string{liveRadios("a b c", ""), liveRadios("a c", "c")},
		steps: []liveStep{radioStep("b")}, left: "b",
		shows: []string{"c"}, fresh: []string{"c"}, kept: "no"}, // fresh page: c
	{id: "radioRemovedPickedBefore", renders: []string{liveRadios("a b c", ""), liveRadios("a c", "a"), liveRadios("a c", "")},
		steps: []liveStep{radioStep("a"), radioStep("b")}, left: "b",
		shows: []string{"a", "none"}, fresh: []string{"a", "none"}, kept: "no"}, // fresh page: a, none
	{id: "radioRemovedNoMark", renders: []string{liveRadios("a b c", ""), liveRadios("a c", "")},
		steps: []liveStep{radioStep("b")}, left: "b",
		shows: []string{"none"}, fresh: []string{"none"}, kept: "no"}, // fresh page: none

	// Radios of one name in a form and in none: two groups.
	{id: "radioFormAndNone", renders: []string{`<form>` + liveRadios("f g", "") + `</form>` + liveRadios("a b", ""), `<form>` + liveRadios("f g", "g") + `</form>` + liveRadios("a b", "b")},
		steps: []liveStep{radioStep("f"), radioStep("a")}, left: "f a",
		shows: []string{"f a"}, fresh: []string{"g b"}, kept: "yes", likeText: true}, // fresh page: g b
	{id: "radioFormUntouched", renders: []string{`<form>` + liveRadios("f g", "f") + `</form>` + liveRadios("a b", ""), `<form>` + liveRadios("f g", "g") + `</form>` + liveRadios("a b", "b")},
		steps: []liveStep{radioStep("a")}, left: "f a",
		shows: []string{"g a"}, fresh: []string{"g b"}, kept: "no"}, // fresh page: g b
	// Two forms, the pick back on the page's mark in one, whose mark goes while
	// the other form's group, there before or new, has the same one marked.
	{id: "radioTwoForms", renders: []string{`<form>` + liveRadios("s m", "s") + `</form><form>` + liveRadios("s m", "s") + `</form>`, `<form>` + liveRadios("s m", "") + `</form><form>` + liveRadios("s m", "s") + `</form>`},
		steps: []liveStep{firstFormStep("m"), firstFormStep("s")}, left: "s s",
		shows: []string{"s s"}, fresh: []string{"s"}, kept: "yes", likeText: true}, // fresh page: s in the second form
	{id: "radioFormAdded", renders: []string{`<form>` + liveRadios("s m", "s") + `</form>`, `<form>` + liveRadios("s m", "") + `</form><form>` + liveRadios("s m", "s") + `</form>`},
		steps: []liveStep{firstFormStep("m"), firstFormStep("s")}, left: "s",
		shows: []string{"s s"}, fresh: []string{"s"}, kept: "added"}, // fresh page: s in the second form

	// A signal that holds b writes checked one way: the group shows it.
	{id: "radioOneWay", renders: []string{liveOneWay("b"), liveOneWay("a"), liveOneWay("c")},
		steps: []liveStep{radioStep("c")}, left: "c",
		shows: []string{"b", "b"}, fresh: []string{"a", "c"}, kept: "no"}, // fresh page: a, c
	{id: "radioOneWayUntouched", renders: []string{liveOneWay("b"), liveOneWay("c"), liveOneWay("a")}, left: "b",
		shows: []string{"b", "b"}, fresh: []string{"c", "a"}}, // fresh page: c, a

	// One group in two shards, of which this one renders again.
	{id: "radioPickBeside", beside: liveRadios("a b", ""), renders: []string{liveRadios("c d", ""), liveRadios("c d", "d")},
		steps: []liveStep{radioStep("a")}, left: "a",
		shows: []string{"a"}, fresh: []string{"d"}, kept: "yes", likeText: true}, // fresh page: d
	{id: "radioPickOverBeside", beside: liveRadios("a b", "a"), renders: []string{liveRadios("c d", ""), liveRadios("c d", "d"), liveRadios("d", "")},
		steps: []liveStep{radioStep("c")}, left: "c",
		shows: []string{"c", "a"}, fresh: []string{"d", "a"}, kept: "no"}, // fresh page: d, a
	{id: "radioUntouchedBeside", beside: liveRadios("a b", "a"), renders: []string{liveRadios("c d", ""), liveRadios("c d", "d"), liveRadios("c d", "")}, left: "a",
		shows: []string{"d", "a"}, fresh: []string{"d", "a"}, likeText: true}, // fresh page: d, a

	// Single select.
	{id: "selectNewMark", renders: []string{liveSelect("", "a dory b"), liveSelect("", "a dory b!")},
		steps: []liveStep{arrowDown}, left: "dory",
		shows: []string{"dory"}, fresh: []string{"b"}, kept: "yes", likeText: true}, // fresh page: b
	{id: "selectMarkPickedBefore", renders: []string{liveSelect("", "a b dory"), liveSelect("", "a b! dory")},
		steps: []liveStep{arrowDown, arrowDown}, left: "dory",
		shows: []string{"dory"}, fresh: []string{"b"}, kept: "yes", likeText: true}, // fresh page: b
	{id: "selectMarkReturns", renders: []string{liveSelect("", "a! dory"), liveSelect("", "a dory"), liveSelect("", "a! dory")},
		steps: []liveStep{arrowDown}, left: "dory",
		shows: []string{"dory", "dory"}, fresh: []string{"a", "a"}, kept: "yes", likeText: true}, // fresh page: a, a
	{id: "selectUntouched", renders: []string{liveSelect("", "a! dory b"), liveSelect("", "a dory b!")}, left: "a",
		shows: []string{"b"}, fresh: []string{"b"}, likeText: true}, // fresh page: b
	{id: "selectKeptThroughMarks", renders: []string{liveSelect("", "a dory b"), liveSelect("", "a dory b!"), liveSelect("", "a! dory b"), liveSelect("", "q! a dory b")},
		steps: []liveStep{arrowDown}, left: "dory",
		shows: []string{"dory", "dory", "dory"}, fresh: []string{"b", "a", "q"}, kept: "yes", likeText: true}, // fresh page: b, a, q
	// The answer drops the visitor's choice: the select shows what a page
	// loaded now does, an option chosen before among them, and follows the
	// answers after it.
	{id: "selectRemoved", renders: []string{liveSelect("", "a b dory"), liveSelect("", "a b!"), liveSelect("", "a! b"), liveSelect("", "q a b")},
		steps: []liveStep{arrowDown, arrowDown}, left: "dory",
		shows: []string{"b", "a", "q"}, fresh: []string{"b", "a", "q"}, kept: "no"}, // fresh page: b, a, q
	{id: "selectRemovedNoMark", renders: []string{liveSelect("", "a dory"), liveSelect("", "a"), liveSelect("", "q a"), liveSelect("", "q a b!")},
		steps: []liveStep{arrowDown, arrowUp, arrowDown}, left: "dory",
		shows: []string{"a", "q", "b"}, fresh: []string{"a", "q", "b"}, kept: "no"}, // fresh page: a, q, b

	// Multiple select: a click replaces the selection, a ctrl click toggles
	// one option.
	{id: "multiClickNewMark", renders: []string{liveSelect(" multiple", "a b c"), liveSelect(" multiple", "a b c!")},
		steps: []liveStep{optionStep("click", "b")}, left: "b",
		shows: []string{"b"}, fresh: []string{"c"}, kept: "yes", likeText: true}, // fresh page: c
	{id: "multiCtrlNewMark", renders: []string{liveSelect(" multiple", "a b c"), liveSelect(" multiple", "a b c!")},
		steps: []liveStep{optionStep("ctrlClick", "b")}, left: "b",
		shows: []string{"b c"}, fresh: []string{"c"}, kept: "added"}, // fresh page: c
	{id: "multiUntouched", renders: []string{liveSelect(" multiple", "a b c"), liveSelect(" multiple", "a b c!")}, left: "",
		shows: []string{"c"}, fresh: []string{"c"}, likeText: true}, // fresh page: c
}

// markup is the row's markup in render version.
func (row liveRow) markup(version int) string {
	return strings.NewReplacer("$id", row.id, "$token", liveToken(version)).Replace(row.renders[min(version, len(row.renders)-1)])
}

// liveStateBeside renders the shard e2eLive.beside by hand: the radio buttons
// that share a name with a row of the other shard.
func liveStateBeside() string {
	var b strings.Builder
	for _, row := range liveRows {
		if row.beside != "" {
			b.WriteString(`<div id="` + row.id + `-beside">` + strings.ReplaceAll(row.beside, "$id", row.id) + `</div>`)
		}
	}
	return b.String()
}

// liveStateContent renders the shard e2eLive.state by hand.
func liveStateContent(version int) string {
	var b strings.Builder
	b.WriteString(`<p id="version">` + strconv.Itoa(version) + `</p>`)
	for _, row := range liveRows {
		b.WriteString(`<div class="row" id="` + row.id + `">` + row.markup(version) + `</div>`)
	}
	return b.String()
}

func liveStatePage() string {
	return `<!DOCTYPE html><html lang="en"><head><meta charset="utf-8"><title>Live state</title><script src="/e2e/recorder.js"></script>` +
		`<script type="module" src="` + ui.AssetsPath + `runtime.js" data-templstack-token="` + liveStateToken + `" data-templstack-build="livestate1"></script></head><body>` +
		`<button id="again" data-ts-` + liveStateKey + `.0="` + html.EscapeString(liveStateToken+` e click [[0,"i","0"]]`) + `">again</button>` +
		`<div><!--ts# ` + liveStateToken + ` e2eLive.beside 1 []-->` + liveStateBeside() + `<!--/ts# ` + liveStateToken + `--></div>` +
		`<div id="shard"><!--ts# ` + liveStateToken + ` e2eLive.state 1 [[0,"i","0"]]-->` + liveStateContent(0) + `<!--/ts# ` + liveStateToken + `--></div>` +
		`<script type="module" src="/e2e/liveState.js"></script></body></html>`
}

func liveStateServer() http.Handler {
	mux := http.NewServeMux()
	script := func(body string) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
			w.Write([]byte(body))
		}
	}
	document := func(w http.ResponseWriter, body string) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write([]byte(body))
	}
	mux.Handle(ui.AssetsPath, ui.Assets())
	mux.Handle("/e2e/recorder.js", script(recorder))
	mux.Handle("/e2e/liveState.js", script(liveStateDriver))
	mux.HandleFunc("POST "+ui.AssetsPath+"shard/e2eLive.state", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Args [1][3]any `json:"args"`
		}
		if err := json.UnmarshalRead(r.Body, &body); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		version, _ := strconv.Atoi(fmt.Sprint(body.Args[0][2]))
		w.Header().Set("X-Templstack-Token", liveToken(version))
		document(w, liveStateContent(version))
	})
	mux.HandleFunc("/e2e/answer", func(w http.ResponseWriter, r *http.Request) {
		version, _ := strconv.Atoi(r.URL.Query().Get("v"))
		document(w, liveStateBeside()+liveStateContent(version))
	})
	mux.HandleFunc("/{$}", func(w http.ResponseWriter, r *http.Request) { document(w, liveStatePage()) })
	return mux
}

// do performs step on the row's control, or on the radio button beside it,
// with input Chrome trusts, so that the
// browser sets what it sets for a visitor, and leaves the control.
func (c *cdp) do(row string, step liveStep) {
	c.t.Helper()
	target := fmt.Sprintf(`document.querySelector(%q)`, ":is(#"+row+", #"+row+"-beside) "+step.selector)
	switch step.do {
	case "type":
		c.evaluate(target + `.focus(), ` + target + `.select()`)
		c.call("Input.insertText", map[string]any{"text": step.value})
	case "key":
		c.evaluate(target + `.focus()`)
		code := map[string]int{"ArrowDown": 40, "ArrowUp": 38, "End": 35}[step.value]
		for _, kind := range []string{"rawKeyDown", "keyUp"} {
			c.call("Input.dispatchKeyEvent", map[string]any{"type": kind, "key": step.value, "code": step.value, "windowsVirtualKeyCode": code, "nativeVirtualKeyCode": code})
		}
	default:
		var at struct{ X, Y float64 }
		box := c.evaluate(`(() => { const e = ` + target + `; e.scrollIntoView({ block: "center" }); const r = e.getBoundingClientRect(); return { X: r.x + r.width / 2, Y: r.y + r.height / 2 }; })()`)
		if err := json.Unmarshal([]byte(box), &at); err != nil {
			c.t.Fatal(err)
		}
		modifiers := 0
		if step.do == "ctrlClick" {
			modifiers = 2
		}
		for _, kind := range []string{"mousePressed", "mouseReleased"} {
			c.call("Input.dispatchMouseEvent", map[string]any{"type": kind, "x": at.X, "y": at.Y, "button": "left", "modifiers": modifiers, "clickCount": 1})
		}
	}
	c.evaluate(`document.activeElement.blur()`)
}

// liveRead is what every row shows and holds.
type liveRead struct {
	Shown  map[string]string `json:"shown"`
	Markup map[string]string `json:"markup"`
}

func (c *cdp) liveRead(expression string) liveRead {
	c.t.Helper()
	var read liveRead
	if err := json.Unmarshal([]byte(c.evaluate(expression)), &read); err != nil {
		c.t.Fatal(err)
	}
	return read
}

// TestLiveStateAgainstANewDefaultInTheBrowser records what Chrome shows in a
// control of a shard after the answers changed its default, for a control the
// visitor changed and for an untouched one, beside what the answer loaded as
// a page shows.
func TestLiveStateAgainstANewDefaultInTheBrowser(t *testing.T) {
	gen.RegisterScript(liveStateKey, liveStateExpressions)
	srv := loggedServer(t, liveStateServer())
	defer srv.Close()
	c, stop := openPage(t, srv.URL+"/")
	defer stop()
	c.checkLiveRows(liveRows)
}

// checkLiveRows has the visitor act on the rows of the page c shows, renders
// them again as often as they have answers, and compares what they show.
func (c *cdp) checkLiveRows(rows []liveRow) {
	t := c.t
	t.Helper()
	for _, row := range rows {
		for _, step := range row.steps {
			c.do(row.id, step)
		}
	}
	left := c.liveRead(`e2eLive.now()`)

	answers := 0
	for _, row := range rows {
		answers = max(answers, len(row.renders)-1)
	}
	var shown, fresh []liveRead
	for version := 1; version <= answers; version++ {
		c.evaluate(fmt.Sprintf(`e2eLive.renderAgain("%d")`, version))
		shown = append(shown, c.liveRead(`e2eLive.now()`))
		fresh = append(fresh, c.liveRead(fmt.Sprintf(`e2eLive.fresh(%d)`, version)))
	}
	if errors := c.evaluate(`e2eLive.errors()`); errors != "[]" {
		t.Errorf("console errors: %s", errors)
	}

	for _, row := range rows {
		if got := left.Shown[row.id]; got != row.left {
			t.Errorf("%s: before the first answer shows %q, want %q", row.id, got, row.left)
		}
		var shows, loaded []string
		for i := range len(row.renders) - 1 {
			shows = append(shows, shown[i].Shown[row.id])
			loaded = append(loaded, fresh[i].Shown[row.id])
			// The answer arrived: the row holds its markup.
			if got, want := shown[i].Markup[row.id], fresh[i].Markup[row.id]; got != want {
				t.Errorf("%s: after answer %d the row holds %s, want %s", row.id, i+1, got, want)
			}
		}
		kept, likeText := "", slices.Equal(shows, loaded)
		if len(row.steps) > 0 {
			stayed := func(value string) bool { return value == left.Shown[row.id] }
			selected := func(value string) bool { return slices.Contains(strings.Fields(value), left.Shown[row.id]) }
			switch {
			case !slices.ContainsFunc(shows, func(v string) bool { return !stayed(v) }):
				kept = "yes"
			case !slices.ContainsFunc(shows, func(v string) bool { return !selected(v) }):
				kept = "added"
			default:
				kept = "no"
			}
			likeText = kept == "yes"
		}
		t.Logf("%-22s left %-5q shows %q fresh %q kept %q like text %v", row.id, left.Shown[row.id], shows, loaded, kept, likeText)
		if !slices.Equal(shows, row.shows) || !slices.Equal(loaded, row.fresh) || kept != row.kept || likeText != row.likeText {
			t.Errorf("%s: shows %q, fresh %q, kept %q, like text %v; want %q, %q, %q, %v",
				row.id, shows, loaded, kept, likeText, row.shows, row.fresh, row.kept, row.likeText)
		}
	}
}

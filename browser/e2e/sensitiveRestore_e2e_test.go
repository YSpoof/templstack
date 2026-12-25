//go:build e2e

package e2e_test

import (
	"encoding/json/v2"
	"fmt"
	"html"
	"net/http"
	"strconv"
	"strings"
	"testing"

	"github.com/yspoof/templstack/ui"
	"github.com/yspoof/templstack/ui/gen"
)

// restoreRow is a liveRow whose control is a sensitive field of a form in the
// shard: before is what the visitor does before the submission, whose answer
// has the runtime give the control back what its author wrote; steps, left and
// the rest are about what follows. keys are digits pressed in the control
// before, and composes text an input method is still composing in it. posted is
// what the control shows once those were done.
type restoreRow struct {
	liveRow
	before         []liveStep
	keys, composes string
	posted         string
}

// named gives each control of markup the row's name.
func named(markup string) string {
	return strings.NewReplacer(`<input`, `<input name="$id"`, `<textarea`, `<textarea name="$id"`).Replace(markup)
}

func namedSelect(attributes, list string) string {
	return liveSelect(` name="$id"`+attributes, list)
}

var restoreRows = []restoreRow{
	// The mark moves from b to a, and back.
	{liveRow: liveRow{id: "SelectUntouched", renders: []string{namedSelect("", "a b!"), namedSelect("", "a! b"), namedSelect("", "a b!")}, left: "b",
		shows: []string{"a", "b"}, fresh: []string{"a", "b"}, likeText: true}},
	{before: []liveStep{arrowUp}, posted: "a", liveRow: liveRow{id: "SelectChanged", renders: []string{namedSelect("", "a b!"), namedSelect("", "a! b"), namedSelect("", "a b!")}, left: "b",
		shows: []string{"a", "b"}, fresh: []string{"a", "b"}, likeText: true}},
	{liveRow: liveRow{id: "RadioUntouched", renders: []string{liveRadios("x y", "y"), liveRadios("x y", "x"), liveRadios("x y", "y")}, left: "y",
		shows: []string{"x", "y"}, fresh: []string{"x", "y"}, likeText: true}},
	{before: []liveStep{radioStep("x")}, posted: "x", liveRow: liveRow{id: "RadioChanged", renders: []string{liveRadios("x y", "y"), liveRadios("x y", "x"), liveRadios("x y", "y")}, left: "y",
		shows: []string{"x", "y"}, fresh: []string{"x", "y"}, likeText: true}},

	// None marked: the select shows its first option, the group none.
	{liveRow: liveRow{id: "SelectNoMark", renders: []string{namedSelect("", "a b"), namedSelect("", "a b!"), namedSelect("", "q a b")}, left: "a",
		shows: []string{"b", "q"}, fresh: []string{"b", "q"}, likeText: true}},
	{before: []liveStep{arrowDown}, posted: "b", liveRow: liveRow{id: "SelectNoMarkChanged", renders: []string{namedSelect("", "a b"), namedSelect("", "a b!"), namedSelect("", "q a b")}, left: "a",
		shows: []string{"b", "q"}, fresh: []string{"b", "q"}, likeText: true}},
	{before: []liveStep{radioStep("x")}, posted: "x", liveRow: liveRow{id: "RadioNoMarkChanged", renders: []string{liveRadios("x y", ""), liveRadios("x y", "x"), liveRadios("x y", "")}, left: "none",
		shows: []string{"x", "none"}, fresh: []string{"x", "none"}, likeText: true}},

	// The visitor chooses again after the answer: theirs stays, also the
	// member that shows already.
	{before: []liveStep{arrowUp}, posted: "a", liveRow: liveRow{id: "SelectChosenAfter", renders: []string{namedSelect("", "a b! c"), namedSelect("", "a b c!"), namedSelect("", "a b! c")},
		steps: []liveStep{arrowUp}, left: "a",
		shows: []string{"a", "a"}, fresh: []string{"c", "b"}, kept: "yes", likeText: true}},
	{before: []liveStep{radioStep("x")}, posted: "x", liveRow: liveRow{id: "RadioChosenAfter", renders: []string{liveRadios("x y", "y"), liveRadios("x y", "x")},
		steps: []liveStep{radioStep("y")}, left: "y",
		shows: []string{"y"}, fresh: []string{"x"}, kept: "yes", likeText: true}},

	// Untouched controls of the other kinds.
	{liveRow: liveRow{id: "TextUntouched", renders: []string{named(liveText("text", "a")), named(liveText("text", "b"))}, left: "a",
		shows: []string{"b"}, fresh: []string{"b"}, likeText: true}},
	{liveRow: liveRow{id: "AreaUntouched", renders: []string{named(liveArea("a")), named(liveArea("b"))}, left: "a",
		shows: []string{"b"}, fresh: []string{"b"}, likeText: true}},
	{liveRow: liveRow{id: "BoxUntouched", renders: []string{named(liveBox(false)), named(liveBox(true)), named(liveBox(false))}, left: "off",
		shows: []string{"on", "off"}, fresh: []string{"on", "off"}, likeText: true}},
	{liveRow: liveRow{id: "MultiUntouched", renders: []string{namedSelect(" multiple", "a b!"), namedSelect(" multiple", "a! b")}, left: "b",
		shows: []string{"a"}, fresh: []string{"a"}, likeText: true}},

	// A text the visitor typed: the browser keeps what the runtime gave back.
	{before: []liveStep{{do: "type", selector: "input", value: "mine"}}, posted: "mine", liveRow: liveRow{id: "TextTyped", renders: []string{named(liveText("text", "a")), named(liveText("text", "b"))}, left: "a",
		shows: []string{"a"}, fresh: []string{"b"}}},
	{before: []liveStep{{do: "type", selector: "textarea", value: "mine"}}, posted: "mine", liveRow: liveRow{id: "AreaTyped", renders: []string{named(liveArea("a")), named(liveArea("b"))}, left: "a",
		shows: []string{"a"}, fresh: []string{"b"}}},
	{before: []liveStep{boxClick}, posted: "on", liveRow: liveRow{id: "BoxChanged", renders: []string{named(liveBox(false)), named(liveBox(true))}, left: "off",
		shows: []string{"off"}, fresh: []string{"on"}}},
	{before: []liveStep{optionStep("click", "a")}, posted: "a", liveRow: liveRow{id: "MultiChanged", renders: []string{namedSelect(" multiple", "a b!"), namedSelect(" multiple", "a! b")}, left: "b",
		shows: []string{"b"}, fresh: []string{"a"}}},
	{before: []liveStep{{do: "type", selector: "input", value: "hunter2"}}, posted: "hunter2",
		liveRow: liveRow{id: "PasswordTyped", renders: []string{named(`<input type="password">`)}, likeText: true}},

	// Text the control's type does not take: it is on screen, and no value
	// tells of it.
	{before: []liveStep{{do: "type", selector: "input", value: "4111-22"}}, liveRow: liveRow{id: "NumberUnread", renders: []string{named(`<input type="number">`)}, likeText: true}},
	{keys: "12", liveRow: liveRow{id: "DateHalf", renders: []string{named(`<input type="date">`)}, likeText: true}},
	{keys: "11", liveRow: liveRow{id: "TimeHalf", renders: []string{named(`<input type="time">`)}, likeText: true}},
	{keys: "12", liveRow: liveRow{id: "MonthHalf", renders: []string{named(`<input type="month">`)}, likeText: true}},
	{keys: "12", liveRow: liveRow{id: "WeekHalf", renders: []string{named(`<input type="week">`)}, likeText: true}},
	{keys: "12", liveRow: liveRow{id: "DateTimeHalf", renders: []string{named(`<input type="datetime-local">`)}, likeText: true}},
	// Last: the composition ends as another control takes the focus.
	{composes: "mine", posted: "mine", liveRow: liveRow{id: "TextComposing", renders: []string{named(`<input>`)}, likeText: true}},
}

// enter presses the row's keys and starts its composition.
func (c *cdp) enter(row restoreRow) {
	c.t.Helper()
	if row.keys == "" && row.composes == "" {
		return
	}
	c.evaluate(`document.querySelector("#` + row.id + ` input").focus()`)
	for _, digit := range row.keys {
		key := string(digit)
		press := map[string]any{"type": "keyDown", "key": key, "code": "Digit" + key, "text": key, "windowsVirtualKeyCode": int(digit), "nativeVirtualKeyCode": int(digit)}
		c.call("Input.dispatchKeyEvent", press)
		c.call("Input.dispatchKeyEvent", map[string]any{"type": "keyUp", "key": key, "code": "Digit" + key, "windowsVirtualKeyCode": int(digit), "nativeVirtualKeyCode": int(digit)})
	}
	if row.composes != "" {
		c.call("Input.imeSetComposition", map[string]any{"text": row.composes, "selectionStart": len(row.composes), "selectionEnd": len(row.composes)})
	}
}

// domNode is what onScreen reads of DOM.describeNode's answer.
type domNode struct {
	Type        int       `json:"nodeType"`
	Value       string    `json:"nodeValue"`
	Children    []domNode `json:"children"`
	ShadowRoots []domNode `json:"shadowRoots"`
}

func (n domNode) text() string {
	if n.Type == 3 {
		return n.Value
	}
	var b strings.Builder
	for _, child := range append(n.ShadowRoots, n.Children...) {
		b.WriteString(child.text())
	}
	return b.String()
}

// onScreen returns the text inside the row's control, that of the elements
// Chrome itself puts in an input included: what the control shows, whatever
// its value says.
func (c *cdp) onScreen(row string) string {
	c.t.Helper()
	var control struct {
		Result struct {
			ObjectID string `json:"objectId"`
		} `json:"result"`
	}
	if err := json.Unmarshal(c.call("Runtime.evaluate", map[string]any{"expression": `document.querySelector("#` + row + ` :is(input, select, textarea)")`}), &control); err != nil {
		c.t.Fatal(err)
	}
	var described struct {
		Node domNode `json:"node"`
	}
	if err := json.Unmarshal(c.call("DOM.describeNode", map[string]any{"objectId": control.Result.ObjectID, "depth": -1, "pierce": true}), &described); err != nil {
		c.t.Fatal(err)
	}
	return described.Node.text()
}

// restoreContent renders the shard e2eRestore.box by hand: the form, each
// row's control one of its sensitive fields.
func restoreContent(version int) string {
	var names []string
	var b strings.Builder
	for _, row := range restoreRows {
		names = append(names, row.id)
		b.WriteString(`<div class="row" id="` + row.id + `">` + row.markup(version) + `</div>`)
	}
	marker, err := json.Marshal([]any{"e2eRestore.save", 0, "", []string{}, names})
	if err != nil {
		panic(err)
	}
	return `<p id="version">` + strconv.Itoa(version) + `</p><form novalidate="" method="post" action="/?_form=e2eRestore.save" data-ts-form="` + liveToken(version) + ` ` + html.EscapeString(string(marker)) + `">` + b.String() + `</form>`
}

// restoreServer serves the page of restoreRows, whose form answer answers.
func restoreServer(answer http.HandlerFunc) http.Handler {
	mux := http.NewServeMux()
	document := func(w http.ResponseWriter, body string) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write([]byte(body))
	}
	mux.Handle(ui.AssetsPath, ui.Assets())
	mux.Handle("/e2e/recorder.js", jsScript(recorder))
	mux.Handle("/e2e/liveState.js", jsScript(liveStateDriver))
	mux.HandleFunc("POST "+ui.AssetsPath+"shard/e2eRestore.box", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Args [1][3]any `json:"args"`
		}
		if err := json.UnmarshalRead(r.Body, &body); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		version, _ := strconv.Atoi(fmt.Sprint(body.Args[0][2]))
		w.Header().Set("X-Templstack-Token", liveToken(version))
		document(w, restoreContent(version))
	})
	mux.HandleFunc("GET /e2e/answer", func(w http.ResponseWriter, r *http.Request) {
		version, _ := strconv.Atoi(r.URL.Query().Get("v"))
		document(w, restoreContent(version))
	})
	mux.HandleFunc("POST /{$}", answer)
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		document(w, `<!DOCTYPE html><html lang="en"><head><meta charset="utf-8"><title>Sensitive fields given back</title><script src="/e2e/recorder.js"></script>`+
			`<script type="module" src="`+ui.AssetsPath+`runtime.js" data-templstack-token="`+liveStateToken+`" data-templstack-build="restore1"></script></head><body>`+
			`<button id="again" data-ts-`+liveStateKey+`.0="`+html.EscapeString(liveStateToken+` e click [[0,"i","0"]]`)+`">again</button>`+
			`<div id="shard"><!--ts# `+liveStateToken+` e2eRestore.box 1 [[0,"i","0"]]-->`+restoreContent(0)+`<!--/ts# `+liveStateToken+`--></div>`+
			`<script type="module" src="/e2e/liveState.js"></script></body></html>`)
	})
	return mux
}

// TestSensitiveChoiceGivenBackIsNotTheVisitors: what the runtime gave a
// sensitive control back, after a 422 in place and after a stay that keeps the
// values, is its author's: a later answer of its shard that moves the mark
// moves the control, until the visitor chooses again. And nothing of what the
// visitor entered is left on screen, also where the control's value does not
// tell of it.
func TestSensitiveChoiceGivenBackIsNotTheVisitors(t *testing.T) {
	gen.RegisterScript(liveStateKey, liveStateExpressions)
	for name, answer := range map[string]http.HandlerFunc{
		"422": func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusUnprocessableEntity)
			w.Write([]byte(`{"errors":{"Other":"is wrong"}}`))
		},
		"keepValues": func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("X-Templstack-Stay", "keep")
			w.WriteHeader(http.StatusNoContent)
		},
	} {
		t.Run(name, func(t *testing.T) {
			srv := loggedServer(t, restoreServer(answer))
			defer srv.Close()
			c, stop := openPage(t, srv.URL+"/")
			defer stop()
			rows := make([]liveRow, len(restoreRows))
			authors := map[string]string{}
			for i, row := range restoreRows {
				rows[i], authors[row.id] = row.liveRow, c.onScreen(row.id)
			}
			loaded := c.liveRead(`e2eLive.now()`).Shown
			for _, row := range restoreRows {
				for _, step := range row.before {
					c.do(row.id, step)
				}
				c.enter(row)
			}
			posted := c.liveRead(`e2eLive.now()`).Shown
			for _, row := range restoreRows {
				if len(row.before) == 0 && row.keys == "" && row.composes == "" {
					continue
				}
				if text := c.onScreen(row.id); posted[row.id] != row.posted || (posted[row.id] == loaded[row.id] && text == authors[row.id]) {
					t.Fatalf("%s: before the submission holds %q, with %q on screen; want %q, and not what the page loaded with", row.id, posted[row.id], text, row.posted)
				}
			}
			// Every control is given back in one task: the typed text tells.
			if got := c.evaluate(`(async () => {
				const typed = document.querySelector("#TextTyped input");
				if (typed.value !== "mine") return "not typed: " + typed.value;
				document.querySelector("form").requestSubmit();
				for (let i = 0; i < 1000 && typed.value === "mine"; i++) {
					const { promise, resolve } = Promise.withResolvers();
					setTimeout(resolve, 10);
					await promise;
				}
				return typed.value;
			})()`); got != `"a"` {
				t.Fatalf("after the submission the typed text shows %s, want its author's", got)
			}
			for _, row := range restoreRows {
				if text := c.onScreen(row.id); text != authors[row.id] {
					t.Errorf("%s: after the submission %q is on screen, want its author's %q", row.id, text, authors[row.id])
				}
			}
			c.checkLiveRows(rows)
		})
	}
}

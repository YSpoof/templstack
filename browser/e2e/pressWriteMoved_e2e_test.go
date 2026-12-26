//go:build e2e

package e2e_test

import (
	"slices"
	"strings"
	"testing"
	"time"
)

// A field bound with Lazy or Debounce, typed in and focused, in a row its
// block moves (pressWrite_e2e_test.go): in a browser without moveBefore the
// row is taken out and put in again, which the visitor did not do.

// pressWriteNoMove deletes moveBefore before the runtime loads.
const pressWriteNoMove = `<script>delete Element.prototype.moveBefore; delete Document.prototype.moveBefore; delete DocumentFragment.prototype.moveBefore;</script>`

// openMovedField opens the page of kind, types into the field of the last row,
// with the caret at 2, and has the rows reversed. e2eWrite.told is what the
// field was told by then.
func openMovedField(t *testing.T, kind, options, head string) *cdp {
	t.Helper()
	c, _ := openPressWrite(t, kind, options, head)
	if got, want := c.evaluate(`"moveBefore" in Element.prototype`), map[bool]string{true: "true", false: "false"}[head == ""]; got != want {
		t.Fatalf("moveBefore: %s, want %s", got, want)
	}
	c.evaluate(`e2eWrite.pick.set("abc!")`) // a render that moves nothing
	time.Sleep(100 * time.Millisecond)
	c.typeInField("typed")
	c.evaluate(`(() => {
		const field = document.querySelector("#field");
		Object.assign(e2eWrite, { field, told: [] });
		field.setSelectionRange(2, 2);
		for (const type of ["blur", "focusout", "change", "focus"]) field.addEventListener(type, (e) => e2eWrite.told.push([e.type, field.isConnected, document.activeElement?.id || document.activeElement?.localName]));
	})()`)
	c.evaluate(`e2eWrite.pick.set("cba")`)
	time.Sleep(200 * time.Millisecond)
	return c
}

// TestDelayedWriteOfAMovedFieldInTheBrowser: the rows are reversed while the
// last one's field holds a text not written yet. The field keeps its focus,
// caret and text, and the write waits until the visitor leaves it. Without
// moveBefore Chrome tells the field change, blur and focusout as it is moved.
func TestDelayedWriteOfAMovedFieldInTheBrowser(t *testing.T) {
	for _, row := range []struct{ name, kind, options, head string }{
		{"lazy without moveBefore", "rows", "lazy", pressWriteNoMove},
		{"lazy with moveBefore", "rows", "lazy", ""},
		{"debounce without moveBefore", "rowsDebounced", slowDebounce, pressWriteNoMove},
		{"debounce with moveBefore", "rowsDebounced", slowDebounce, ""},
	} {
		t.Run(row.name, func(t *testing.T) {
			c := openMovedField(t, row.kind, row.options, row.head)
			told := c.evaluate(`e2eWrite.told`)
			t.Logf("events [type, isConnected, activeElement]: %s", told)
			if row.head == "" && told != "[]" {
				t.Errorf("the move told %s, want nothing", told)
			}
			if row.head != "" && (!strings.Contains(told, `["change",`) || !strings.Contains(told, `["blur",`)) {
				t.Errorf("the move told %s, want change and blur: this Chrome tells them no more, so nothing here tests isMoving (browser/dom.js)", told)
			}
			check := func(when, want string) {
				t.Helper()
				if got := c.evaluate(`[[...document.querySelectorAll("li")].map((li) => li.dataset.templstackKey).join(""), document.querySelector("#field") === e2eWrite.field, document.activeElement === e2eWrite.field, e2eWrite.field.selectionStart, e2eWrite.field.value, document.querySelector("#text").textContent]`); got != want {
					t.Errorf("%s: the rows, the same field, its focus, caret and text, and the signal: %s, want %s", when, got, want)
				}
			}
			check("moved", `["cba",true,true,2,"typed",""]`)
			c.evaluate(`e2eWrite.field.blur()`)
			c.checkWrite("pick=abc!", "pick=cba", "text=typed")
			check("left", `["cba",true,false,2,"typed","typed"]`)
		})
	}
}

// TestHandlerOfAMovedFieldsEventInTheBrowser: a handler around the rows hears
// what the move tells the field, and reads the text typed. The visitor leaving
// the field tells no second change.
func TestHandlerOfAMovedFieldsEventInTheBrowser(t *testing.T) {
	for _, kind := range []string{"rowsChange", "rowsFocusout"} {
		t.Run(kind, func(t *testing.T) {
			c := openMovedField(t, kind, "lazy", pressWriteNoMove)
			log := c.writeSeen().Log
			t.Logf("saw %v; told %s", log, c.evaluate(`e2eWrite.told`))
			heard := slices.DeleteFunc(slices.Clone(log), func(what string) bool { return !strings.HasPrefix(what, "heard") })
			if !slices.Equal(heard, []string{"heard:typed"}) {
				t.Errorf("the handler: %v, want it run once, with the text typed", heard)
			}
			if got := c.evaluate(`[document.activeElement === e2eWrite.field, e2eWrite.field.selectionStart, e2eWrite.field.value, document.querySelector("#text").textContent]`); got != `[true,2,"typed","typed"]` {
				t.Errorf("the field's focus, caret and text, and the signal: %s", got)
			}
			if errors := c.evaluate(`[...e2eErrors, ...e2eUncaught]`); errors != "[]" {
				t.Errorf("console: %s", errors)
			}
		})
	}
}

// TestEnterInAMovedFieldInTheBrowser: Enter with nothing more typed. After a
// move without moveBefore Chrome tells no change for it, so the write waits
// until the field is left (docs/handleroptions.md).
func TestEnterInAMovedFieldInTheBrowser(t *testing.T) {
	for _, row := range []struct {
		name, head string
		entered    []string
	}{
		{"without moveBefore", pressWriteNoMove, []string{"pick=abc!", "pick=cba"}},
		{"with moveBefore", "", []string{"pick=abc!", "pick=cba", "text=typed"}},
	} {
		t.Run(row.name, func(t *testing.T) {
			c := openMovedField(t, "rows", "lazy", row.head)
			c.call("Input.dispatchKeyEvent", map[string]any{"type": "keyDown", "key": "Enter", "code": "Enter", "windowsVirtualKeyCode": 13, "text": "\r"})
			c.checkWrite(row.entered...)
			c.evaluate(`e2eWrite.field.blur()`)
			c.checkWrite("pick=abc!", "pick=cba", "text=typed")
		})
	}
}

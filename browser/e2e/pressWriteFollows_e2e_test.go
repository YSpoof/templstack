//go:build e2e

package e2e_test

import (
	"slices"
	"testing"
	"time"
)

// What a press that made a field's waiting write goes on with
// (pressWrite_e2e_test.go): the choice in a box or a radio button, a click put
// back, and what follows from the text, which the click's handler finds.

// typeAndClick types into the field and clicks #press.
func (c *cdp) typeAndClick() {
	c.t.Helper()
	c.typeInField("typed")
	at := c.pressPoint()
	c.mouse("mousePressed", at)
	time.Sleep(100 * time.Millisecond)
	c.mouse("mouseReleased", at)
}

// TestChoiceOverADelayedWriteInTheBrowser: a click on a box or a radio button
// of the block, which a handler on the way of the click has render, with what
// the signals say, before the choice is read. The choice stays, and a click
// put back leaves none.
func TestChoiceOverADelayedWriteInTheBrowser(t *testing.T) {
	for _, row := range []struct{ kind, want string }{
		{"wayBox", `["typed","","true",true]`},
		{"wayRadios", `["typed","x","false",true]`},
		{"boundRadios", `["typed","x","false",true]`},
		// The change's handler refuses it: it sets what the block shows alone.
		{"refusedBox", `["typed","z","false",false]`},
		{"refusedRadios", `["typed","z","false",false]`},
		{"cancelled", `["typed","","false",false]`},
		{"outsideCancelled", `["typed","","false",false]`},
	} {
		t.Run(row.kind, func(t *testing.T) {
			c, _ := openPressWrite(t, row.kind, "lazy", "")
			c.typeAndClick()
			time.Sleep(200 * time.Millisecond)
			t.Logf("saw %+v", c.writeSeen())
			if got := c.evaluate(`[...["#text", "#pick", "#done"].map((id) => document.querySelector(id).textContent), document.querySelector("#press").checked]`); got != row.want {
				t.Errorf("the text, the pick, the box's signal and the box: %s, want %s", got, row.want)
			}
			if errors := c.evaluate(`[...e2eErrors, ...e2eUncaught]`); errors != "[]" {
				t.Errorf("console: %s", errors)
			}
		})
	}
}

// TestUnsavedChoiceOverADelayedWriteInTheBrowser: a box, or a radio button,
// whose signal no handler writes, is clicked while the block renders for the
// text. It stays as clicked, and the form posts it.
func TestUnsavedChoiceOverADelayedWriteInTheBrowser(t *testing.T) {
	for kind, want := range map[string]string{"plainBox": "on", "plainRadios": "x"} {
		t.Run(kind, func(t *testing.T) {
			c, posted := openPressWrite(t, kind, "lazy", "")
			c.typeAndClick()
			time.Sleep(200 * time.Millisecond)
			if got := c.evaluate(`document.querySelector("#press").checked`); got != "true" {
				t.Errorf("checked: %s, want it as clicked; saw %+v", got, c.writeSeen())
			}
			c.evaluate(`document.querySelector("#sender").requestSubmit()`)
			c.until("the form's answer", `document.title === "outside"`)
			posted.Lock()
			defer posted.Unlock()
			if !slices.Equal(posted.sent, []string{want}) {
				t.Errorf("sent %q, want %q", posted.sent, want)
			}
		})
	}
}

// TestSliderAfterATypedNumberInTheBrowser: a field and a slider of one signal,
// both with the same delay. The slider, touched last, wins, also when a slow
// page has its change come before the end of the press it was made by.
func TestSliderAfterATypedNumberInTheBrowser(t *testing.T) {
	for _, options := range []string{"lazy", "debounce:300"} {
		t.Run(options, func(t *testing.T) {
			c, _ := openPressWrite(t, "delayedRange", options, "")
			c.evaluate(`document.querySelector("#field").select()`)
			c.typeInField("40")
			c.evaluate(`(() => {
				const slow = (e) => { if (e.target.id === "press") for (const until = performance.now() + 150; performance.now() < until;); };
				document.addEventListener("input", slow, true);
				document.querySelector("#press").addEventListener("change", (e) => e2eWrite.note("slider " + e.target.value));
			})()`)
			at := c.pressPoint()
			c.call("Input.synthesizeTapGesture", map[string]any{"x": at.X + 60, "y": at.Y, "duration": 10, "gestureSourceType": "mouse"})
			time.Sleep(1300 * time.Millisecond)
			seen := c.writeSeen()
			t.Logf("saw %v at %v; events %v", seen.Log, seen.At, seen.Events)
			got := c.evaluate(`["#field", "#press"].map((id) => document.querySelector(id).value).concat(document.querySelector("#text").textContent)`)
			value := c.evaluate(`document.querySelector("#press").value`)
			if want := "[" + value + "," + value + "," + value + "]"; got != want || value == `"40"` || value == `"50"` {
				t.Errorf("the field, the slider and the signal: %s, want the slider's", got)
			}
		})
	}
}

// TestSliderUnderAFingerAfterATypedNumberInTheBrowser: the slider is moved by a
// finger, which leaves the focus, and the text no change told yet, in the
// field. The slider still wins, also once the field is left.
func TestSliderUnderAFingerAfterATypedNumberInTheBrowser(t *testing.T) {
	for _, options := range []string{"lazy", "debounce:300"} {
		t.Run(options, func(t *testing.T) {
			c, _ := openPressWrite(t, "range", options, "")
			c.call("Emulation.setTouchEmulationEnabled", map[string]any{"enabled": true})
			c.typeInField("40")
			at := c.pressPoint()
			c.call("Input.dispatchTouchEvent", map[string]any{"type": "touchStart", "touchPoints": []any{map[string]any{"x": at.X + 60, "y": at.Y}}})
			c.call("Input.dispatchTouchEvent", map[string]any{"type": "touchEnd", "touchPoints": []any{}})
			c.until("the slider's move", `document.querySelector("#press").value !== "0"`)
			time.Sleep(500 * time.Millisecond) // past the delay, and the click of the tap
			t.Logf("events %v", c.writeSeen().Events)
			if got := c.evaluate(`document.activeElement.id`); got != `"field"` {
				t.Errorf("the focus after the tap: %s, want it still in the field", got)
			}
			check := func(when string) {
				t.Helper()
				value := c.evaluate(`document.querySelector("#press").value`)
				got := c.evaluate(`["#field", "#press"].map((id) => document.querySelector(id).value).concat(document.querySelector("#text").textContent)`)
				if want := "[" + value + "," + value + "," + value + "]"; got != want || value == `"40"` {
					t.Errorf("%s: the field, the slider and the signal: %s, want the slider's", when, got)
				}
			}
			check("after the tap")
			c.evaluate(`document.querySelector("#field").blur()`)
			time.Sleep(200 * time.Millisecond)
			check("the field left")
			if errors := c.evaluate(`[...e2eErrors, ...e2eUncaught]`); errors != "[]" {
				t.Errorf("console: %s", errors)
			}
		})
	}
}

// TestTextUndoneBeforeAnotherFieldOfItsSignalInTheBrowser: a letter typed and
// deleted tells no change as its field is left with Tab. Its write does not
// land, once its delay ends, over what is typed in the next field.
func TestTextUndoneBeforeAnotherFieldOfItsSignalInTheBrowser(t *testing.T) {
	c, _ := openPressWrite(t, "secondText", "debounce:1000", "")
	key := func(name string, code int) {
		for _, kind := range []string{"rawKeyDown", "keyUp"} {
			c.call("Input.dispatchKeyEvent", map[string]any{"type": kind, "key": name, "code": name, "windowsVirtualKeyCode": code, "nativeVirtualKeyCode": code})
		}
	}
	c.typeInField("b")
	key("Backspace", 8)
	key("Tab", 9)
	if got := c.evaluate(`[document.querySelector("#field").value, document.activeElement.id]`); got != `["","press"]` {
		t.Fatalf("the first field and the focus: %s, want it empty and left", got)
	}
	c.call("Input.insertText", map[string]any{"text": "z"})
	time.Sleep(2500 * time.Millisecond) // past both delays
	seen := c.writeSeen()
	t.Logf("saw %v at %v; events %v", seen.Log, seen.At, seen.Events)
	if slices.Contains(seen.Events, "change") {
		t.Errorf("the events came as %v, want no change", seen.Events)
	}
	if got := c.evaluate(`["#field", "#press"].map((id) => document.querySelector(id).value).concat(document.querySelector("#text").textContent)`); got != `["z","z","z"]` {
		t.Errorf("the fields and the signal: %s, want the text typed last", got)
	}
	if errors := c.evaluate(`[...e2eErrors, ...e2eUncaught]`); errors != "[]" {
		t.Errorf("console: %s", errors)
	}
}

// TestHandlerFindsWhatFollowsFromADelayedWriteInTheBrowser: the handler of the
// click submits a form whose hidden field shows the text, or reads a signal an
// effect sets from it.
func TestHandlerFindsWhatFollowsFromADelayedWriteInTheBrowser(t *testing.T) {
	t.Run("a hidden field", func(t *testing.T) {
		c, posted := openPressWrite(t, "submits", "lazy", "")
		c.typeAndClick()
		c.until("the form's answer", `document.title === "outside"`)
		posted.Lock()
		defer posted.Unlock()
		if !slices.Equal(posted.sent, []string{"typed"}) {
			t.Errorf("sent %q, want the typed text", posted.sent)
		}
	})
	t.Run("an effect's signal", func(t *testing.T) {
		c, _ := openPressWrite(t, "effect", "lazy", "")
		c.typeAndClick()
		c.checkWrite("click", "text=typed", "kept:typed!")
	})
}

// TestResetOverADelayedWriteInTheBrowser: a press of the form's reset button.
// The field shows its default, and so does its signal.
func TestResetOverADelayedWriteInTheBrowser(t *testing.T) {
	for _, options := range []string{"lazy", slowDebounce} {
		t.Run(options, func(t *testing.T) {
			c, _ := openPressWrite(t, "reset", options, "")
			c.typeAndClick()
			time.Sleep(1200 * time.Millisecond) // past the limit of the wait
			if got := c.evaluate(`[document.querySelector("#text").textContent, document.querySelector("#field").value]`); got != `["",""]` {
				t.Errorf("the signal and the field: %s, want both empty; saw %+v", got, c.writeSeen())
			}
		})
	}
}

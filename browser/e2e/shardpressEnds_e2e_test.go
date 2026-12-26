//go:build e2e

package e2e_test

import (
	"slices"
	"testing"
)

// The ends of a press that has no pointerup (browser/press.js). A headed
// Chrome tells none for a click whose button went up with a select's list
// open, when Escape or Enter on the same option closes the list; a headless one tells it, so the
// cases leave it out (shardpressHeaded_e2e_test.go drives a headed one). A press of a scrollbar has its pointerup in both.

// keyDown presses key, whose key code is code, and lets it go unless it is a
// modifier. It types no text.
func (c *cdp) keyDown(key string, code int) {
	c.t.Helper()
	press := map[string]any{"type": "rawKeyDown", "key": key, "code": key, "windowsVirtualKeyCode": code, "nativeVirtualKeyCode": code}
	if key == "Shift" {
		press["code"], press["modifiers"] = "ShiftLeft", 8
	}
	c.call("Input.dispatchKeyEvent", press)
	if key != "Shift" {
		press["type"] = "keyUp"
		c.call("Input.dispatchKeyEvent", press)
	}
}

// answerAtOnce has the shard answer and fails when the answer waits; it
// returns how long it took to be applied, in ms.
func (c *cdp) answerAtOnce() float64 {
	c.t.Helper()
	c.evaluate(`(() => {
		e2ePress.log.length = e2ePress.at.length = 0; // a key may have clicked
		const field = document.querySelector("#field");
		field.value = "3";
		for (const type of ["input", "change"]) field.dispatchEvent(new Event(type, { bubbles: true }));
	})()`)
	c.until("the answer applied", `e2ePress.log.includes("shard")`)
	seen := c.pressSeen()
	if !slices.Equal(seen.Log, []string{"before", "shard"}) || seen.At[1]-seen.At[0] >= 3000 {
		c.t.Errorf("saw %v at %v, want the answer applied as it came", seen.Log, seen.At)
	}
	return seen.At[len(seen.At)-1] - seen.At[0]
}

// TestShardAnswerAfterAPressWithoutAReleaseInTheBrowser: an answer that comes
// once a key or a move without a button told that a press is over is applied
// at once, not at the limit of 5 seconds.
func TestShardAnswerAfterAPressWithoutAReleaseInTheBrowser(t *testing.T) {
	escape := func(c *cdp, _ pressPoint) {
		if got := c.evaluate(`document.querySelector("#press").matches(":open")`); got != "true" {
			c.t.Fatalf("the select's list is open: %s", got)
		}
		c.keyDown("Escape", 27)
		c.until("the list closed", `!document.querySelector("#press").matches(":open")`)
	}
	// Not Tab, which may take the focus out of the page: a blur of the window.
	letter := func(c *cdp, _ pressPoint) { c.keyDown("x", 88) }
	move := func(c *cdp, at pressPoint) {
		c.call("Input.dispatchMouseEvent", map[string]any{"type": "mouseMoved", "x": at.X + 200, "y": at.Y, "buttons": 0})
	}
	release := func(c *cdp, at pressPoint) { c.mouse("mouseReleased", at) }
	for _, row := range []struct {
		name, page string
		right      float64 // of the middle of #press
		ends       []func(*cdp, pressPoint)
	}{
		{"a select's list closed with Escape, then a key", "select", 0, []func(*cdp, pressPoint){escape, letter}},
		{"a select's list closed with Escape, then a move", "select", 0, []func(*cdp, pressPoint){escape, move}},
		{"a scrollbar, then a key", "list", 142, []func(*cdp, pressPoint){letter}},
		{"a scrollbar let go", "list", 142, []func(*cdp, pressPoint){release}},
	} {
		t.Run(row.name, func(t *testing.T) {
			c, stop := openPress(t, row.page, "", nil)
			defer stop()
			c.evaluate(`document.querySelector("#field").focus()`)
			at := c.pressPoint()
			at.X += row.right
			c.mouse("mousePressed", at)
			if row.page == "list" {
				c.until("the list scrolled", `document.querySelector("#press").scrollTop > 0`)
			}
			for _, end := range row.ends {
				end(c, at)
			}
			c.answerAtOnce()
			c.noPressErrors()
		})
	}
}

// TestShiftClickOverAnAnswerInTheBrowser: a modifier pressed, or repeated by
// the keyboard, during a click does not end the press.
func TestShiftClickOverAnAnswerInTheBrowser(t *testing.T) {
	c, stop := openPress(t, "moved", "", nil)
	defer stop()
	at := c.typeAndPress("3")
	c.keyDown("Shift", 16)
	c.keyDown("Shift", 16)
	c.heldStill()
	c.mouse("mouseReleased", at)
	c.until("the answer applied", `e2ePress.log.includes("shard")`)
	if seen, want := c.pressSeen(), []string{"before", "click", "handled", "shard"}; !slices.Equal(seen.Log, want) {
		t.Errorf("saw %v, want %v", seen.Log, want)
	}
	c.noPressErrors()
}

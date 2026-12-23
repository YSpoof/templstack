//go:build e2e

package browsercases

import (
	"slices"
	"testing"
	"time"
)

const recordNow = `[document.querySelector("#record").textContent, document.querySelector("#draft").value, location.search].join(" ")`

// takeStored returns what store and left noted since the last call.
func takeStored() []string {
	stored.Lock()
	defer stored.Unlock()
	list := stored.list
	stored.list = nil
	return list
}

// expectStored fails unless store and left noted want since takeStored.
func expectStored(t *testing.T, want ...string) {
	t.Helper()
	if got := takeStored(); !slices.Equal(got, want) {
		t.Errorf("saved %q, want %q", got, want)
	}
}

// answerGuards answers the leave guard with answer and counts its questions
// in the global asked.
func (c *cdp) answerGuards(answer string) {
	c.t.Helper()
	c.evaluate(`globalThis.asked = 0; globalThis.confirm = () => (asked++, ` + answer + `)`)
}

// Next, whose click sets the page's key, asks the leave guard for an unsaved
// draft as a link does: accepted, the next record is shown with a draft of
// its own; declined, the record on screen stays, which Save then writes.
// Without a guard the draft goes as with a link. Until the next record is
// shown the page is the old one's: its leave handler and a Save meanwhile
// write that.
func TestNextRecordWithADraft(t *testing.T) {
	for _, tc := range []struct {
		name, path, answer, asked, shown string
		during, after                    []string
	}{
		{"accepted", "/record?guard=", "true", "1", "2|  ?guard=&id=2", []string{"left 1 typed", "1 typed"}, []string{"2 "}},
		{"declined", "/record?guard=", "false", "1", "1| typed ?guard=", []string{"1 typed"}, []string{"1 typed"}},
		{"unguarded", "/record", "false", "0", "2|  ?id=2", []string{"left 1 typed", "1 typed"}, []string{"2 "}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			onBothDrivers(t, 700*time.Millisecond, tc.path, func(t *testing.T, c *cdp, _ *filterServer) {
				c.answerGuards(tc.answer)
				c.evaluate(`globalThis.lives = []; new MutationObserver(() => lives.push(document.querySelector("#live").textContent)).observe(document.body, { subtree: true, childList: true, characterData: true })`)
				entries := c.evaluate(`history.length`)
				takeStored()
				c.click("#draft")
				c.typeKeys("typed")
				c.click("#next")
				time.Sleep(200 * time.Millisecond)
				c.click("#store")
				time.Sleep(150 * time.Millisecond)
				c.expect("while the next one is asked for", `document.querySelector("#live").textContent + location.search.includes("id=2")`, "1false")
				expectStored(t, tc.during...)
				time.Sleep(900 * time.Millisecond)
				c.expect("after Next", recordNow, tc.shown)
				c.expect("asked", `String(asked)`, tc.asked)
				c.expect("the number shown", `String(lives.lastIndexOf("1") < lives.indexOf("2") || !lives.includes("2"))`, "true")
				if got := c.evaluate(`history.length`); got != entries {
					t.Errorf("%s history entries, want %s", got, entries)
				}
				c.click("#store")
				time.Sleep(300 * time.Millisecond)
				expectStored(t, tc.after...)
			})
		})
	}
}

// A select bound to a key, beside an unsaved draft: declined, it shows the
// page's kind again; accepted, the page of its choice, the select in focus,
// and the draft, which is the record's and not its kind's.
func TestSelectBesideADraft(t *testing.T) {
	const now = `[document.querySelector("#kindShown").textContent, document.querySelector("#kind").value, document.querySelector("#draft").value, location.search, asked].join(" ")`
	onBothDrivers(t, 0, "/record?guard=", func(t *testing.T, c *cdp, srv *filterServer) {
		c.answerGuards("false")
		c.click("#draft")
		c.typeKeys("typed")
		for i, want := range []string{"one one typed ?guard= 1", "one one typed ?guard= 2"} {
			c.evaluate(`document.querySelector("#kind").focus()`)
			c.typeKeys("t")
			time.Sleep(700 * time.Millisecond)
			c.expect("declined", now, want)
			if n := srv.count(); n != 0 {
				t.Errorf("%d: %d pages asked for", i, n)
			}
			time.Sleep(time.Second) // the select's own search of its options
		}
		c.answerGuards("true")
		c.typeKeys("t")
		c.waitFor(`document.querySelector("#kindShown").textContent === "two"`)
		time.Sleep(100 * time.Millisecond)
		c.expect("accepted", now+` + document.activeElement.id`, "two two typed ?guard=&kind=two 1kind")
	})
}

// A timer that goes to the next record each second beside an unsaved draft
// asks nothing and takes nothing, with a guard or without.
func TestTimerBesideADraft(t *testing.T) {
	for _, path := range []string{"/record?guard=&tick=", "/record?tick="} {
		t.Run(path, func(t *testing.T) {
			onBothDrivers(t, 0, path, func(t *testing.T, c *cdp, _ *filterServer) {
				c.answerGuards("false")
				c.click("#draft")
				c.typeKeys("typed")
				before := c.evaluate(recordNow)
				takeStored()
				time.Sleep(3500 * time.Millisecond)
				if got := c.evaluate(recordNow); got != before {
					t.Errorf("the record %s, want %s", got, before)
				}
				c.expect("asked", `String(asked)`, "0")
				expectStored(t)
			})
		})
	}
}

// A search box without a binding, an id or a name, whose on.Input handler
// sets the key, beside another edited field: the page is rendered as the
// visitor types, the box keeps its text, its focus and its caret, and the
// other field its text.
func TestSearchBoxWithAHandler(t *testing.T) {
	const box = `document.querySelector("input[type=search]")`
	onBothDrivers(t, 400*time.Millisecond, "/record", func(t *testing.T, c *cdp, srv *filterServer) {
		c.click("#note")
		c.typeKeys("kept")
		c.click("input[type=search]")
		c.typeKeys("ab")
		time.Sleep(500 * time.Millisecond) // written, asked for
		c.typeKeys("cd")
		c.waitFor(`document.querySelector("#record").textContent === "1|abcd"`)
		c.expect("the box", `[`+box+`.value, `+box+`.selectionStart, document.activeElement === `+box+`, document.querySelector("#note").value, location.search].join(" ")`, "abcd 4 true kept ?q=abcd")
		if n := srv.count(); n < 2 || n > 3 {
			t.Errorf("%d pages asked for: %q", n, srv.asked)
		}
	})
}

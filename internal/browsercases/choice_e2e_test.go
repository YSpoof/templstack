//go:build e2e

package browsercases

import (
	"sync"
	"testing"
	"time"
)

const bodyNow = `[document.querySelector("#record").textContent, document.querySelector("#body").value, location.search].join(" ")`

// press presses the key named with real key events; text is what it types.
func (c *cdp) press(key string, code int, text string) {
	c.t.Helper()
	down := map[string]any{"type": "rawKeyDown", "key": key, "code": key, "windowsVirtualKeyCode": code}
	if text != "" {
		down["type"], down["text"] = "keyDown", text
	}
	c.call("Input.dispatchKeyEvent", down)
	c.call("Input.dispatchKeyEvent", map[string]any{"type": "keyUp", "key": key, "code": key, "windowsVirtualKeyCode": code})
	time.Sleep(60 * time.Millisecond)
}

// A snapshot seeded per record is the record's: Next shows the next one's
// body, which Save then writes, edited before or not; typed text keeps an
// edited one, and a timer's move is dropped for it.
func TestSnapshotOfEachRecord(t *testing.T) {
	for _, edited := range []bool{false, true} {
		t.Run(map[bool]string{false: "as rendered", true: "edited"}[edited], func(t *testing.T) {
			onBothDrivers(t, 0, "/record", func(t *testing.T, c *cdp, _ *filterServer) {
				takeStored()
				if edited {
					c.click("#body")
					c.typeKeys("x")
				}
				c.click("#next")
				c.waitFor(`document.querySelector("#record").textContent === "2|"`)
				c.expect("after Next", bodyNow, "2| body 2 ?id=2")
				c.click("#storeBody")
				time.Sleep(300 * time.Millisecond)
				if got := takeStored(); len(got) == 0 || got[len(got)-1] != "2 body 2" {
					t.Errorf("saved %q, want the body of record 2 last", got)
				}
			})
		})
	}
	t.Run("typed text", func(t *testing.T) {
		onBothDrivers(t, 0, "/record", func(t *testing.T, c *cdp, _ *filterServer) {
			c.evaluate(`document.querySelector("#body").select()`)
			c.typeKeys("mine")
			c.click("input[type=search]")
			c.typeKeys("ab")
			c.waitFor(`document.querySelector("#record").textContent === "1|ab"`)
			c.expect("the body", bodyNow, "1|ab mine ?q=ab")
		})
	})
	t.Run("a timer", func(t *testing.T) {
		onBothDrivers(t, 0, "/record?tick=", func(t *testing.T, c *cdp, _ *filterServer) {
			c.evaluate(`document.querySelector("#body").select()`)
			c.typeKeys("mine")
			before := c.evaluate(bodyNow)
			time.Sleep(2500 * time.Millisecond)
			if got := c.evaluate(bodyNow); got != before {
				t.Errorf("the record %s, want %s", got, before)
			}
		})
	})
}

// A record's number typed beside a draft: while its digits are typed the
// page, its key, a Save and an autosave stay with the record on screen; at
// Enter, or when the box is left, it is one move, asked as a link is.
func TestNumberOfARecordTyped(t *testing.T) {
	for _, tc := range []struct{ name, answer, shown, box string }{
		{"accepted", "true", "15|  ?guard=&auto=&id=15", "15"},
		{"declined", "false", "1| typed ?guard=&auto=", "1"},
	} {
		for _, end := range []string{"Enter", "Tab"} {
			t.Run(tc.name+" "+end, func(t *testing.T) {
				onBothDrivers(t, 0, "/record?guard=&auto=", func(t *testing.T, c *cdp, srv *filterServer) {
					c.answerGuards(tc.answer)
					c.click("#draft")
					c.typeKeys("typed")
					takeStored()
					c.click("#id")
					c.press("End", 35, "")
					c.typeKeys("5")
					time.Sleep(1500 * time.Millisecond)
					c.expect("while it is typed", recordNow, "1| typed ?guard=&auto=")
					c.expect("asked", `[asked, document.querySelector("#id").value, document.querySelector("#live").textContent].join(" ")`, "0 15 1")
					expectStored(t)
					if n := srv.count(); n != 0 {
						t.Errorf("%d pages asked for: %q", n, srv.asked)
					}
					if end == "Enter" {
						c.press("Enter", 13, "\r")
					} else {
						c.press("Tab", 9, "")
					}
					time.Sleep(700 * time.Millisecond)
					c.expect("after it", recordNow, tc.shown)
					c.expect("asked once", `[asked, document.querySelector("#id").value].join(" ")`, "1 "+tc.box)
					for _, saved := range takeStored() {
						if saved != "left 1 typed" {
							t.Errorf("saved %q", saved)
						}
					}
				})
			})
		}
	}
}

// Save clicked right after the digits: the box is left first, so the guard
// asks before anything is saved, and a declined move leaves Save its record.
func TestSaveAfterANumberTyped(t *testing.T) {
	onBothDrivers(t, 0, "/record?guard=", func(t *testing.T, c *cdp, _ *filterServer) {
		c.answerGuards("false")
		c.click("#draft")
		c.typeKeys("typed")
		takeStored()
		c.click("#id")
		c.press("End", 35, "")
		c.typeKeys("5")
		c.click("#store")
		time.Sleep(500 * time.Millisecond)
		expectStored(t, "1 typed")
		c.expect("the record", recordNow+` + asked`, "1| typed ?guard=1")
	})
}

// A date typed with real keys, whose change comes at the first digit of the
// year, moves once, when it is left: accepted, the page of the whole date;
// declined, nothing.
func TestDateOfARecordTyped(t *testing.T) {
	const now = `[document.querySelector("#dayShown").textContent, document.querySelector("#day").value, document.querySelector("#draft").value, location.search, asked].join(" ")`
	for _, tc := range []struct{ name, answer, want string }{
		{"accepted", "true", "2026-11-25 2026-11-25 typed ?guard=&day=2026-11-25 1"},
		{"declined", "false", "  typed ?guard= 1"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			onBothDrivers(t, 0, "/record?guard=", func(t *testing.T, c *cdp, srv *filterServer) {
				c.answerGuards(tc.answer)
				c.click("#draft")
				c.typeKeys("typed")
				c.evaluate(`globalThis.changes = 0; document.querySelector("#day").addEventListener("change", () => changes++); document.querySelector("#day").focus()`)
				c.typeKeys("11252026")
				time.Sleep(700 * time.Millisecond)
				c.expect("while it is typed", now+` + (changes > 1)`, " 2026-11-25 typed ?guard= 0true")
				if n := srv.count(); n != 0 {
					t.Errorf("%d pages asked for: %q", n, srv.asked)
				}
				c.click("#note")
				if tc.answer == "true" {
					// The move takes as long as the machine: waited for, and the
					// time after it shows that it moved once.
					c.waitFor(`location.search.includes("day=") && document.querySelector("#dayShown").textContent !== ""`)
				}
				time.Sleep(700 * time.Millisecond)
				c.expect("after it", now, tc.want)
			})
		})
	}
}

// A date half typed stays as it is while only the window loses the focus,
// whose focusout leaves the date the active element; one with a part deleted
// is no date: left, it moves nowhere and shows what is there.
func TestDateNotWhole(t *testing.T) {
	const now = `[document.querySelector("#dayShown").textContent, document.querySelector("#day").validity.badInput, location.search, asked].join(" ")`
	onBothDrivers(t, 0, "/record?guard=", func(t *testing.T, c *cdp, srv *filterServer) {
		c.answerGuards("true")
		c.click("#draft")
		c.typeKeys("typed")
		c.evaluate(`document.querySelector("#day").focus()`)
		c.typeKeys("11252")
		c.evaluate(`document.querySelector("#day").dispatchEvent(new FocusEvent("focusout", { bubbles: true }))`)
		time.Sleep(300 * time.Millisecond)
		c.expect("without the window's focus", now, " false ?guard= 0")
		c.typeKeys("026\b")
		c.click("#note")
		time.Sleep(700 * time.Millisecond)
		c.expect("a part deleted", now, " true ?guard= 0")
		if n := srv.count(); n != 0 {
			t.Errorf("%d pages asked for: %q", n, srv.asked)
		}
	})
}

// Go sets the text typed beside a draft, whose render is held back: it asks
// and renders it. A link followed right after digits typed in the number box
// goes where it says, and its on.Leave notes the draft with the record on
// screen.
func TestGoToTheTextTyped(t *testing.T) {
	onBothDrivers(t, 0, "/record?guard=", func(t *testing.T, c *cdp, _ *filterServer) {
		c.answerGuards("true")
		c.click("#draft")
		c.typeKeys("typed")
		c.click("input[type=search]")
		c.typeKeys("abc")
		time.Sleep(700 * time.Millisecond)
		c.expect("held back", recordNow, "1| typed ?guard=&q=abc")
		c.click("#go")
		c.waitFor(`document.querySelector("#record").textContent === "1|abc"`)
		c.expect("asked", `String(asked)`, "1")
		c.click("#id")
		c.press("End", 35, "")
		c.typeKeys("5")
		c.answerGuards("true")
		takeStored()
		c.click("#away")
		c.waitFor(`location.search === "?id=9"`)
		time.Sleep(300 * time.Millisecond)
		expectStored(t, "left 1 typed")
	})
}

// A fragment link followed while a move is on its way ends the move: the
// fragment's entry keeps its address, under both drivers.
func TestFragmentLinkDuringAMove(t *testing.T) {
	onBothDrivers(t, 800*time.Millisecond, "/record", func(t *testing.T, c *cdp, _ *filterServer) {
		c.evaluate(`{ const a = document.createElement("a"); a.href = "#note"; a.id = "fragment"; a.textContent = "to the note"; document.body.prepend(a); }`)
		c.click("#next")
		time.Sleep(200 * time.Millisecond)
		c.click("#fragment")
		time.Sleep(1500 * time.Millisecond)
		c.expect("the page", `[document.querySelector("#record").textContent, location.search + location.hash, document.documentElement.hasAttribute("data-templstack-pending")].join(" ")`, "1| #note false")
	})
}

// A click on a link with data-templstack-replace that a document listener of
// the page cancels, registered after the runtime, is not followed; one it
// leaves alone is, in the entry's place, under both drivers.
func TestReplacingLinkCancelledOnTheDocument(t *testing.T) {
	onBothDrivers(t, 0, "/record", func(t *testing.T, c *cdp, srv *filterServer) {
		c.evaluate(`{
			const a = document.createElement("a");
			Object.assign(a, { href: "/filter", id: "replacing", textContent: "to the filter" });
			a.setAttribute("data-templstack-replace", "");
			a.setAttribute("data-templstack-preload", "off");
			document.body.prepend(a);
			globalThis.e2eCancels = true;
			globalThis.e2eClicks = 0;
			globalThis.e2eEntries = history.length;
			document.addEventListener("click", (e) => { e2eClicks++; if (e2eCancels) e.preventDefault(); });
		}`)
		const now = `[e2eClicks, location.pathname, history.length - e2eEntries, document.documentElement.hasAttribute("data-templstack-pending")].join(" ")`
		c.click("#replacing")
		time.Sleep(500 * time.Millisecond)
		c.expect("cancelled", now, "1 /record 0 false")
		if n := srv.count(); n != 0 {
			t.Errorf("cancelled: %d pages asked for, want none", n)
		}
		c.evaluate(`e2eCancels = false`)
		c.click("#replacing")
		c.waitFor(`document.querySelector("#shown") !== null`)
		c.expect("left alone", now, "2 /filter 0 false")
		if n := srv.count(); n != 1 {
			t.Errorf("left alone: %d pages asked for, want 1", n)
		}
	})
}

// A document listener of the page that stops a link's click from propagating
// keeps it from the runtime's window listener, which starts the navigations
// the browser's own would give the wrong entry. Under the Navigation API a
// link with data-templstack-replace still replaces the entry, and a link to
// the entry a back reached, its page still on its way, adds one after it, both
// in place. Under the History driver the browser loads the document.
func TestReplacingLinkStoppedOnTheDocument(t *testing.T) {
	// now is the path, how far the history's length and the current entry's
	// index moved since note, and whether the document is the same.
	const add = `(href, replace) => {
		const a = document.createElement("a");
		Object.assign(a, { href, id: "stopped", textContent: "the link" });
		if (replace) a.setAttribute("data-templstack-replace", "");
		a.setAttribute("data-templstack-preload", "off");
		document.body.prepend(a);
	}`
	const note = `Object.assign(sessionStorage, { length0: history.length, index0: navigation.currentEntry.index })`
	const now = `[location.pathname, history.length - sessionStorage.length0, navigation.currentEntry.index - sessionStorage.index0, globalThis.e2eSame === true].join(" ")`
	const stop = `globalThis.e2eSame = true; document.addEventListener("click", (e) => e.stopPropagation());`
	expectOf := func(c *cdp, shown, api, history string) {
		c.t.Helper()
		// Under the History driver the new document's: the answer to a held
		// back may show the page in the old one before that is gone.
		c.waitFor(`document.querySelector("` + shown + `") !== null && (typeof NavigateEvent !== "undefined" || globalThis.e2eSame !== true)`)
		want := api
		if c.evaluate(`typeof NavigateEvent`) == quote("undefined") {
			want = history
		}
		c.expect("after the stopped click", now, want)
	}
	t.Run("replacing", func(t *testing.T) {
		onBothDrivers(t, 0, "/record", func(t *testing.T, c *cdp, _ *filterServer) {
			c.evaluate(`{ ` + stop + ` (` + add + `)("/filter", true); ` + note + `; }`)
			c.click("#stopped")
			expectOf(c, "#shown", "/filter 0 0 true", "/filter 1 1 false")
		})
	})
	t.Run("reached", func(t *testing.T) {
		onBothDrivers(t, 0, "/record", func(t *testing.T, c *cdp, srv *filterServer) {
			c.evaluate(`{ globalThis.e2eSame = true; (` + add + `)("/filter", false); }`)
			c.click("#stopped")
			c.waitFor(`document.querySelector("#shown") !== null`)
			// The server notes each page asked for in place under its lock
			// before it answers: none is answered until the click was made.
			// The page makes it: the driver's would return only once the
			// History driver's document load, which waits for the held
			// answer, is done.
			srv.mu.Lock()
			release := sync.OnceFunc(srv.mu.Unlock)
			defer release()
			c.evaluate(`{ ` + stop + ` (` + add + `)("/record", false); history.back(); }`)
			c.waitFor(`location.pathname === "/record"`)
			c.evaluate(`{ ` + note + `; document.querySelector("#stopped").click(); }`)
			release()
			expectOf(c, "#record", "/record 0 1 true", "/record 0 0 false")
		})
	})
}

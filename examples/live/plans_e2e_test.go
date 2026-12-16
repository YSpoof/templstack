//go:build e2e

package main

import (
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/yspoof/templstack/ui"
)

// hold makes the board's procedures wait just before they answer until
// release is called; held gets one value per call that waits.
func hold(t *testing.T) (held <-chan struct{}, release func()) {
	t.Helper()
	in := make(chan struct{}, 10)
	gate := make(chan struct{})
	answering = func() {
		in <- struct{}{}
		<-gate
	}
	release = sync.OnceFunc(func() { close(gate) })
	t.Cleanup(func() {
		release()
		answering = func() {}
	})
	return in, release
}

// waitHeld waits for a call to arrive at hold.
func waitHeld(t *testing.T, held <-chan struct{}) {
	t.Helper()
	select {
	case <-held:
	case <-time.After(10 * time.Second):
		t.Fatal("no call arrived within 10 s")
	}
}

// TestHandlerRunsToItsEndInTheBrowser drives /plans in headless Chrome: the
// board renders again while each handler waits for its call, and each
// handler still runs to its end (handler-runs-to-its-end). A refused plan
// shows its reason and checks the plan before again; "Saved" shows and
// hides a second later; a row removed during its call leaves a ref that
// does nothing. No console error, no CSP violation.
func TestHandlerRunsToItsEndInTheBrowser(t *testing.T) {
	knownTeam(t)
	srv := httptest.NewServer(Handler())
	t.Cleanup(srv.Close)
	browser := startChrome(t)
	page := browser.open(srv.URL+"/plans", true)
	page.waitFor(`document.documentElement.dataset.templstackLive === "open"`)
	page.evaluate(`(() => {
		window.errors = [];
		const report = console.error.bind(console);
		console.error = (...args) => { errors.push(args.map(String).join(" ")); report(...args); };
		window.violations = 0;
		document.addEventListener("securitypolicyviolation", () => violations++);
		window.renders = 0;
		document.addEventListener("templstack:shard", () => renders++);
	})()`)

	// A refused plan: the board renders again (another window's change)
	// while the call waits; the reason shows and basic is checked again.
	held, release := hold(t)
	page.click(".plan-team")
	waitHeld(t, held)
	ui.Invalidate(board)
	page.waitFor(`renders === 1`)
	release()
	page.waitFor(`document.querySelector(".problem").textContent === "The team plan needs an invoice address first."`)
	page.waitFor(`document.querySelector(".plan-basic").checked && !document.querySelector(".plan-team").checked`)

	// Save: the call's own invalidation renders the board before the
	// answer; "Saved" shows, then hides after a second.
	held, release = hold(t)
	page.click(".save")
	waitHeld(t, held)
	page.waitFor(`document.querySelector(".saves").textContent === "Saved 1 times"`)
	release()
	page.waitFor(`!document.querySelector(".saved").hidden`)
	shown := time.Now()
	page.waitFor(`document.querySelector(".saved").hidden`)
	if waited := time.Since(shown); waited < 500*time.Millisecond {
		t.Errorf("Saved hid after %v, before its second", waited)
	}

	// Save twice within the delay, the board rendered between: the second
	// Save restarts the timer of the kept button, as within one render.
	page.click(".save")
	page.waitFor(`!document.querySelector(".saved").hidden && document.querySelector(".saves").textContent === "Saved 2 times"`)
	time.Sleep(500 * time.Millisecond)
	again := time.Now()
	page.click(".save")
	page.waitFor(`document.querySelector(".saves").textContent === "Saved 3 times"`)
	page.waitFor(`document.querySelector(".saved").hidden`)
	if waited := time.Since(again); waited < 900*time.Millisecond {
		t.Errorf("Saved hid %v after the second Save: the first Save's timer was not replaced", waited)
	}

	// Remove bob: the row is gone before the answer; the handler clears
	// the problem, and its ref, whose button is gone, focuses nothing.
	held, release = hold(t)
	page.click(".remove-bob")
	waitHeld(t, held)
	page.waitFor(`document.querySelector(".remove-bob") === null`)
	release()
	page.waitFor(`document.querySelector(".problem").textContent === ""`)
	if got := page.evaluate(`document.activeElement === document.body`); got != "true" {
		t.Errorf("the focus is on %s", page.evaluate(`document.activeElement.outerHTML`))
	}

	if got := page.evaluate(`JSON.stringify({ errors, violations })`); got != `"{\"errors\":[],\"violations\":0}"` {
		t.Errorf("console errors and CSP violations: %s", got)
	}
}

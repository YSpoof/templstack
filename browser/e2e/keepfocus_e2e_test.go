//go:build e2e

package e2e_test

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"testing"
	"time"

	"github.com/yspoof/templstack/browser/e2e/uncaught"
	"github.com/yspoof/templstack/internal/chrometest"
	"github.com/yspoof/templstack/internal/testscale"
	"github.com/yspoof/templstack/ui/gen"
)

// cdp is a page of headless Chrome, attached over the DevTools Protocol
// (internal/chrometest). It is here for what --dump-dom cannot do: a Tab
// key press the browser trusts.
type cdp struct {
	t       *testing.T
	pipe    *chrometest.Pipe
	session string
	// network holds Chrome's requests once watchNetwork turned them on.
	network *networkLog
}

// call sends method with params in the page's session and returns its
// result. An error answer fails the test.
func (c *cdp) call(method string, params map[string]any) jsontext.Value {
	c.t.Helper()
	return c.pipe.Call(c.t, c.session, method, params)
}

// ask is call that returns the message of an error answer instead of
// failing the test.
func (c *cdp) ask(method string, params map[string]any) (result jsontext.Value, refused string) {
	c.t.Helper()
	result, err := c.pipe.Ask(c.session, method, params)
	var message chrometest.Refused
	switch {
	case errors.As(err, &message):
		return nil, string(message)
	case err != nil:
		c.t.Fatalf("%s: %v", method, err)
	}
	return result, ""
}

// evaluate runs expression in the page, awaiting a promise, and returns its
// value as text.
func (c *cdp) evaluate(expression string) string {
	c.t.Helper()
	return c.pipe.Evaluate(c.t, c.session, expression)
}

// openPage loads url in headless Chrome, attached over the DevTools
// Protocol, and waits for the runtime to start; stop ends Chrome, as the
// test's end does at the latest, or a minute.
func openPage(t *testing.T, url string) (c *cdp, stop func()) {
	return openPageFor(t, url, time.Minute)
}

// openPageFor is openPage with Chrome ended after limit.
func openPageFor(t *testing.T, url string, limit time.Duration) (c *cdp, stop func()) {
	c, stop = loadPage(t, url, limit)
	// The runtime is ready after its dynamic imports load, the same limit as
	// the drivers' e2eReady, polled from here in real time: the page may
	// still be about:blank. A timeout reports both sides of every request
	// (notReady).
	wait := testscale.Limit(20 * time.Second)
	for start := time.Now(); !c.ready(); {
		if time.Since(start) > wait {
			t.Fatalf("the runtime was not ready after %v: %s", wait, c.notReady())
		}
		time.Sleep(25 * time.Millisecond)
	}
	return c, stop
}

// replaced is Chrome's answer to an evaluation whose document was replaced
// while it ran: a page that reloads itself (recover.js) does that.
const replaced = "Inspected target navigated or closed"

// ready reports whether the runtime of the document on screen has started.
// A document replaced under the question is not ready: the next question
// asks its successor.
func (c *cdp) ready() bool {
	c.t.Helper()
	var result struct {
		Result struct {
			Value bool `json:"value"`
		} `json:"result"`
	}
	raw, refused := c.ask("Runtime.evaluate", map[string]any{"expression": `document.documentElement?.dataset.templstack === "ready"`, "returnByValue": true})
	switch {
	case refused == replaced:
		return false
	case refused != "":
		c.t.Fatalf("Runtime.evaluate: %s", refused)
	}
	if err := json.Unmarshal(raw, &result); err != nil {
		c.t.Fatalf("the runtime's state: %v", err)
	}
	return result.Result.Value
}

// loadPage starts headless Chrome, ended after limit, attached over the
// DevTools Protocol, and has it load url, without waiting for the runtime.
// Before stop ends Chrome it fails the test for an uncaught error of any of
// the page's documents that the test does not expect (uncaught.Expect).
func loadPage(t *testing.T, url string, limit time.Duration, flags ...string) (c *cdp, stop func()) {
	pipe, end := chrometest.Start(t, limit, chromeLog(t), append(flags, "--enable-logging=stderr", "--v=0")...)
	c = &cdp{t: t, pipe: pipe, session: pipe.Page(t)}
	stopped := false
	stop = func() {
		t.Helper()
		if stopped {
			return
		}
		stopped = true
		defer end()
		uncaught.CheckPage(t, c.pipe, c.session)
	}
	t.Cleanup(stop)
	c.watchNetwork()
	uncaught.Record(t, c.pipe, c.session)
	c.call("Page.navigate", map[string]any{"url": url})
	return c, stop
}

// tabFrom loads url in headless Chrome, focuses the field in the kept panel,
// follows the link to page two in place, presses Tab, and returns where
// focus went: the element's id, and whether it is inside the panel.
func tabFrom(t *testing.T, url string) string {
	c, stop := openPage(t, url)
	defer stop()
	shown := c.evaluate(`(async () => {
  document.querySelector("#note").focus();
  const shown = Promise.withResolvers();
  document.addEventListener("templstack:navigate", shown.resolve, { once: true });
  document.querySelector("#toTwo").click();
  await shown.promise;
  await (() => { const { promise, resolve } = Promise.withResolvers(); setTimeout(resolve, 300); return promise; })();
  return document.activeElement === document.body;
})()`)
	if shown != "true" {
		t.Fatalf("after the navigation focus is not on the body: %s", shown)
	}
	for _, kind := range []string{"keyDown", "keyUp"} {
		c.call("Input.dispatchKeyEvent", map[string]any{"type": kind, "key": "Tab", "code": "Tab", "windowsVirtualKeyCode": 9, "nativeVirtualKeyCode": 9})
	}
	return c.evaluate(`(() => {
  const at = document.activeElement;
  return (at.id || at.localName) + (document.querySelector("#panel").contains(at) ? " in the panel" : "");
})()`)
}

// TestTabAfterKeptFocusInTheBrowser: focus was in the kept panel when a link
// was followed in place; the next Tab starts from the same place under both
// drivers (review finding 6 of add-keep-navigation).
func TestTabAfterKeptFocusInTheBrowser(t *testing.T) {
	gen.RegisterScript(keepnavKey, keepnavExpressions)
	srv := loggedServer(t, keepnavServer())
	defer srv.Close()
	seen := map[string]string{}
	for _, mode := range keepnavTabModes {
		seen[mode] = tabFrom(t, srv.URL+"/keep/"+mode+"/one")
	}
	t.Logf("the first Tab after the navigation reached: %v", seen)
	if seen["apiTab"] != seen["historyTab"] {
		t.Errorf("the drivers differ: %v", seen)
	}
}

//go:build e2e

package browsercases

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"strings"
	"testing"
	"time"

	"github.com/yspoof/templstack/internal/chrometest"
	"github.com/yspoof/templstack/internal/testscale"
)

// What the browser cases ask of the page through the DevTools Protocol.

// noErrors fails the test on an error the page reported.
func (c *cdp) noErrors() {
	c.t.Helper()
	if got := c.evaluate(`globalThis.e2eErrors.join(" | ")`); got != `""` {
		c.t.Errorf("the page reported: %s", got)
	}
}

// errorRecorder runs first in every document the page loads: it records
// what the page threw and the rejections nothing handled.
const errorRecorder = `globalThis.e2eErrors = [];
addEventListener("error", (e) => e2eErrors.push(String(e.message)));
addEventListener("unhandledrejection", (e) => e2eErrors.push("unhandled rejection: " + String(e.reason)));`

// noErrorsAtTheEnd fails a test that passed so far when the document it
// ends on recorded an error: every test checks, also one that never calls
// noErrors. A page that cannot be asked (a document under way) is left.
func (c *cdp) noErrorsAtTheEnd(t *testing.T) {
	if t.Failed() {
		return
	}
	raw, err := c.pipe.Ask(c.session, "Runtime.evaluate", map[string]any{"expression": `(globalThis.e2eErrors ?? []).join(" | ")`, "returnByValue": true})
	var result struct {
		Result struct {
			Value string `json:"value"`
		} `json:"result"`
	}
	if err == nil && json.Unmarshal(raw, &result) == nil && result.Result.Value != "" {
		t.Errorf("the page reported: %s", result.Result.Value)
	}
}

// cdp is a page of headless Chrome, attached over the DevTools Protocol
// (internal/chrometest).
type cdp struct {
	t       *testing.T
	pipe    *chrometest.Pipe
	session string
}

// call sends method with params in the page's session and returns its
// result.
func (c *cdp) call(method string, params map[string]any) jsontext.Value {
	c.t.Helper()
	return c.pipe.Call(c.t, c.session, method, params)
}

// try is call, with the protocol's error returned: an evaluation while a
// document loads may find no context.
func (c *cdp) try(method string, params map[string]any) (jsontext.Value, error) {
	return c.pipe.Ask(c.session, method, params)
}

// evaluate runs expression in the page, awaiting a promise, and returns its
// value as JSON text.
func (c *cdp) evaluate(expression string) string {
	c.t.Helper()
	return c.pipe.Evaluate(c.t, c.session, expression)
}

// waitFor waits up to limit, which testscale lengthens, for condition, an
// expression, to be true, through the load of another document, polling by
// elapsed time.
func (c *cdp) waitFor(condition string, limit ...time.Duration) {
	c.t.Helper()
	wait := 10 * time.Second
	if len(limit) > 0 {
		wait = limit[0]
	}
	wait = testscale.Limit(wait)
	check := `(() => { try { return Boolean(` + condition + `); } catch { return false; } })()`
	for start := time.Now(); ; {
		result, err := c.try("Runtime.evaluate", map[string]any{"expression": check, "returnByValue": true})
		if err == nil && strings.Contains(string(result), `"value":true`) {
			return
		}
		if time.Since(start) > wait {
			c.t.Fatalf("waited %s for %s (%v)", wait, condition, err)
		}
		time.Sleep(25 * time.Millisecond)
	}
}

// waitReady waits for the runtime as the drivers' e2eReady of package
// browser does (browser/e2e/navigate_e2e_test.go), which this package cannot
// reach: up to 20 seconds (testscale) by elapsed time, for <html
// data-templstack="ready">, which the runtime sets after its dynamic
// imports load; on timeout it reports the scripts the page loaded, each
// with its status when that is not 200: 0 for a network error (a module
// whose body broke off has no entry at all).
func (c *cdp) waitReady() {
	c.t.Helper()
	limit := testscale.Limit(20 * time.Second)
	for start := time.Now(); c.evaluate(`document.documentElement?.dataset.templstack === "ready"`) != "true"; {
		if time.Since(start) > limit {
			scripts := c.evaluate(`performance.getEntriesByType("resource").filter((e) => new URL(e.name).pathname.endsWith(".js")).map((e) => new URL(e.name).pathname + (e.responseStatus === 200 ? "" : "(" + e.responseStatus + ")")).join(" ")`)
			c.t.Fatalf("the runtime was not ready after %v; scripts loaded: %s", limit, scripts)
		}
		time.Sleep(25 * time.Millisecond)
	}
}

// click clicks the center of the element of selector, as a mouse does.
func (c *cdp) click(selector string) {
	c.t.Helper()
	var box struct{ X, Y float64 }
	if err := json.Unmarshal([]byte(c.evaluate(`(() => { const r = document.querySelector(`+quote(selector)+`).getBoundingClientRect(); return { X: r.x + r.width / 2, Y: r.y + r.height / 2 }; })()`)), &box); err != nil {
		c.t.Fatal(err)
	}
	for _, kind := range []string{"mousePressed", "mouseReleased"} {
		c.call("Input.dispatchMouseEvent", map[string]any{"type": kind, "x": box.X, "y": box.Y, "button": "left", "clickCount": 1})
	}
}

func quote(s string) string {
	data, _ := json.Marshal(s)
	return string(data)
}

// openPageWith loads url in headless Chrome, muted, attached over the
// DevTools Protocol, with before run first in every document, and waits for
// the runtime's start. Chrome stops at the test's end, which fails when the
// page's last document recorded an error (noErrorsAtTheEnd).
func openPageWith(t *testing.T, url, before string) *cdp {
	t.Helper()
	pipe, _ := chrometest.Start(t, 120*time.Second, nil, "--window-size=1000,1400")
	c := &cdp{t: t, pipe: pipe, session: pipe.Page(t)}
	c.call("Page.enable", map[string]any{})
	c.call("Page.addScriptToEvaluateOnNewDocument", map[string]any{"source": errorRecorder})
	// Before Chrome stops (chrometest.Start's cleanup runs after this one).
	t.Cleanup(func() { c.noErrorsAtTheEnd(t) })
	if before != "" {
		c.call("Page.addScriptToEvaluateOnNewDocument", map[string]any{"source": before})
	}
	c.call("Page.navigate", map[string]any{"url": url})
	c.waitReady()
	return c
}

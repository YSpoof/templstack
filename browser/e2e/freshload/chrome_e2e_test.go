//go:build e2e

package freshload

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"strconv"
	"testing"
	"time"

	"github.com/yspoof/templstack/browser/e2e/uncaught"
	"github.com/yspoof/templstack/internal/chrometest"
	"github.com/yspoof/templstack/internal/testscale"
)

// browser is headless Chrome driven over the DevTools Protocol
// (internal/chrometest). Tabs share the pipe, each with a session of its
// own.
type browser struct{ *chrometest.Pipe }

// startBrowser starts headless Chrome; it ends when the test does, or
// after limit.
func startBrowser(t *testing.T, limit time.Duration) *browser {
	pipe, _ := chrometest.Start(t, limit, nil, "--window-size=800,600")
	return &browser{pipe}
}

// isolated returns a new browser context: its tabs share no cookie or
// storage with the others.
func (b *browser) isolated(t *testing.T) string {
	t.Helper()
	var made struct {
		BrowserContextID string `json:"browserContextId"`
	}
	if err := json.Unmarshal(b.Call(t, "", "Target.createBrowserContext", map[string]any{}), &made); err != nil {
		t.Fatal(err)
	}
	return made.BrowserContextID
}

// tab is a page of the browser, attached.
type tab struct {
	b       *browser
	target  string
	session string
}

// open makes a blank tab in browserContext ("" for the default one) whose
// every document runs script first, in a window of its own: headless
// Chrome runs a tab behind another of its window at a few frames a second.
func (b *browser) open(t *testing.T, browserContext, script string) *tab {
	t.Helper()
	params := map[string]any{"url": "about:blank", "newWindow": true}
	if browserContext != "" {
		params["browserContextId"] = browserContext
	}
	var made struct {
		TargetID string `json:"targetId"`
	}
	json.Unmarshal(b.Call(t, "", "Target.createTarget", params), &made)
	var attached struct {
		SessionID string `json:"sessionId"`
	}
	json.Unmarshal(b.Call(t, "", "Target.attachToTarget", map[string]any{"targetId": made.TargetID, "flatten": true}), &attached)
	if attached.SessionID == "" {
		t.Fatal("no session for the new tab")
	}
	c := &tab{b: b, target: made.TargetID, session: attached.SessionID}
	uncaught.Record(t, b.Pipe, c.session)
	b.Call(t, c.session, "Page.addScriptToEvaluateOnNewDocument", map[string]any{"source": script})
	return c
}

// close closes the tab, after it fails the test for an uncaught error of any
// of the tab's documents (package uncaught).
func (c *tab) close(t *testing.T) {
	t.Helper()
	uncaught.CheckPage(t, c.b.Pipe, c.session)
	c.b.Call(t, "", "Target.closeTarget", map[string]any{"targetId": c.target})
}

// evaluate runs expression in the page, awaiting a promise, and decodes
// its value into v; an exception is returned as an error.
func (c *tab) evaluate(t *testing.T, expression string, v any) error {
	t.Helper()
	var result struct {
		Result struct {
			Value jsontext.Value `json:"value"`
		} `json:"result"`
		ExceptionDetails *struct {
			Text      string `json:"text"`
			Exception struct {
				Description string `json:"description"`
			} `json:"exception"`
		} `json:"exceptionDetails"`
	}
	raw := c.b.Call(t, c.session, "Runtime.evaluate", map[string]any{"expression": expression, "awaitPromise": true, "returnByValue": true})
	if err := json.Unmarshal(raw, &result); err != nil {
		return err
	}
	if e := result.ExceptionDetails; e != nil {
		return fmt.Errorf("%s %s", e.Text, e.Exception.Description)
	}
	if v == nil || len(result.Result.Value) == 0 {
		return nil
	}
	return json.Unmarshal(result.Result.Value, v)
}

// load loads base+address in the tab and waits until the runtime is ready
// on that address, 20 seconds (testscale) at most.
func (c *tab) load(t *testing.T, base, address string) {
	t.Helper()
	c.b.Call(t, c.session, "Page.navigate", map[string]any{"url": base + address})
	ready := `document.documentElement?.dataset.templstack === "ready" && location.pathname + location.search === ` + strconv.Quote(address)
	limit := testscale.Limit(20 * time.Second)
	for start := time.Now(); ; time.Sleep(25 * time.Millisecond) {
		var done bool
		if err := c.evaluate(t, ready, &done); err == nil && done {
			return
		}
		if time.Since(start) > limit {
			var where any
			c.evaluate(t, `[location.href, document.readyState, document.documentElement?.dataset.templstack]`, &where)
			t.Fatalf("%s: the runtime was not ready after %v: %v", address, limit, where)
		}
	}
}

// views is a promise of the runtime's view navigation (browser/
// navigateView.js viewsOf), from the module the runtime loaded.
const views = `import(new URL("navigateView.js", document.querySelector('script[type="module"][src$="/runtime.js"]').src)).then((m) => m.viewsOf(document))`

// waitViews waits for the runtime's view navigation, which the runtime is
// ready before: until then a hover or a click asks for the page, not for its
// view. It then waits for the view modules of the paths named to settle
// (loadModule), which a click needs to render in the browser.
func (c *tab) waitViews(t *testing.T, paths ...string) {
	t.Helper()
	named, err := json.Marshal(paths)
	if err != nil {
		t.Fatal(err)
	}
	expression := views + `.then((v) => Promise.all(` + string(named) + `.map((path) => v.loadModule(new URL(path, location.href))))).then(() => true)`
	if err := c.evaluate(t, expression, nil); err != nil {
		t.Fatal(err)
	}
}

//go:build e2e

package freshload

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"sync"
	"testing"
	"time"
)

// browser is headless Chrome driven over the DevTools Protocol through
// --remote-debugging-pipe, as browser/e2e/gatenav's: JSON messages, each
// ended by a NUL byte, written to Chrome's file descriptor 3 and read from
// its descriptor 4. Tabs share the pipe, each with a session of its own.
type browser struct {
	in   *os.File
	out  *bufio.Reader
	next int
}

// chrome returns the browser to run; CHROME names it when it is not in PATH.
func chrome(t *testing.T) string {
	t.Helper()
	for _, name := range []string{os.Getenv("CHROME"), "google-chrome-stable", "google-chrome", "chromium", "chromium-browser"} {
		if path, err := exec.LookPath(name); name != "" && err == nil {
			return path
		}
	}
	t.Fatal("the end-to-end test needs Google Chrome or Chromium; set CHROME to its path")
	return ""
}

// startBrowser starts headless Chrome with a profile inside the
// repository; it ends when the test does, or after limit.
func startBrowser(t *testing.T, limit time.Duration) *browser {
	profile, err := os.MkdirTemp("../../testdata", "tmp")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(profile) })
	toChrome, in, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	out, fromChrome, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), limit)
	t.Cleanup(cancel)
	command := exec.CommandContext(ctx, chrome(t),
		"--headless=new", "--disable-gpu", "--no-first-run", "--disable-extensions", "--mute-audio",
		"--disable-dev-shm-usage", "--no-sandbox", "--user-data-dir="+profile, "--window-size=800,600",
		"--remote-debugging-pipe", "about:blank")
	command.ExtraFiles = []*os.File{toChrome, fromChrome} // descriptors 3 and 4
	if err := command.Start(); err != nil {
		t.Fatal(err)
	}
	toChrome.Close()
	fromChrome.Close()
	t.Cleanup(sync.OnceFunc(func() {
		in.Close() // Chrome exits when its pipe closes
		command.Wait()
	}))
	return &browser{in: in, out: bufio.NewReader(out)}
}

// call sends method with params, in session when it is not empty, and
// returns its result; events and other answers are skipped.
func (b *browser) call(t *testing.T, session, method string, params map[string]any) jsontext.Value {
	t.Helper()
	b.next++
	message := map[string]any{"id": b.next, "method": method, "params": params}
	if session != "" {
		message["sessionId"] = session
	}
	data, err := json.Marshal(message)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := b.in.Write(append(data, 0)); err != nil {
		t.Fatalf("%s: %v", method, err)
	}
	for {
		line, err := b.out.ReadBytes(0)
		if err != nil {
			t.Fatalf("%s: %v", method, err)
		}
		var answer struct {
			ID     int            `json:"id"`
			Result jsontext.Value `json:"result"`
			Error  *struct {
				Message string `json:"message"`
			} `json:"error"`
		}
		if err := json.Unmarshal(bytes.TrimSuffix(line, []byte{0}), &answer); err != nil {
			t.Fatalf("%s: %v", method, err)
		}
		if answer.ID != b.next {
			continue
		}
		if answer.Error != nil {
			t.Fatalf("%s: %s", method, answer.Error.Message)
		}
		return answer.Result
	}
}

// isolated returns a new browser context: its tabs share no cookie or
// storage with the others.
func (b *browser) isolated(t *testing.T) string {
	t.Helper()
	var made struct {
		BrowserContextID string `json:"browserContextId"`
	}
	if err := json.Unmarshal(b.call(t, "", "Target.createBrowserContext", map[string]any{}), &made); err != nil {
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
	json.Unmarshal(b.call(t, "", "Target.createTarget", params), &made)
	var attached struct {
		SessionID string `json:"sessionId"`
	}
	json.Unmarshal(b.call(t, "", "Target.attachToTarget", map[string]any{"targetId": made.TargetID, "flatten": true}), &attached)
	if attached.SessionID == "" {
		t.Fatal("no session for the new tab")
	}
	c := &tab{b: b, target: made.TargetID, session: attached.SessionID}
	b.call(t, c.session, "Page.enable", map[string]any{})
	b.call(t, c.session, "Page.addScriptToEvaluateOnNewDocument", map[string]any{"source": script})
	return c
}

// close closes the tab.
func (c *tab) close(t *testing.T) {
	t.Helper()
	c.b.call(t, "", "Target.closeTarget", map[string]any{"targetId": c.target})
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
	raw := c.b.call(t, c.session, "Runtime.evaluate", map[string]any{"expression": expression, "awaitPromise": true, "returnByValue": true})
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
// on that address, 20 seconds at most.
func (c *tab) load(t *testing.T, base, address string) {
	t.Helper()
	c.b.call(t, c.session, "Page.navigate", map[string]any{"url": base + address})
	ready := `document.documentElement?.dataset.templstack === "ready" && location.pathname + location.search === ` + strconv.Quote(address)
	for start := time.Now(); ; time.Sleep(25 * time.Millisecond) {
		var done bool
		if err := c.evaluate(t, ready, &done); err == nil && done {
			return
		}
		if time.Since(start) > 20*time.Second {
			var where any
			c.evaluate(t, `[location.href, document.readyState, document.documentElement?.dataset.templstack]`, &where)
			t.Fatalf("%s: the runtime was not ready after 20 seconds: %v", address, where)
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

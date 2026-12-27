//go:build e2e

package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

// cdp is a small client of the Chrome DevTools Protocol over
// --remote-debugging-pipe, as browser/e2e/keepfocus_e2e_test.go: JSON messages,
// each ended by a NUL byte, written to Chrome's descriptor 3 and read from
// its descriptor 4.
type cdp struct {
	t       *testing.T
	in      *os.File
	out     *bufio.Reader
	next    int
	session string
}

// call sends method with params in the attached session and returns its
// result; events and other answers are skipped.
func (c *cdp) call(method string, params map[string]any) jsontext.Value {
	c.t.Helper()
	result, err := c.try(method, params)
	if err != nil {
		c.t.Fatalf("%s: %v", method, err)
	}
	return result
}

// try is call, with the protocol's error returned: an evaluation while a
// document loads may find no context.
func (c *cdp) try(method string, params map[string]any) (jsontext.Value, error) {
	c.next++
	message := map[string]any{"id": c.next, "method": method, "params": params}
	if c.session != "" {
		message["sessionId"] = c.session
	}
	data, err := json.Marshal(message)
	if err != nil {
		return nil, err
	}
	if _, err := c.in.Write(append(data, 0)); err != nil {
		return nil, err
	}
	for {
		line, err := c.out.ReadBytes(0)
		if err != nil {
			return nil, err
		}
		var answer struct {
			ID     int            `json:"id"`
			Result jsontext.Value `json:"result"`
			Error  *struct {
				Message string `json:"message"`
			} `json:"error"`
		}
		if err := json.Unmarshal(bytes.TrimSuffix(line, []byte{0}), &answer); err != nil {
			return nil, err
		}
		if answer.ID != c.next {
			continue
		}
		if answer.Error != nil {
			return nil, errors.New(answer.Error.Message)
		}
		return answer.Result, nil
	}
}

// evaluate runs expression in the page, awaiting a promise, and returns its
// value as JSON text.
func (c *cdp) evaluate(expression string) string {
	c.t.Helper()
	var result struct {
		Result struct {
			Value any `json:"value"`
		} `json:"result"`
		ExceptionDetails any `json:"exceptionDetails"`
	}
	raw := c.call("Runtime.evaluate", map[string]any{"expression": expression, "awaitPromise": true, "returnByValue": true})
	if err := json.Unmarshal(raw, &result); err != nil || result.ExceptionDetails != nil {
		c.t.Fatalf("evaluate %s: %v %v", expression, err, result.ExceptionDetails)
	}
	text, _ := json.Marshal(result.Result.Value)
	return string(text)
}

// waitFor waits up to limit for condition, an expression, to be true,
// through the load of another document, polling by elapsed time.
func (c *cdp) waitFor(condition string, limit ...time.Duration) {
	c.t.Helper()
	wait := 10 * time.Second
	if len(limit) > 0 {
		wait = limit[0]
	}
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
// reach: up to 20 seconds by elapsed time, for <html
// data-templstack="ready">, which the runtime sets after its dynamic
// imports load; on timeout it reports the scripts the page loaded, each
// with its status when that is not 200: 0 for a network error (a module
// whose body broke off has no entry at all).
func (c *cdp) waitReady() {
	c.t.Helper()
	for start := time.Now(); c.evaluate(`document.documentElement?.dataset.templstack === "ready"`) != "true"; {
		if time.Since(start) > 20*time.Second {
			scripts := c.evaluate(`performance.getEntriesByType("resource").filter((e) => new URL(e.name).pathname.endsWith(".js")).map((e) => new URL(e.name).pathname + (e.responseStatus === 200 ? "" : "(" + e.responseStatus + ")")).join(" ")`)
			c.t.Fatalf("the runtime was not ready after 20 seconds; scripts loaded: %s", scripts)
		}
		time.Sleep(25 * time.Millisecond)
	}
}

// sleep waits d in the page's time, so nothing else of the test runs.
func (c *cdp) sleep(d time.Duration) {
	c.t.Helper()
	c.evaluate(`(() => { const { promise, resolve } = Promise.withResolvers(); setTimeout(resolve, ` + strconv.Itoa(int(d.Milliseconds())) + `); return promise; })()`)
}

// focus focuses the element of selector.
func (c *cdp) focus(selector string) {
	c.t.Helper()
	c.evaluate(`document.querySelector(` + quote(selector) + `).focus()`)
}

// typeInto replaces the text of the field of selector with text, typed.
func (c *cdp) typeInto(selector, text string) {
	c.t.Helper()
	c.evaluate(`(() => { const el = document.querySelector(` + quote(selector) + `); el.focus(); el.value = ""; })()`)
	c.call("Input.insertText", map[string]any{"text": text})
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

// press presses and releases key, with modifiers (8 for Shift).
func (c *cdp) press(key, text string, code int, modifiers ...int) {
	c.t.Helper()
	mods := 0
	for _, m := range modifiers {
		mods |= m
	}
	for _, kind := range []string{"keyDown", "keyUp"} {
		event := map[string]any{"type": kind, "key": key, "code": key, "windowsVirtualKeyCode": code, "nativeVirtualKeyCode": code, "modifiers": mods}
		if kind == "keyDown" && text != "" {
			event["text"] = text
		}
		c.call("Input.dispatchKeyEvent", event)
	}
}

func quote(s string) string {
	data, _ := json.Marshal(s)
	return string(data)
}

// openPage loads url in headless Chrome, muted, attached over the DevTools
// Protocol, with JavaScript on or off, and waits for the page: the
// runtime's start with JavaScript, the load without. Chrome stops at the
// test's end.
func openPage(t *testing.T, url string, javascript bool) *cdp {
	t.Helper()
	browser := ""
	for _, name := range []string{os.Getenv("CHROME"), "google-chrome-stable", "google-chrome", "chromium", "chromium-browser"} {
		if path, err := exec.LookPath(name); name != "" && err == nil {
			browser = path
			break
		}
	}
	if browser == "" {
		t.Fatal("this test needs Google Chrome or Chromium; set CHROME to its path")
	}
	if err := os.MkdirAll(".templstack", 0o755); err != nil {
		t.Fatal(err)
	}
	profile, err := os.MkdirTemp(".templstack", "chrome")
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
	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	t.Cleanup(cancel)
	command := exec.CommandContext(ctx, browser,
		"--headless=new", "--disable-gpu", "--no-first-run", "--disable-extensions", "--mute-audio",
		"--disable-dev-shm-usage", "--no-sandbox", "--window-size=1000,1400", "--user-data-dir="+profile,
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
	c := &cdp{t: t, in: in, out: bufio.NewReader(out)}
	var targets struct {
		TargetInfos []struct {
			TargetID string `json:"targetId"`
			Type     string `json:"type"`
		} `json:"targetInfos"`
	}
	if err := json.Unmarshal(c.call("Target.getTargets", map[string]any{}), &targets); err != nil {
		t.Fatal(err)
	}
	for _, target := range targets.TargetInfos {
		if target.Type == "page" {
			var attached struct {
				SessionID string `json:"sessionId"`
			}
			json.Unmarshal(c.call("Target.attachToTarget", map[string]any{"targetId": target.TargetID, "flatten": true}), &attached)
			c.session = attached.SessionID
			break
		}
	}
	if c.session == "" {
		t.Fatal("no page to attach to")
	}
	c.call("Page.enable", map[string]any{})
	// The page's errors, in every document the page loads.
	c.call("Page.addScriptToEvaluateOnNewDocument", map[string]any{"source": `globalThis.e2eErrors = []; addEventListener("error", (e) => e2eErrors.push(String(e.message)));`})
	if !javascript {
		c.call("Emulation.setScriptExecutionDisabled", map[string]any{"value": true})
	}
	c.call("Page.navigate", map[string]any{"url": url})
	if javascript {
		c.waitReady()
	} else {
		c.waitFor(`document.readyState === "complete" && document.querySelector("tr") !== null`, 20*time.Second)
	}
	return c
}

//go:build e2e

package e2e_test

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"os"
	"os/exec"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/yspoof/templstack/ui/gen"
)

// cdp is a small client of the Chrome DevTools Protocol over
// --remote-debugging-pipe: JSON messages, each ended by a NUL byte, written
// to Chrome's file descriptor 3 and read from its descriptor 4. It is here
// for what --dump-dom cannot do: a Tab key press the browser trusts.
type cdp struct {
	t       *testing.T
	in      *os.File
	out     *bufio.Reader
	next    int
	session string
	// network holds Chrome's requests once watchNetwork turned them on.
	network *networkLog
}

// call sends method with params, in the attached session when there is one,
// and returns its result; other answers are skipped, and so are events but
// the Network events watchNetwork asked for. An error answer fails the test.
func (c *cdp) call(method string, params map[string]any) jsontext.Value {
	c.t.Helper()
	result, refused := c.ask(method, params)
	if refused != "" {
		c.t.Fatalf("%s: %s", method, refused)
	}
	return result
}

// ask is call that returns the message of an error answer instead of
// failing the test.
func (c *cdp) ask(method string, params map[string]any) (result jsontext.Value, refused string) {
	c.t.Helper()
	c.next++
	message := map[string]any{"id": c.next, "method": method, "params": params}
	if c.session != "" {
		message["sessionId"] = c.session
	}
	data, err := json.Marshal(message)
	if err != nil {
		c.t.Fatal(err)
	}
	if _, err := c.in.Write(append(data, 0)); err != nil {
		c.t.Fatalf("%s: %v", method, err)
	}
	for {
		line, err := c.out.ReadBytes(0)
		if err != nil {
			c.t.Fatalf("%s: %v", method, err)
		}
		var answer struct {
			ID     int            `json:"id"`
			Result jsontext.Value `json:"result"`
			Error  *struct {
				Message string `json:"message"`
			} `json:"error"`
			Method string         `json:"method"`
			Params jsontext.Value `json:"params"`
		}
		if err := json.Unmarshal(bytes.TrimSuffix(line, []byte{0}), &answer); err != nil {
			c.t.Fatalf("%s: %v", method, err)
		}
		if c.network != nil && strings.HasPrefix(answer.Method, "Network.") {
			c.network.note(answer.Method, answer.Params)
		}
		if answer.ID != c.next {
			continue
		}
		if answer.Error != nil {
			return nil, answer.Error.Message
		}
		return answer.Result, ""
	}
}

// evaluate runs expression in the page, awaiting a promise, and returns its
// value as text.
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
	for start := time.Now(); !c.ready(); {
		if time.Since(start) > 20*time.Second {
			t.Fatalf("the runtime was not ready after 20 seconds: %s", c.notReady())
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
func loadPage(t *testing.T, url string, limit time.Duration) (c *cdp, stop func()) {
	profile, err := os.MkdirTemp("../testdata", "tmp")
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
		"--disable-dev-shm-usage", "--no-sandbox", "--user-data-dir="+profile,
		"--enable-logging=stderr", "--v=0", "--remote-debugging-pipe", "about:blank")
	command.ExtraFiles = []*os.File{toChrome, fromChrome} // descriptors 3 and 4
	command.Stderr = chromeLog(t)
	if err := command.Start(); err != nil {
		t.Fatal(err)
	}
	toChrome.Close()
	fromChrome.Close()
	stop = sync.OnceFunc(func() {
		in.Close() // Chrome exits when its pipe closes
		command.Wait()
	})
	t.Cleanup(stop)
	c = &cdp{t: t, in: in, out: bufio.NewReader(out)}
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
	c.watchNetwork()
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

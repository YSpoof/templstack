//go:build e2e

package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// counts are the requests the server saw after a page's load, by kind.
type counts struct {
	pages, resources, calls, other atomic.Int64
}

// String writes the counts as pages/resources/calls/other.
func (n *counts) String() string {
	return strconv.FormatInt(n.pages.Load(), 10) + "/" + strconv.FormatInt(n.resources.Load(), 10) + "/" +
		strconv.FormatInt(n.calls.Load(), 10) + "/" + strconv.FormatInt(n.other.Load(), 10)
}

// newServer starts the example with its store as the program starts, and
// counts the requests that are not the framework's files: page loads,
// resource requests, procedure calls and anything else (a shard request).
func newServer(t *testing.T) (*httptest.Server, *counts) {
	t.Helper()
	reset()
	n := &counts{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasPrefix(r.URL.Path, "/_templstack/resource/"):
			n.resources.Add(1)
		case strings.HasPrefix(r.URL.Path, "/_templstack/call/"):
			n.calls.Add(1)
		case r.Method == http.MethodGet && !strings.HasPrefix(r.URL.Path, "/_templstack/"):
			n.pages.Add(1)
		case !strings.HasPrefix(r.URL.Path, "/_templstack/") || r.Method != http.MethodGet:
			n.other.Add(1)
		}
		Handler().ServeHTTP(w, r)
	}))
	t.Cleanup(srv.Close)
	return srv, n
}

// rows returns the titles of the list's rows, joined by commas, as JSON.
const rows = `[...document.querySelectorAll("#posts li")].map((li) => li.firstChild.textContent.trim()).join(",")`

// Typing in the search sends one request, after the debounce; the list
// follows it, then the page number, each with one request and no page load.
func TestSearchAndPagesInTheBrowser(t *testing.T) {
	srv, n := newServer(t)
	c := openPage(t, srv.URL+"/")
	if got := n.String(); got != "1/0/0/0" {
		t.Errorf("requests at load (pages/resources/calls/other): %s, want 1/0/0/0", got)
	}
	c.typeKeys(`#search`, "maple")
	if got := c.evaluate(`document.querySelector("#loading").hidden`); got != "false" {
		t.Errorf("Loading hidden while the search waits: %s", got)
	}
	c.waitFor(rows + ` === "Notes on maple"`)
	c.sleep(500 * time.Millisecond)
	if got := n.String(); got != "1/1/0/0" {
		t.Errorf("requests after typing five characters: %s, want 1/1/0/0", got)
	}
	if got := c.evaluate(`document.querySelector("#loading").hidden`); got != "true" {
		t.Errorf("Loading shown after the answer: %s", got)
	}
	c.typeKeys(`#search`, "")
	c.waitFor(rows + `.startsWith("Notes on apple,")`)
	c.click(`#next`)
	c.waitFor(rows + ` === "Notes on maple,Notes on comet,Notes on lantern,Notes on meadow,Notes on pepper"`)
	c.click(`#next`)
	c.waitFor(rows + ` === "Notes on orchard,Notes on thunder"`)
	if got := c.evaluate(`document.querySelector("#page").textContent`); got != `"Page 3"` {
		t.Errorf("page number: %s", got)
	}
	c.sleep(400 * time.Millisecond)
	if got := n.String(); got != "1/3/0/0" {
		t.Errorf("requests after the search, a cleared search and two pages: %s, want 1/3/0/0 (the cleared search's set is in the page's cache)", got)
	}
	c.click(`[data-templstack-key="1"] .show`)
	c.waitFor(`document.querySelector("#detail").textContent === "A post about thunder."`)
	if got := n.String(); got != "1/4/0/0" {
		t.Errorf("requests after a detail: %s, want 1/4/0/0", got)
	}
	c.noErrors()
}

// Adding a post is one request, the call: its answer carries the list's
// set (ui.Refreshes), which then shows the post at its top.
func TestAddRefreshesInTheBrowser(t *testing.T) {
	srv, n := newServer(t)
	c := openPage(t, srv.URL+"/")
	c.typeKeys(`#title`, "Fresh post")
	c.click(`#add`)
	c.waitFor(rows + `.startsWith("Fresh post,Notes on apple,")`)
	c.sleep(400 * time.Millisecond)
	if got := n.String(); got != "1/0/1/0" {
		t.Errorf("requests after an add: %s, want 1/0/1/0", got)
	}
	if got := c.evaluate(`document.querySelector("#title").value`); got != `""` {
		t.Errorf("title after the add: %s", got)
	}
	c.noErrors()
}

// A failed request keeps the rows and shows Failed; Retry asks again and
// the list recovers.
func TestFailureAndRetryInTheBrowser(t *testing.T) {
	srv, n := newServer(t)
	c := openPage(t, srv.URL+"/")
	before := c.evaluate(rows)
	c.typeKeys(`#search`, "flaky")
	c.waitFor(`!document.querySelector("#failed").hidden`)
	if got := c.evaluate(`[document.querySelector("#failed").textContent, ` + rows + `].join("|")`); got != `"The list could not be loaded: status 500 Retry|`+strings.Trim(before, `"`)+`"` {
		t.Errorf("failure text and rows: %s", got)
	}
	c.click(`#retry`)
	c.waitFor(`document.querySelector("#failed").hidden && document.querySelectorAll("#posts li").length === 0`)
	if got := n.String(); got != "1/2/0/0" {
		t.Errorf("requests after a failure and a retry: %s, want 1/2/0/0", got)
	}
	c.noErrors()
}

// typeKeys empties the field of selector, an input event, then types text
// into it one character at a time, each an input event, as fast as a
// visitor types.
func (c *cdp) typeKeys(selector, text string) {
	c.t.Helper()
	c.evaluate(`(() => { const el = document.querySelector(` + quote(selector) + `); el.focus(); el.value = ""; el.dispatchEvent(new Event("input", { bubbles: true })); })()`)
	for _, r := range text {
		c.call("Input.insertText", map[string]any{"text": string(r)})
	}
}

// noErrors fails the test on an error the page reported.
func (c *cdp) noErrors() {
	c.t.Helper()
	if got := c.evaluate(`globalThis.e2eErrors.join(" | ")`); got != `""` {
		c.t.Errorf("the page reported: %s", got)
	}
}

// cdp is a small client of the Chrome DevTools Protocol over
// --remote-debugging-pipe, as examples/form_rows' test: JSON messages,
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
// the runtime's start. Chrome stops at the test's end.
func openPageWith(t *testing.T, url, before string) *cdp {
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
	if before != "" {
		c.call("Page.addScriptToEvaluateOnNewDocument", map[string]any{"source": before})
	}
	c.call("Page.navigate", map[string]any{"url": url})
	c.waitReady()
	return c
}

// openPage is openPageWith with no script before the page.
func openPage(t *testing.T, url string) *cdp { return openPageWith(t, url, "") }

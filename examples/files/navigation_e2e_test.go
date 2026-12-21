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
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/yspoof/templstack/ui"
)

// statuses records the status of every answer of the set's files, by path.
type statuses struct {
	mu     sync.Mutex
	byPath map[string]int
}

// status returns the last status answered for path, 0 for none.
func (s *statuses) status(path string) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.byPath[path]
}

// statusWriter keeps the status its handler writes.
type statusWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusWriter) WriteHeader(status int) {
	w.status = status
	w.ResponseWriter.WriteHeader(status)
}

// fileLinks reads the addresses of Home's image and of its link to the
// stylesheet, and whether the image loaded.
const fileLinks = `[document.querySelector("#logo").getAttribute("src"), document.querySelector("#stylesheet").getAttribute("href"), document.querySelector("#logo").complete && document.querySelector("#logo").naturalWidth > 0].join("|")`

// renders records who rendered each navigation (templstack:navigate's
// detail.render).
const renders = `globalThis.e2eRenders = [];
document.addEventListener("templstack:navigate", (e) => e2eRenders.push(e.detail.render));`

// views is a promise of the runtime's view navigation, once created
// (browser/navigateView.js viewsOf), from the module the runtime loaded.
const views = `import(new URL("navigateView.js", document.querySelector('script[type="module"][src$="/runtime.js"]').src)).then((m) => m.viewsOf(document))`

// TestFileURLsAfterBrowserNavigation: with navigations the browser renders
// turned on (ui.ServerNavigation(false)), Home's image and its link to the
// stylesheet carry, after a navigation the browser renders, the addresses
// of the set's files the document load wrote (the view's module carries
// them, ui/fileurls.go), and the image loads from that address with 200.
func TestFileURLsAfterBrowserNavigation(t *testing.T) {
	ui.ServerNavigation(false)
	t.Cleanup(func() { ui.ServerNavigation(true) })
	seen := &statuses{byPath: map[string]int{}}
	h := app()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sw := &statusWriter{ResponseWriter: w, status: http.StatusOK}
		h.ServeHTTP(sw, r)
		if strings.HasPrefix(r.URL.Path, "/static/") {
			seen.mu.Lock()
			seen.byPath[r.URL.Path] = sw.status
			seen.mu.Unlock()
		}
	}))
	t.Cleanup(srv.Close)
	c := openPageWith(t, srv.URL+"/", renders)
	c.waitFor(`document.querySelector("#logo").complete`)
	loaded := c.evaluate(fileLinks)
	parts := strings.Split(strings.Trim(loaded, `"`), "|")
	if len(parts) != 3 || !strings.HasPrefix(parts[0], "/static/") || !strings.HasPrefix(parts[1], "/static/") || parts[2] != "true" {
		t.Fatalf("the document load's image and link: %s", loaded)
	}
	// Once the runtime has its view navigation, a press fetches the page's
	// view and data ahead: both navigations are the browser's, the first to
	// each page included (before it, a click is the server's).
	c.evaluate(views + `.then(() => true)`)
	navigate(t, c, `#about`, `document.title === "About · Files"`, "browser")
	navigate(t, c, `#home`, `document.title === "Files" && document.querySelector("#logo")?.complete`, "browser")
	if got := c.evaluate(fileLinks); got != loaded {
		t.Errorf("after the browser's navigation: %s, want %s", got, loaded)
	}
	if got := seen.status(parts[0]); got != http.StatusOK {
		t.Errorf("the image %s answered %d", parts[0], got)
	}
	c.noErrors()
}

// navigate presses and releases the mouse on selector and waits for condition after one navigation,
// which render ("server" or "browser") must have rendered.
func navigate(t *testing.T, c *cdp, selector, condition, render string) {
	t.Helper()
	c.evaluate(`e2eRenders.length = 0`)
	c.click(selector)
	c.waitFor(`e2eRenders.length === 1 && (` + condition + `)`)
	if got := c.evaluate(`e2eRenders.join(",")`); got != quote(render) {
		t.Errorf("navigation by %s rendered by %s, want %s", selector, got, render)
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

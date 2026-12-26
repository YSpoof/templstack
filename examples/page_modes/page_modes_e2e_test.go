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
	"regexp"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/yspoof/templstack/ui"
)

// seen records the requests of the example after a page's load, but the
// framework's files: "GET /path" for a document, "NAVIGATE GET /path" for
// the fetch of a server navigation, "VIEW /path" for a page data request
// with X-Templstack-Navigate (a navigation the browser renders, or the boot
// of an ssr=false page), "DATA /path" for one without, "SHARD name" for a
// shard request; and keeps the last document answered for /tool.
type seen struct {
	mu   sync.Mutex
	list []string
	tool string
}

// newServer starts the example with navigations the browser renders turned
// on (ui.ServerNavigation(false)), recording its requests.
func newServer(t *testing.T) (*httptest.Server, *seen) {
	t.Helper()
	ui.ServerNavigation(false)
	t.Cleanup(func() { ui.ServerNavigation(true) })
	n := &seen{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		navigate, data := r.Header.Get("X-Templstack-Navigate") == "1", r.Header.Get("X-Templstack-Data") == "1"
		what := ""
		switch {
		case strings.HasPrefix(r.URL.Path, "/_templstack/shard/"):
			what = "SHARD " + strings.TrimPrefix(r.URL.Path, "/_templstack/shard/")
		case r.Method == http.MethodPost && navigate && data:
			what = "VIEW " + r.URL.Path
		case r.Method == http.MethodPost && data:
			what = "DATA " + r.URL.Path
		case strings.HasPrefix(r.URL.Path, "/_templstack/"):
		case navigate:
			what = "NAVIGATE " + r.Method + " " + r.URL.Path
		default:
			what = r.Method + " " + r.URL.Path
		}
		rec := httptest.NewRecorder()
		Handler().ServeHTTP(rec, r)
		n.mu.Lock()
		if what != "" {
			n.list = append(n.list, what)
		}
		if what == "GET /tool" {
			n.tool = rec.Body.String()
		}
		n.mu.Unlock()
		for k, v := range rec.Header() {
			w.Header()[k] = v
		}
		w.WriteHeader(rec.Code)
		w.Write(rec.Body.Bytes())
	}))
	t.Cleanup(srv.Close)
	return srv, n
}

// reset forgets the requests recorded so far.
func (n *seen) reset() {
	n.mu.Lock()
	n.list = nil
	n.mu.Unlock()
}

// String writes the requests recorded, in order, joined by commas.
func (n *seen) String() string {
	n.mu.Lock()
	defer n.mu.Unlock()
	return strings.Join(n.list, ", ")
}

// views is a promise of the runtime's view navigation, once created
// (browser/navigateView.js viewsOf), from the module the runtime loaded.
const views = `import(new URL("navigateView.js", document.querySelector('script[type="module"][src$="/runtime.js"]').src)).then((m) => m.viewsOf(document))`

// A navigation from About to Home is rendered by the browser: one request,
// the view navigation, no document; the title is Home's, merged into the
// head; the island shows its fallback, then loads with one shard request.
// The pager then changes only the URL's query: the list and the island
// follow it, without a document either.
func TestDefaultPagesInTheBrowser(t *testing.T) {
	srv, n := newServer(t)
	c := openPage(t, srv.URL+"/about")
	if got := c.evaluate(`document.title`); got != `"About · Page modes"` {
		t.Errorf("title: %s", got)
	}
	// A navigation to a route whose view module is not loaded goes through
	// the server and loads it: going to Home and About first, then waiting
	// for Home's module, makes the navigation listed below the browser's.
	c.click(`#home`)
	c.waitFor(`document.title === "Home · Page modes"`)
	c.click(`#toAbout`)
	c.waitFor(`document.title === "About · Page modes"`)
	c.evaluate(views + `.then((v) => v.loadModule(new URL("/", location.href))).then(() => true)`)
	c.sleep(500 * time.Millisecond)
	c.evaluate(`globalThis.e2eMark = "kept"`)
	n.reset()
	c.click(`#home`)
	c.waitFor(`document.title === "Home · Page modes" && document.querySelector("#summary")?.textContent === "Page 1 of 3"`)
	c.sleep(300 * time.Millisecond)
	if got := n.String(); got != "VIEW /, SHARD pagemodes.summary" {
		t.Errorf("requests of the navigation: %s, want VIEW /, SHARD pagemodes.summary", got)
	}
	if got := c.evaluate(`[globalThis.e2eMark, document.querySelectorAll("head title").length, document.querySelector('meta[name="description"]') === null, [...document.querySelectorAll("#items li")].map((li) => li.textContent).join(",")].join("|")`); got != `"kept|1|true|Item 1,Item 2,Item 3"` {
		t.Errorf("after the navigation (mark, titles, About's description gone, items): %s", got)
	}
	n.reset()
	c.click(`#next`)
	c.waitFor(`location.search === "?page=2" && document.querySelector("#items li")?.textContent === "Item 4" && document.querySelector("#summary")?.textContent === "Page 2 of 3"`)
	if got := n.String(); strings.Contains(got, "GET") {
		t.Errorf("requests after the pager: %s, no document", got)
	}
	c.noErrors()
}

// The plain page loads no runtime: a link to it from Home loads a document,
// which holds no script element.
func TestPlainPageInTheBrowser(t *testing.T) {
	srv, n := newServer(t)
	c := openPage(t, srv.URL+"/")
	c.evaluate(`globalThis.e2eMark = "kept"`)
	n.reset()
	c.click(`#toPlain`)
	c.waitFor(`document.title === "Plain · Page modes" && document.readyState === "complete"`)
	if got := c.evaluate(`[String(globalThis.e2eMark), document.querySelectorAll("script").length].join("|")`); got != `"undefined|0"` {
		t.Errorf("after the link (mark, scripts): %s, want a document load without scripts", got)
	}
	// The runtime fetches the page as a server navigation's; the answer
	// has no runtime, so it loads it as a document.
	if got := n.String(); got != "NAVIGATE GET /plain, GET /plain" {
		t.Errorf("requests of the link: %s, want NAVIGATE GET /plain, GET /plain", got)
	}
	c.noErrors()
}

// The tool page's document holds the layout and an empty page region, and
// reads nothing; the browser asks for its data with one request and renders
// it: its content and title show, the URL's fragment stays.
func TestToolPageInTheBrowser(t *testing.T) {
	srv, n := newServer(t)
	before := tipReads.Load()
	c := openPage(t, srv.URL+"/tool#end")
	c.waitFor(`document.querySelector("#tool")?.textContent === "Rendered by the browser"`)
	c.sleep(300 * time.Millisecond)
	n.mu.Lock()
	doc := n.tool
	n.mu.Unlock()
	if m := regionOf.FindStringSubmatch(doc); m == nil || m[1] != "" {
		t.Errorf("the document's page region is not empty: %q\n%s", m, doc)
	}
	if got := n.String(); got != "GET /tool, VIEW /tool" {
		t.Errorf("requests of the load: %s, want GET /tool, VIEW /tool: the document, then one page data request", got)
	}
	if got := tipReads.Load() - before; got != 1 {
		t.Errorf("the tool's data was read %d times, want once: by the page data request", got)
	}
	if got := c.evaluate(`[document.title, location.hash].join("|")`); got != `"Tool · Page modes|#end"` {
		t.Errorf("title and fragment: %s", got)
	}
	c.noErrors()
}

// regionOf matches the page region of a document.
var regionOf = regexp.MustCompile(`(?s)<!--ts& \w+ page-->(.*?)<!--/ts& \w+-->`)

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

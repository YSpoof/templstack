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
	"sync/atomic"
	"testing"
	"time"
)

// served counts the requests of the pages after their load: page loads
// and resource requests.
type served struct {
	pages, resources atomic.Int64
}

// newServer serves the example from a count of zero and counts its
// requests.
func newServer(t *testing.T) (*httptest.Server, *served) {
	t.Helper()
	count.Store(0)
	n := &served{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasPrefix(r.URL.Path, "/_templstack/resource/"):
			n.resources.Add(1)
		case r.Method == http.MethodGet && !strings.HasPrefix(r.URL.Path, "/_templstack/"):
			n.pages.Add(1)
		}
		Handler().ServeHTTP(w, r)
	}))
	t.Cleanup(srv.Close)
	return srv, n
}

// asked is the number of resource requests a tab made, from its own
// timing entries.
const asked = `performance.getEntriesByType("resource").filter((e) => e.name.includes("/_templstack/resource/counter.value")).length`

// TestLiveResourceTwoTabs drives two windows of one Chrome on the shared
// counter: a click in one adds one; both show the new count, no page load:
// the clicking tab from the call's answer, its frame asking nothing, the
// other after exactly one resource request; nothing is asked while nothing
// changes.
func TestLiveResourceTwoTabs(t *testing.T) {
	srv, n := newServer(t)
	browser := startChrome(t)
	one := browser.open(srv.URL + "/")
	two := browser.open(srv.URL + "/")
	for _, w := range []*tab{one, two} {
		w.waitFor(`document.documentElement.dataset.templstackLive === "open"`)
		w.waitFor(`document.querySelector("#count").textContent === "0"`)
	}
	if pages, resources := n.pages.Load(), n.resources.Load(); pages != 2 || resources != 0 {
		t.Fatalf("at load: %d pages, %d resource requests", pages, resources)
	}

	for _, w := range []*tab{one, two} {
		w.evaluate(`window.kept = true`) // a page load would drop it
	}
	one.click("#add")
	for _, w := range []*tab{one, two} {
		w.waitFor(`document.querySelector("#count").textContent === "1"`)
	}
	time.Sleep(time.Second)
	for _, c := range []struct {
		name string
		w    *tab
		want string
	}{{"the clicking tab", one, "0"}, {"the other tab", two, "1"}} {
		if got := c.w.evaluate(asked); got != c.want {
			t.Errorf("%s made %s resource requests, want %s", c.name, got, c.want)
		}
		if got := c.w.evaluate(`window.kept === true`); got != "true" {
			t.Errorf("%s loaded a page", c.name)
		}
	}
	if pages, resources := n.pages.Load(), n.resources.Load(); pages != 2 || resources != 1 {
		t.Errorf("after a click: %d pages, %d resource requests, want 2 and 1", pages, resources)
	}

	// Nothing changes: nothing is asked.
	time.Sleep(1500 * time.Millisecond)
	if pages, resources := n.pages.Load(), n.resources.Load(); pages != 2 || resources != 1 {
		t.Errorf("while nothing changes: %d pages, %d resource requests", pages, resources)
	}
	for _, w := range []*tab{one, two} {
		if got := w.evaluate(`document.documentElement.dataset.templstackLive`); got != `"open"` {
			t.Errorf("live connection %s", got)
		}
	}
}

// browserSession is one headless Chrome over --remote-debugging-pipe, as
// browser/e2e/keepfocus_e2e_test.go: JSON messages, each ended by a NUL byte,
// written to Chrome's descriptor 3 and read from its descriptor 4.
type browserSession struct {
	t    *testing.T
	in   *os.File
	out  *bufio.Reader
	next int
}

// tab is one page of the browser, attached in its own session.
type tab struct {
	*browserSession
	session string
}

func (b *browserSession) send(session, method string, params map[string]any) (jsontext.Value, error) {
	b.next++
	message := map[string]any{"id": b.next, "method": method, "params": params}
	if session != "" {
		message["sessionId"] = session
	}
	data, err := json.Marshal(message)
	if err != nil {
		return nil, err
	}
	if _, err := b.in.Write(append(data, 0)); err != nil {
		return nil, err
	}
	for {
		line, err := b.out.ReadBytes(0)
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
		if answer.ID != b.next {
			continue
		}
		if answer.Error != nil {
			return nil, errors.New(answer.Error.Message)
		}
		return answer.Result, nil
	}
}

func (b *browserSession) must(session, method string, params map[string]any) jsontext.Value {
	b.t.Helper()
	result, err := b.send(session, method, params)
	if err != nil {
		b.t.Fatalf("%s: %v", method, err)
	}
	return result
}

func (w *tab) call(method string, params map[string]any) jsontext.Value {
	w.t.Helper()
	return w.must(w.session, method, params)
}

// evaluate runs expression in the page, awaiting a promise, and returns its
// value as JSON text.
func (w *tab) evaluate(expression string) string {
	w.t.Helper()
	var result struct {
		Result struct {
			Value any `json:"value"`
		} `json:"result"`
		ExceptionDetails any `json:"exceptionDetails"`
	}
	raw := w.call("Runtime.evaluate", map[string]any{"expression": expression, "awaitPromise": true, "returnByValue": true})
	if err := json.Unmarshal(raw, &result); err != nil || result.ExceptionDetails != nil {
		w.t.Fatalf("evaluate %s: %v %v", expression, err, result.ExceptionDetails)
	}
	text, _ := json.Marshal(result.Result.Value)
	return string(text)
}

// waitFor waits up to 10 s for condition, through the load of another
// document.
func (w *tab) waitFor(condition string) {
	w.t.Helper()
	check := `(() => { try { return Boolean(` + condition + `); } catch { return false; } })()`
	for start := time.Now(); ; time.Sleep(25 * time.Millisecond) {
		result, err := w.send(w.session, "Runtime.evaluate", map[string]any{"expression": check, "returnByValue": true})
		if err == nil && strings.Contains(string(result), `"value":true`) {
			return
		}
		if time.Since(start) > 10*time.Second {
			w.t.Fatalf("waited 10 s for %s (%v)", condition, err)
		}
	}
}

// click clicks the center of the element of selector, as a mouse does.
func (w *tab) click(selector string) {
	w.t.Helper()
	var box struct{ X, Y float64 }
	if err := json.Unmarshal([]byte(w.evaluate(`(() => { const r = document.querySelector(`+quote(selector)+`).getBoundingClientRect(); return { X: r.x + r.width / 2, Y: r.y + r.height / 2 }; })()`)), &box); err != nil {
		w.t.Fatal(err)
	}
	for _, kind := range []string{"mousePressed", "mouseReleased"} {
		w.call("Input.dispatchMouseEvent", map[string]any{"type": kind, "x": box.X, "y": box.Y, "button": "left", "clickCount": 1})
	}
}

func quote(s string) string {
	data, _ := json.Marshal(s)
	return string(data)
}

// open opens url in a new window, in front, and waits for the runtime.
func (b *browserSession) open(url string) *tab {
	b.t.Helper()
	var created struct {
		TargetID string `json:"targetId"`
	}
	json.Unmarshal(b.must("", "Target.createTarget", map[string]any{"url": "about:blank", "newWindow": true}), &created)
	var attached struct {
		SessionID string `json:"sessionId"`
	}
	json.Unmarshal(b.must("", "Target.attachToTarget", map[string]any{"targetId": created.TargetID, "flatten": true}), &attached)
	w := &tab{browserSession: b, session: attached.SessionID}
	w.call("Page.enable", map[string]any{})
	w.call("Page.navigate", map[string]any{"url": url})
	// As the drivers' e2eReady (browser/e2e/navigate_e2e_test.go), which
	// this package cannot reach: the runtime marks the page ready.
	w.waitFor(`document.documentElement?.dataset.templstack === "ready"`)
	return w
}

// startChrome starts headless Chrome, muted, with one profile; it stops at
// the test's end.
func startChrome(t *testing.T) *browserSession {
	t.Helper()
	path := ""
	for _, name := range []string{os.Getenv("CHROME"), "google-chrome-stable", "google-chrome", "chromium", "chromium-browser"} {
		if found, err := exec.LookPath(name); name != "" && err == nil {
			path = found
			break
		}
	}
	if path == "" {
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
	command := exec.CommandContext(ctx, path,
		"--headless=new", "--disable-gpu", "--no-first-run", "--disable-extensions", "--mute-audio",
		"--disable-dev-shm-usage", "--no-sandbox", "--window-size=1000,800", "--user-data-dir="+profile,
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
	return &browserSession{t: t, in: in, out: bufio.NewReader(out)}
}

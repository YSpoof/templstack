//go:build e2e

package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"net/http/httptest"
	"os"
	"os/exec"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/yspoof/templstack/browser/e2e/uncaught"
)

// flashWatch runs in every document of a tab before the page's scripts:
// at each frame, a heart or the tip that is visible and does not show what
// storage holds is a flash of the server's state, recorded in e2eFlashes.
const flashWatch = `(() => {
	window.e2eFlashes = [];
	window.e2eFrames = 0;
	const frame = () => {
		window.e2eFrames++;
		let stored = [];
		try { stored = JSON.parse(localStorage.getItem("favorites") ?? "[]"); } catch {}
		for (const heart of document.querySelectorAll(".heart")) {
			const visible = getComputedStyle(heart).visibility !== "hidden";
			if (visible && stored.includes(heart.dataset.id) !== heart.classList.contains("on")) window.e2eFlashes.push(location.pathname + " " + heart.dataset.id);
		}
		let closed = false;
		try { closed = sessionStorage.getItem("stored:tipClosed") === "true"; } catch {}
		const tip = document.querySelector(".tip");
		if (tip && closed && !tip.hidden && getComputedStyle(tip).visibility !== "hidden") window.e2eFlashes.push(location.pathname + " tip");
		requestAnimationFrame(frame);
	};
	requestAnimationFrame(frame);
})()`

// TestStoredInTheBrowser drives two tabs of one browser: favourites stored
// before the page loads show from the first frame, a heart changes every
// heart of its id and the other tab, the deferred grid shows the stored
// ids, navigation in place and a refresh keep them, and the sync button
// empties the key. A tip closed stays closed for the tab.
func TestStoredInTheBrowser(t *testing.T) {
	server := httptest.NewServer(Handler())
	defer server.Close()
	b := startChrome(t)
	one := b.open(server.URL+"/missing", false)
	one.waitFor(`location.pathname === "/missing" && document.readyState === "complete"`)
	// Data written before templstack: a plain JSON array.
	one.evaluate(`localStorage.setItem("favorites", '["p2","p5"]')`)
	// A tip closed earlier in this tab.
	one.evaluate(`sessionStorage.setItem("stored:tipClosed", "true")`)
	one.call("Page.addScriptToEvaluateOnNewDocument", map[string]any{"source": flashWatch})
	one.call("Page.navigate", map[string]any{"url": server.URL + "/"})
	one.waitFor(`document.documentElement.dataset.templstack === "ready"`)
	one.waitFor(`window.e2eFrames > 2`)
	one.expect(`[...document.querySelectorAll(".heart.on")].map((h) => h.dataset.id).join()`, `"p2,p5"`)
	one.expect(`document.querySelector('.heart[data-id="p2"]').getAttribute("aria-pressed")`, `"true"`)
	one.expect(`window.e2eFlashes`, `[]`)

	// One heart changes both hearts of its id, and the other tab.
	two := b.open(server.URL+"/", true)
	one.click(`.featured .heart`)
	one.waitFor(`document.querySelectorAll('.heart.on[data-id="p1"]').length === 2`)
	one.expect(`localStorage.getItem("favorites")`, `"[\"p2\",\"p5\",\"p1\"]"`)
	two.waitFor(`document.querySelectorAll('.heart.on[data-id="p1"]').length === 2`)
	two.click(`.heart[data-id="p5"]`)
	one.waitFor(`!document.querySelector('.heart[data-id="p5"]').classList.contains("on")`)

	// The tip, closed for the first tab only: the second closes its own.
	one.expect(`document.querySelector(".tip").hidden`, `true`)
	two.expect(`document.querySelector(".tip").hidden`, `false`)
	two.click(`.tip .close`)
	two.waitFor(`document.querySelector(".tip").hidden`)

	// Navigation in place: the deferred grid's request carries the ids. The
	// tab in front, so that its frames run for the watch.
	one.front()
	one.evaluate(`window.e2eFlashes = []; window.e2eFrames = 0`)
	one.click(`nav a[href="/favorites"]`)
	one.waitFor(`location.pathname === "/favorites" && document.querySelector(".grid")`)
	one.expect(`[...document.querySelectorAll(".grid .card")].map((c) => c.dataset.id).join()`, `"p1,p2"`)
	one.expect(`document.querySelector(".tip").hidden`, `true`)
	// The refresh swaps in a new body: the old grid's mark goes with it.
	one.evaluate(`document.querySelector(".grid").dataset.old = "1"`)
	one.click(`.refresh`)
	one.waitFor(`!document.querySelector(".grid[data-old]") && document.querySelector(".grid .card")`)
	one.expect(`[...document.querySelectorAll(".grid .heart.on")].map((h) => h.dataset.id).join()`, `"p1,p2"`)
	one.click(`nav a[href="/"]`)
	one.waitFor(`location.pathname === "/" && document.querySelector(".featured")`)
	one.waitFor(`window.e2eFrames > 10`)
	one.expect(`[...document.querySelectorAll(".heart.on")].map((h) => h.dataset.id).join()`, `"p1,p1,p2"`)
	one.expect(`window.e2eFlashes`, `[]`)
	// The watch sees a heart that disagrees with storage: a write the page
	// is not told of (a tab gets no storage event of its own writes).
	one.evaluate(`localStorage.setItem("favorites", '["p2","p1","p4"]')`)
	one.waitFor(`window.e2eFlashes.includes("/ p4")`)
	one.evaluate(`localStorage.setItem("favorites", '["p2","p1"]')`)

	// The sync button sends the ids and removes the key.
	one.click(`nav a[href="/favorites"]`)
	one.waitFor(`document.querySelector(".grid .card")`)
	one.click(`.sync`)
	one.waitFor(`document.querySelector(".saved").textContent === "Saved 2 favourites."`)
	one.expect(`localStorage.getItem("favorites")`, `null`)
	one.waitFor(`document.querySelector(".empty")`)
	two.waitFor(`document.querySelectorAll(".heart.on").length === 0`)
}

// TestStoredWithoutStorage blocks both storage areas: the page works in
// memory for its lifetime, also across a navigation in place.
func TestStoredWithoutStorage(t *testing.T) {
	server := httptest.NewServer(Handler())
	defer server.Close()
	b := startChrome(t)
	one := b.open("about:blank", false)
	block := `for (const name of ["localStorage", "sessionStorage"]) Object.defineProperty(window, name, { get() { throw new DOMException("blocked", "SecurityError"); } });`
	one.call("Page.addScriptToEvaluateOnNewDocument", map[string]any{"source": block})
	one.call("Page.navigate", map[string]any{"url": server.URL + "/"})
	one.waitFor(`document.documentElement.dataset.templstack === "ready"`)
	one.expect(`document.documentElement.hasAttribute("data-templstack-stored")`, `true`)
	one.click(`.heart[data-id="p3"]`)
	one.waitFor(`document.querySelector('.heart[data-id="p3"]').classList.contains("on")`)
	one.click(`.tip .close`)
	one.click(`nav a[href="/favorites"]`)
	one.waitFor(`document.querySelector(".grid .card")`)
	one.expect(`[...document.querySelectorAll(".grid .card")].map((c) => c.dataset.id).join()`, `"p3"`)
	one.expect(`document.querySelector(".tip").hidden`, `true`)
}

// browserSession is one headless Chrome over --remote-debugging-pipe, as
// examples/live/live_e2e_test.go: JSON messages, each ended by a NUL byte,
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
	target, session string
	check           func() // checkUncaught, once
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

// evaluate runs expression in the page and returns its value as JSON text.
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

// expect fails the test unless expression's value, as JSON text, is want.
func (w *tab) expect(expression, want string) {
	w.t.Helper()
	if got := w.evaluate(expression); got != want {
		w.t.Errorf("%s: got %s, want %s", expression, got, want)
	}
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

// front brings the tab's window to the front: a page in a window behind
// gets no animation frames.
func (w *tab) front() {
	w.t.Helper()
	w.must("", "Target.activateTarget", map[string]any{"targetId": w.target})
	w.waitFor(`document.visibilityState === "visible"`)
}

// checkUncaught fails the test for each error the tab's documents did not
// catch, once the tasks waiting in the page have run.
func (w *tab) checkUncaught() {
	w.t.Helper()
	w.evaluate(`(() => { const { promise, resolve } = Promise.withResolvers(); setTimeout(resolve, 0); return promise; })()`)
	var found []string
	if err := json.Unmarshal([]byte(w.evaluate(`globalThis.e2eUncaught ?? []`)), &found); err != nil {
		w.t.Fatal(err)
	}
	uncaught.Check(w.t, found)
}

// close closes the tab, as its visitor does.
func (w *tab) close() {
	w.t.Helper()
	w.check()
	w.must("", "Target.closeTarget", map[string]any{"targetId": w.target})
}

func quote(s string) string {
	data, _ := json.Marshal(s)
	return string(data)
}

// open opens url in a new window and attaches to it, waiting for the
// runtime when ready is set. An error its documents do not catch fails the
// test, at the test's end or when close closes the tab.
func (b *browserSession) open(url string, ready bool) *tab {
	b.t.Helper()
	var created struct {
		TargetID string `json:"targetId"`
	}
	json.Unmarshal(b.must("", "Target.createTarget", map[string]any{"url": "about:blank", "newWindow": true}), &created)
	var attached struct {
		SessionID string `json:"sessionId"`
	}
	json.Unmarshal(b.must("", "Target.attachToTarget", map[string]any{"targetId": created.TargetID, "flatten": true}), &attached)
	w := &tab{browserSession: b, target: created.TargetID, session: attached.SessionID}
	w.call("Page.enable", map[string]any{})
	w.call("Page.addScriptToEvaluateOnNewDocument", map[string]any{"source": uncaught.Script})
	w.check = sync.OnceFunc(w.checkUncaught)
	b.t.Cleanup(w.check)
	if url != "about:blank" {
		w.call("Page.navigate", map[string]any{"url": url})
	}
	if ready {
		w.waitFor(`document.documentElement?.dataset.templstack === "ready"`)
	}
	return w
}

// startChrome starts headless Chrome, muted, with one profile inside the
// package; it stops at the test's end.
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

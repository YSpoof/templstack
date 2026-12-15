//go:build e2e

package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/yspoof/templstack/ui"
)

// traffic counts what the pages send: live connections open now and in
// all, and the statuses of the cards' shard requests.
type traffic struct {
	open, live atomic.Int64
	mu         sync.Mutex
	shards     []int
}

func (tr *traffic) statuses() []int {
	tr.mu.Lock()
	defer tr.mu.Unlock()
	return append([]int(nil), tr.shards...)
}

// statusWriter records the status of an answer.
type statusWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusWriter) WriteHeader(status int) {
	w.status = status
	w.ResponseWriter.WriteHeader(status)
}

func (w *statusWriter) Unwrap() http.ResponseWriter { return w.ResponseWriter }

// liveServer serves the tool and counts its traffic.
func liveServer(t *testing.T) (*httptest.Server, *traffic) {
	tr := &traffic{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/_templstack/live":
			tr.live.Add(1)
			tr.open.Add(1)
			defer tr.open.Add(-1)
		case "/_templstack/shard/live.cards":
			sw := &statusWriter{ResponseWriter: w, status: http.StatusOK}
			defer func() {
				tr.mu.Lock()
				tr.shards = append(tr.shards, sw.status)
				tr.mu.Unlock()
			}()
			w = sw
		}
		Handler().ServeHTTP(w, r)
	}))
	t.Cleanup(srv.Close)
	server.Store(srv.Config)
	return srv, tr
}

// within fails the test unless ok holds within 10 s.
func within(t *testing.T, what string, ok func() bool) {
	t.Helper()
	for start := time.Now(); !ok(); time.Sleep(25 * time.Millisecond) {
		if time.Since(start) > 10*time.Second {
			t.Fatalf("not within 10 s: %s", what)
		}
	}
}

// TestLiveInTheBrowser drives examples/live in headless Chrome: two
// windows of one profile follow a job; a page hidden and shown again
// reconnects and gets a 204 for a card that did not change; a page opened
// in a background tab connects when shown; a page restored from the
// back-forward cache connects again; stop sends both windows to /stopped.
func TestLiveInTheBrowser(t *testing.T) {
	known(t)
	grace = 500 * time.Millisecond
	srv, tr := liveServer(t)
	browser := startChrome(t)
	one := browser.open(srv.URL+"/", true)
	two := browser.open(srv.URL+"/", true)
	within(t, "two connections", func() bool { return tr.open.Load() == 2 })
	// The server counts a connection before the page has read its open frame.
	for _, w := range []*tab{one, two} {
		w.waitFor(`document.documentElement.dataset.templstackLive === "open"`)
	}

	// Both windows follow the job.
	one.click(".start")
	for _, w := range []*tab{one, two} {
		w.waitFor(`document.querySelector(".state").textContent.includes("Done.")`)
	}

	// Hidden and shown: the connection closes, a new one opens, the card
	// asks once and is answered 204, since nothing changed.
	one.hide()
	one.waitFor(`document.visibilityState === "hidden" && document.documentElement.dataset.templstackLive === "hidden"`)
	within(t, "one connection while hidden", func() bool { return tr.open.Load() == 1 })
	before, asked := tr.live.Load(), len(tr.statuses())
	ui.Invalidate(cards)
	time.Sleep(300 * time.Millisecond)
	if got := len(tr.statuses()); got != asked+1 {
		t.Errorf("%d shard requests for one frame with one window visible", got-asked)
	}
	one.show()
	one.waitFor(`document.visibilityState === "visible" && document.documentElement.dataset.templstackLive === "open"`)
	within(t, "the card asked once more", func() bool { return len(tr.statuses()) == asked+2 })
	if got := tr.statuses()[asked+1]; got != http.StatusNoContent {
		t.Errorf("the shown page's card: status %d, want 204", got)
	}
	if tr.live.Load() != before+1 {
		t.Errorf("%d connections on show", tr.live.Load()-before)
	}

	// A page opened in a background tab connects when shown.
	before = tr.live.Load()
	back := browser.openBackground(srv.URL + "/")
	time.Sleep(time.Second)
	if back.evaluate(`document.visibilityState`) != `"hidden"` || tr.live.Load() != before {
		t.Fatalf("background tab: %s, %d connections", back.evaluate(`document.visibilityState`), tr.live.Load()-before)
	}
	back.show()
	back.waitFor(`document.documentElement.dataset.templstackLive === "open"`)
	back.close()

	// The back-forward cache: left for another site and restored.
	other := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write([]byte(`<!DOCTYPE html><title>Other</title><link rel="icon" href="data:,"><p>other</p>`))
	}))
	defer other.Close()
	two.evaluate(`sessionStorage.setItem("shows", "[]"); addEventListener("pageshow", (e) => sessionStorage.setItem("shows", JSON.stringify([...JSON.parse(sessionStorage.getItem("shows")), e.persisted])))`)
	before = tr.live.Load()
	two.call("Page.navigate", map[string]any{"url": other.URL + "/"})
	two.waitFor(`location.href.startsWith(` + quote(other.URL) + `)`)
	two.evaluate(`history.back()`)
	two.waitFor(`location.href.startsWith(` + quote(srv.URL) + `) && document.readyState === "complete"`)
	if shows := two.evaluate(`sessionStorage.getItem("shows")`); !strings.Contains(shows, "true") {
		reasons := two.evaluate(`JSON.stringify(performance.getEntriesByType("navigation")[0]?.notRestoredReasons ?? null)`)
		t.Fatalf("the page was not restored from the back-forward cache: pageshow %s; notRestoredReasons %s", shows, reasons)
	}
	two.waitFor(`document.documentElement.dataset.templstackLive === "open"`)
	if tr.live.Load() <= before {
		t.Error("the restored page did not connect again")
	}

	// Stop: both windows end on /stopped.
	one.click(".stop")
	for _, w := range []*tab{one, two} {
		w.waitFor(`location.pathname === "/stopped"`)
	}
	// quit is still in its grace period: wait for it, or it would shut down
	// the server of the next run.
	select {
	case <-stopped:
	case <-time.After(10 * time.Second):
		t.Fatal("quit did not end within 10 s")
	}
}

// TestLiveReconnectInTheBrowser stops the tool's server for 8 s, long
// enough for the default wait after a loss to reach 8 s, while the job's
// state changes; with ui.Reconnect(2*time.Second) the page shows the new
// state within 5 s of the server answering again on the same address.
func TestLiveReconnectInTheBrowser(t *testing.T) {
	known(t)
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := listener.Addr().String()
	serve := func(listener net.Listener) {
		srv := &http.Server{Handler: Handler()}
		go srv.Serve(listener)
		t.Cleanup(func() { srv.Close() })
		server.Store(srv)
	}
	serve(listener)
	browser := startChrome(t)
	page := browser.open("http://"+addr+"/", true)
	page.waitFor(`document.documentElement.dataset.templstackLive === "open"`)

	// The server goes away: listener and connections closed.
	server.Load().Close()
	page.waitFor(`document.documentElement.dataset.templstackLive === "lost"`)
	job.Lock()
	job.running, job.progress, job.abort = true, 55, make(chan struct{})
	job.Unlock()
	ui.Invalidate(cards)
	time.Sleep(8 * time.Second)

	listener, err = net.Listen("tcp", addr)
	if err != nil {
		t.Fatal(err)
	}
	back := time.Now()
	serve(listener)
	page.waitFor(`document.querySelector(".state").textContent.includes("Running: 55%")`)
	took := time.Since(back)
	t.Logf("the page showed the new state %v after the server answered again", took.Round(time.Millisecond))
	if took > 5*time.Second {
		t.Errorf("the page showed the new state %v after the server answered again, want at most 5s", took)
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
	target, session string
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

// hide and show change the page's visibility through the protocol: its
// window minimized hides it; the window restored and the tab activated
// show it.
func (w *tab) hide() {
	w.t.Helper()
	w.must("", "Browser.setWindowBounds", map[string]any{"windowId": w.window(), "bounds": map[string]any{"windowState": "minimized"}})
}

func (w *tab) show() {
	w.t.Helper()
	w.must("", "Browser.setWindowBounds", map[string]any{"windowId": w.window(), "bounds": map[string]any{"windowState": "normal"}})
	w.must("", "Target.activateTarget", map[string]any{"targetId": w.target})
}

// window returns the id of the tab's window.
func (w *tab) window() int {
	w.t.Helper()
	var found struct {
		WindowID int `json:"windowId"`
	}
	json.Unmarshal(w.must("", "Browser.getWindowForTarget", map[string]any{"targetId": w.target}), &found)
	return found.WindowID
}

func (w *tab) close() {
	w.must("", "Target.closeTarget", map[string]any{"targetId": w.target})
}

func quote(s string) string {
	data, _ := json.Marshal(s)
	return string(data)
}

// attach attaches to target and loads url there unless it is "", waiting
// for the runtime when ready is set.
func (b *browserSession) attach(target, url string, ready bool) *tab {
	b.t.Helper()
	var attached struct {
		SessionID string `json:"sessionId"`
	}
	json.Unmarshal(b.must("", "Target.attachToTarget", map[string]any{"targetId": target, "flatten": true}), &attached)
	w := &tab{browserSession: b, target: target, session: attached.SessionID}
	w.call("Page.enable", map[string]any{})
	if url != "" {
		w.call("Page.navigate", map[string]any{"url": url})
	}
	if ready {
		// As the drivers' e2eReady (browser/e2e/navigate_e2e_test.go), which
		// this package cannot reach: the runtime marks the page ready.
		w.waitFor(`document.documentElement?.dataset.templstack === "ready"`)
	}
	return w
}

// open opens url in a new window, in front.
func (b *browserSession) open(url string, ready bool) *tab {
	b.t.Helper()
	var created struct {
		TargetID string `json:"targetId"`
	}
	json.Unmarshal(b.must("", "Target.createTarget", map[string]any{"url": "about:blank", "newWindow": true}), &created)
	return b.attach(created.TargetID, url, ready)
}

// openBackground opens url in a tab behind the current one.
func (b *browserSession) openBackground(url string) *tab {
	b.t.Helper()
	var created struct {
		TargetID string `json:"targetId"`
	}
	json.Unmarshal(b.must("", "Target.createTarget", map[string]any{"url": url, "background": true}), &created)
	w := b.attach(created.TargetID, "", false)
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

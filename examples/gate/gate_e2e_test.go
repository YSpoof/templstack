//go:build e2e

package main

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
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
)

// TestGateRefusedModuleInTheBrowser drives headless Chrome, each tab in its
// own window, against the gate. Anonymous on /welcome (the default mode):
// one document load and no reload, one console error naming the root's
// module and csr=false, every request of that module refused, and the form
// posts as plain HTML (a 422 page with the error, then a 303). Anonymous on
// /login (csr=false): no request of the framework's files at all; signing
// in lands on /, which binds: the rename form submits in place. The
// sign-out lands on /login with its flash.
func TestGateRefusedModuleInTheBrowser(t *testing.T) {
	srv, requests := newServer(t)
	browser := startChrome(t)
	module := "code-" + hexPrefix("main") + ".js"

	// Anonymous on /welcome.
	start := requests.count()
	welcome := browser.open(srv.URL + "/welcome")
	welcome.waitFor(`window.__errors.length > 0`)
	welcome.evaluate(`window.kept = true`) // a document load would drop it
	time.Sleep(3 * time.Second)
	if got := welcome.evaluate(`window.kept === true && document.documentElement.dataset.templstack !== "ready"`); got != "true" {
		t.Errorf("/welcome reloaded, or bound: %s", got)
	}
	var errs []string
	json.Unmarshal([]byte(welcome.evaluate(`window.__errors`)), &errs)
	if len(errs) != 1 || !strings.Contains(errs[0], module) || !strings.Contains(errs[0], "csr=false") {
		t.Errorf("/welcome console errors %q, want one naming %s and csr=false", errs, module)
	}
	shown := requests.since(start)
	if n := countOf(shown, func(r served) bool { return r.dest == "document" }); n != 1 {
		t.Errorf("/welcome: %d document loads, want 1: %+v", n, shown)
	}
	for _, r := range shown {
		if strings.HasSuffix(r.path, "/"+module) && r.status != http.StatusUnauthorized {
			t.Errorf("/welcome: the module answered %d: %+v", r.status, r)
		}
	}
	welcome.fill(`input[name="Email"]`, "nope")
	welcome.click("button.subscribe")
	welcome.waitFor(`document.querySelector(".emailError")?.textContent === "is no address"`)
	if n := countOf(requests.since(start), func(r served) bool { return r.method == http.MethodPost && r.status == http.StatusUnprocessableEntity }); n != 1 {
		t.Errorf("/welcome: %d plain posts answered 422, want 1", n)
	}
	welcome.fill(`input[name="Email"]`, "ada@example.com")
	welcome.click("button.subscribe")
	welcome.waitFor(`location.search === "?thanks=true" && !document.querySelector(".thanks").hidden`)
	// That load's module is refused too: its two probes end before the error
	// is logged, so none of them is counted as /login's below.
	welcome.waitFor(`window.__errors.length > 0`)

	// Anonymous on /login: the document alone.
	start = requests.count()
	login := browser.open(srv.URL + "/login")
	login.waitFor(`document.readyState === "complete" && document.querySelector("h1")?.textContent === "Sign in"`)
	time.Sleep(time.Second)
	for _, r := range requests.since(start) {
		if strings.HasPrefix(r.path, "/_templstack/") || r.dest == "script" {
			t.Errorf("/login asked for %+v", r)
		}
	}
	if got := login.evaluate(`performance.getEntriesByType("resource").filter((e) => e.name.includes("/_templstack/")).length`); got != "0" {
		t.Errorf("/login fetched %s framework files", got)
	}

	// Signed in: / binds, the rename form submits in place.
	start = requests.count()
	login.fill(`input[name="Name"]`, "ada")
	login.fill(`input[name="Password"]`, "secret")
	login.click("button.signIn")
	login.waitFor(`document.documentElement.dataset.templstack === "ready" && document.querySelector(".who")?.textContent === "ada"`)
	login.evaluate(`window.kept = true`)
	login.fill(`form input[name="Name"]`, "grace")
	login.click("button.rename")
	login.waitFor(`document.querySelector(".who")?.textContent === "grace"`)
	if got := login.evaluate(`window.kept === true && window.__errors.length === 0`); got != "true" {
		t.Errorf("the rename loaded a document, or / logged an error: %s", login.evaluate(`window.__errors`))
	}
	if n := countOf(requests.since(start), func(r served) bool { return r.dest == "document" && r.path == "/" }); n != 1 {
		t.Errorf("/: %d document loads, want 1 (the sign-in's redirect)", n)
	}

	// The sign-out lands on /login, which shows its flash.
	login.click("button.signOut")
	login.waitFor(`location.pathname === "/login" && document.querySelector("h1")?.textContent === "Sign in"`)
	if got := login.evaluate(`document.querySelector(".flash")?.textContent ?? ""`); got != `"Signed out."` {
		t.Errorf("/login after the sign-out shows flash %s, want \"Signed out.\" (a navigation's fetch of a page that needs another head reads the flash, then the document load shows none?)", got)
	}
}

// hexPrefix returns the first 24 hexadecimal digits of the SHA-256 of s: a
// code module's ID for the directory whose package is s.
func hexPrefix(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:12])
}

// served is one request the server answered.
type served struct {
	method, path, dest string
	status             int
}

// requestLog keeps every request the server answered, in order.
type requestLog struct {
	sync.Mutex
	all []served
}

func (l *requestLog) add(r served) {
	l.Lock()
	defer l.Unlock()
	l.all = append(l.all, r)
}

func (l *requestLog) count() int {
	l.Lock()
	defer l.Unlock()
	return len(l.all)
}

// since returns the requests after the first n.
func (l *requestLog) since(n int) []served {
	l.Lock()
	defer l.Unlock()
	return append([]served(nil), l.all[n:]...)
}

func countOf(rs []served, match func(served) bool) int {
	n := 0
	for _, r := range rs {
		if match(r) {
			n++
		}
	}
	return n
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

func (w *statusWriter) Flush() {
	if f, ok := w.ResponseWriter.(http.Flusher); ok {
		f.Flush()
	}
}

func (w *statusWriter) Unwrap() http.ResponseWriter { return w.ResponseWriter }

// newServer serves the example and logs each request with what the browser
// asked it for (Sec-Fetch-Dest) and its status.
func newServer(t *testing.T) (*httptest.Server, *requestLog) {
	t.Helper()
	log := &requestLog{}
	h := Handler()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sw := &statusWriter{ResponseWriter: w, status: http.StatusOK}
		h.ServeHTTP(sw, r)
		log.add(served{r.Method, r.URL.Path, r.Header.Get("Sec-Fetch-Dest"), sw.status})
	}))
	t.Cleanup(srv.Close)
	return srv, log
}

// errorHook runs in every document before its scripts: it keeps what the
// page logs as errors in window.__errors.
const errorHook = `window.__errors = [];
const consoleError = console.error;
console.error = (...args) => { window.__errors.push(args.map(String).join(" ")); consoleError.apply(console, args); };
addEventListener("error", (e) => window.__errors.push("uncaught: " + e.message));`

// browserSession is one headless Chrome over --remote-debugging-pipe, as
// examples/live_resource: JSON messages, each ended by a NUL byte, written
// to Chrome's descriptor 3 and read from its descriptor 4.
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

// fill sets the value of the control of selector, as typing does.
func (w *tab) fill(selector, value string) {
	w.t.Helper()
	w.evaluate(`(() => { const el = document.querySelector(` + quote(selector) + `); el.value = ` + quote(value) + `; el.dispatchEvent(new Event("input", { bubbles: true })); })()`)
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

// open opens url in a new window, in front, with errorHook in each of its
// documents. It does not wait for the runtime: a page may load none, or
// fail to bind.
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
	w.call("Page.addScriptToEvaluateOnNewDocument", map[string]any{"source": errorHook})
	w.call("Page.navigate", map[string]any{"url": url})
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

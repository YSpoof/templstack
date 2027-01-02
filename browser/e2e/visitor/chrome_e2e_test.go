//go:build e2e

package visitor

import (
	"encoding/json/v2"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/yspoof/templstack/browser/e2e/uncaught"
	"github.com/yspoof/templstack/internal/chrometest"
	"github.com/yspoof/templstack/internal/testscale"
)

// request is one request of the browser and what its answer said.
type request struct {
	line            string // METHOD path?query
	page            string // the address of the page that asked
	status          int
	tag             string // the visitor it named
	given, givenFor string // the tag the answer gives, and the one it is given for
	word            string // the answer's X-Templstack-Session
	prefetch        bool
	starts          bool // the answer sets a session's cookie
}

// requestLog holds the requests as they are answered; a failed test prints
// them.
type requestLog struct {
	mu   sync.Mutex
	seen []request
}

func (l *requestLog) add(r request) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.seen = append(l.seen, r)
}

// since returns the requests from the first from on.
func (l *requestLog) since(from int) []request {
	l.mu.Lock()
	defer l.mu.Unlock()
	return slices.Clone(l.seen[from:])
}

func (l *requestLog) len() int { return len(l.since(0)) }

// loggedWriter logs the answer to r as its status is written.
type loggedWriter struct {
	http.ResponseWriter
	log     *requestLog
	r       *http.Request
	written bool
}

func (w *loggedWriter) WriteHeader(status int) {
	if !w.written && status >= 200 {
		w.written = true
		in, out := w.r.Header, w.Header()
		w.log.add(request{
			line: w.r.Method + " " + w.r.URL.RequestURI(), page: w.r.Referer(), status: status, tag: in.Get("X-Templstack-Visitor"),
			given: out.Get("X-Templstack-Visitor"), givenFor: out.Get("X-Templstack-Visitor-From"),
			word: out.Get("X-Templstack-Session"), prefetch: in.Get("X-Templstack-Prefetch") == "1",
			starts: slices.ContainsFunc(out.Values("Set-Cookie"), func(c string) bool { return strings.Contains(c, "session=") }),
		})
	}
	w.ResponseWriter.WriteHeader(status)
}

func (w *loggedWriter) Write(b []byte) (int, error) {
	if !w.written {
		w.WriteHeader(http.StatusOK)
	}
	return w.ResponseWriter.Write(b)
}

func (w *loggedWriter) Unwrap() http.ResponseWriter { return w.ResponseWriter }

// site is the application served anew, with a browser at it.
type site struct {
	t    *testing.T
	url  string
	log  *requestLog
	pipe *chrometest.Pipe
}

func open(t *testing.T) *site {
	t.Helper()
	reset()
	log, app := &requestLog{}, Handler()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		app.ServeHTTP(&loggedWriter{ResponseWriter: w, log: log, r: r}, r)
	}))
	t.Cleanup(func() {
		srv.CloseClientConnections()
		srv.Close()
		if t.Failed() {
			for _, r := range log.since(0) {
				t.Logf("%+v", r)
			}
		}
	})
	pipe, _ := chrometest.Start(t, 90*time.Second, nil, "--window-size=1000,800")
	return &site{t: t, url: srv.URL, log: log, pipe: pipe}
}

// window is a window of the browser. Its address tells its requests from
// those of the others.
type window struct {
	*site
	session, address string
}

// visitsKey is the key of the window's visits in its sessionStorage, which
// outlives its documents: "load" for a document, "navigate" and what it
// replaced (detail.swap) for a page shown in place, "refresh" for the page on
// screen fetched again. globalThis.failures are those its acts told of.
const visitsKey = "visits"

const recordVisits = `(() => {
	if (location.protocol !== "http:") return;
	const visit = (kind) => sessionStorage.setItem("` + visitsKey + `", JSON.stringify([...JSON.parse(sessionStorage.getItem("` + visitsKey + `") ?? "[]"), kind]));
	visit("load");
	document.addEventListener("templstack:navigate", ({ detail }) => visit(detail.refresh ? "refresh" : "navigate " + detail.swap));
	globalThis.failures = [];
	document.addEventListener("templstack:error", ({ detail }) => failures.push(detail.status + " " + detail.reason));
})();`

// window opens a window at address and waits until it shows account on a
// live connection.
func (s *site) window(address, account string) *window {
	s.t.Helper()
	var made struct {
		TargetID string `json:"targetId"`
	}
	json.Unmarshal(s.pipe.Call(s.t, "", "Target.createTarget", map[string]any{"url": "about:blank", "newWindow": true}), &made)
	var attached struct {
		SessionID string `json:"sessionId"`
	}
	json.Unmarshal(s.pipe.Call(s.t, "", "Target.attachToTarget", map[string]any{"targetId": made.TargetID, "flatten": true}), &attached)
	if attached.SessionID == "" {
		s.t.Fatal("no session for the new window")
	}
	w := &window{site: s, session: attached.SessionID, address: s.url + address}
	uncaught.Record(s.t, s.pipe, w.session)
	s.t.Cleanup(func() { uncaught.CheckPage(s.t, s.pipe, w.session) })
	s.pipe.Call(s.t, w.session, "Page.addScriptToEvaluateOnNewDocument", map[string]any{"source": recordVisits})
	s.pipe.Call(s.t, w.session, "Page.navigate", map[string]any{"url": w.address})
	w.waitFor(`document.documentElement.dataset.templstack === "ready" && document.documentElement.dataset.templstackLive === "open" && ` + shows(account))
	return w
}

func (w *window) evaluate(expression string) string {
	w.t.Helper()
	return w.pipe.Evaluate(w.t, w.session, expression)
}

// waitFor waits up to 10 s (testscale) for condition, through the load of
// another document.
func (w *window) waitFor(condition string) {
	w.t.Helper()
	check := `(() => { try { return Boolean(` + condition + `); } catch { return false; } })()`
	limit := testscale.Limit(10 * time.Second)
	for start := time.Now(); ; time.Sleep(25 * time.Millisecond) {
		result, err := w.pipe.Ask(w.session, "Runtime.evaluate", map[string]any{"expression": check, "returnByValue": true})
		if err == nil && strings.Contains(string(result), `"value":true`) {
			return
		}
		if time.Since(start) > limit {
			w.t.Fatalf("waited %v for %s (%v)", limit, condition, err)
		}
	}
}

// point moves the mouse to the middle of the element of selector and
// returns where that is.
func (w *window) point(selector string) map[string]any {
	w.t.Helper()
	var at []float64
	box := w.evaluate(`(() => { const r = document.querySelector(` + strconv.Quote(selector) + `).getBoundingClientRect(); return [r.x + r.width / 2, r.y + r.height / 2]; })()`)
	if err := json.Unmarshal([]byte(box), &at); err != nil || len(at) != 2 {
		w.t.Fatalf("%s: %s %v", selector, box, err)
	}
	w.pipe.Call(w.t, w.session, "Input.dispatchMouseEvent", map[string]any{"type": "mouseMoved", "x": at[0], "y": at[1]})
	return map[string]any{"x": at[0], "y": at[1], "button": "left", "clickCount": 1}
}

func (w *window) click(selector string) {
	w.t.Helper()
	mouse := w.point(selector)
	for _, kind := range []string{"mousePressed", "mouseReleased"} {
		mouse["type"] = kind
		w.pipe.Call(w.t, w.session, "Input.dispatchMouseEvent", mouse)
	}
}

// enter types text into the element of selector, as a person does.
func (w *window) enter(selector, text string) {
	w.t.Helper()
	w.click(selector)
	w.pipe.Call(w.t, w.session, "Input.insertText", map[string]any{"text": text})
	w.waitFor(value(selector, text))
}

// visits returns what the window showed since watch, as JSON.
func (w *window) visits() string {
	w.t.Helper()
	return w.evaluate(`JSON.parse(sessionStorage.getItem("` + visitsKey + `") ?? "[]")`)
}

// clickThrough clicks selector, which shows a page in place, and waits for
// that page, bound, to show account.
func (w *window) clickThrough(selector, account string) {
	w.t.Helper()
	w.follow(selector)
	w.waitFor(shows(account))
}

// follow clicks selector, which shows a page in place, and waits for it.
func (w *window) follow(selector string) {
	w.t.Helper()
	before := strings.Count(w.visits(), `"`)
	w.click(selector)
	w.waitFor(`sessionStorage.getItem("` + visitsKey + `").split('"').length - 1 > ` + strconv.Itoa(before))
}

// watch forgets the window's visits so far and returns the first request to
// count from.
func (w *window) watch() (from int) {
	w.t.Helper()
	w.evaluate(`sessionStorage.removeItem("` + visitsKey + `")`)
	return w.log.len()
}

// await waits for the answer to a request of the window, since the first
// from, whose line holds part.
func (w *window) await(from int, part string) request {
	w.t.Helper()
	return w.awaitThat(from, part, func(r request) bool { return strings.Contains(r.line, part) })
}

func (w *window) awaitThat(from int, what string, is func(request) bool) request {
	w.t.Helper()
	limit := testscale.Limit(10 * time.Second)
	for start := time.Now(); time.Since(start) < limit; time.Sleep(10 * time.Millisecond) {
		for _, r := range w.log.since(from) {
			if r.page == w.address && is(r) {
				return r
			}
		}
	}
	w.t.Fatalf("waited %v for a request of the window: %s", limit, what)
	return request{}
}

// tag returns the tag of the visitor the window's requests name now.
func (w *window) tag() string {
	w.t.Helper()
	return w.await(w.log.len(), "shard/visitor.polled").tag
}

// settle waits until the window has asked for its polling shard twice more:
// the second time it knows the answer to all that came before the first.
func (w *window) settle() {
	w.t.Helper()
	from, polls := w.log.len(), 0
	limit := testscale.Limit(15 * time.Second)
	for start := time.Now(); time.Since(start) < limit; time.Sleep(10 * time.Millisecond) {
		polls = 0
		for _, r := range w.log.since(from) {
			if r.page == w.address && strings.Contains(r.line, "shard/visitor.polled") {
				polls++
			}
		}
		if polls >= 2 {
			return
		}
	}
	w.t.Fatalf("the window polled %d times in %v, want 2", polls, limit)
}

// stayed fails the test unless the window, since watch gave from, showed
// what visits says and no other page, by itself or not, asked the server for
// the pages fetched alone, and is still at its address. A navigation that an
// answer so far asks for has come by then (settle).
func (w *window) stayed(from int, visits, fetched []string) {
	w.t.Helper()
	w.settle()
	want, _ := json.Marshal(append([]string{}, visits...))
	if got := w.visits(); got != string(want) {
		w.t.Errorf("the window showed %s, want %s", got, want)
	}
	if got := w.evaluate(`location.href`); got != strconv.Quote(w.address) {
		w.t.Errorf("the window is at %s, want %s", got, w.address)
	}
	var pages []string
	for _, r := range w.log.since(from) {
		if r.page == w.address && strings.HasPrefix(r.line, "GET ") && !strings.HasPrefix(r.line, "GET /_templstack/") {
			pages = append(pages, fmt.Sprintf("%s %d prefetch=%t", r.line, r.status, r.prefetch))
		}
	}
	if !slices.Equal(pages, fetched) {
		w.t.Errorf("the window asked for the pages %q, want %q", pages, fetched)
	}
}

// marked is the condition of a page marked as another visitor's.
const marked = `document.documentElement.dataset.templstackSession === "changed"`

// unmarked is the condition of a page without any word on its session.
const unmarked = `!("templstackSession" in document.documentElement.dataset)`

// shows is the condition of a page whose live shard names account.
func shows(account string) string { return text("#who", account) }

func text(selector, want string) string {
	return `document.querySelector(` + strconv.Quote(selector) + `).textContent.trim() === ` + strconv.Quote(want)
}

func value(selector, want string) string {
	return `document.querySelector(` + strconv.Quote(selector) + `).value === ` + strconv.Quote(want)
}

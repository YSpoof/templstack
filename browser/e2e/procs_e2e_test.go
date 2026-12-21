//go:build e2e

package e2e_test

import (
	_ "embed"
	"encoding/json/v2"
	"html"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/yspoof/templstack/ui"
	"github.com/yspoof/templstack/ui/gen"
)

//go:embed procsE2e.js
var procsDriver string

// procsKey is the script key of the procedure pages' expression table.
const procsKey = "e2e9c0de"

// procsExpressions is the table; the comment on each line gives its index.
const procsExpressions = `[` +
	`[(n, p) => async () => { n.set((await p.call())); }, ["si", "p"]],` + // 0: pay
	`[(n) => n.get(), ["si"]],` + // 1: an int as text
	`[(s, p) => async (e) => { s.set((await p.call(e.value()))); }, ["st", "p"]],` + // 2: search
	`[(s) => s.get(), ["st"]],` + // 3: a string as text
	`[(msg) => (e) => { msg.set(e.detail()); }, ["st"]],` + // 4: keeps the detail
	`[() => (e$) => { $.dispatch(e$, "todo:saved", "7"); }, []],` + // 5: dispatches
	`[(s, p) => async () => { let r = (await p.call()); s.set(((s.get() + "|") + String(r))); }, ["st", "p"]],` + // 6: appends a result
	`[(p) => p.failed(), ["p"]]` + // 7: p.Failed()
	`]`

// payRuns counts the runs of e2eProcs.pay on the server.
var payRuns atomic.Int64

// The calls of e2eProcs.queue: under way now, at most at once, in all.
var queueRunning, queueMax, queueCalls atomic.Int64

// limitCancelled tells whether e2eProcs.slow saw its request's context
// cancelled.
var limitCancelled atomic.Bool

// resetProcsCounters starts a run from zero: the procedures are registered
// once per process, so their counters outlive a run under -count.
func resetProcsCounters() {
	for _, counter := range []*atomic.Int64{&payRuns, &queueRunning, &queueMax, &queueCalls} {
		counter.Store(0)
	}
}

var (
	// The payment takes a moment, so the second click comes while it is
	// under way.
	_ = ui.NewProc0("e2eProcs.pay", func(cx *ui.Cx) int {
		n := payRuns.Add(1)
		time.Sleep(300 * time.Millisecond)
		return int(n)
	}, ui.Drop)
	// The search for "a" answers after the one for "ab": with overlapping
	// calls its late answer would win.
	_ = ui.NewProc1("e2eProcs.search", func(cx *ui.Cx, q string) string {
		if q == "a" {
			time.Sleep(400 * time.Millisecond)
		}
		return strings.ToUpper(q)
	}, ui.Latest)
	// The save emits a toast whose text holds markup, which must show as
	// text.
	_ = ui.NewProc0("e2eProcs.save", func(cx *ui.Cx) int {
		cx.Emit("app:toast", "saved <b>ok</b>")
		return 1
	})
	// Queued calls run one after another: never two at once.
	_ = ui.NewProc0("e2eProcs.queue", func(cx *ui.Cx) int {
		n := queueRunning.Add(1)
		for m := queueMax.Load(); n > m && !queueMax.CompareAndSwap(m, n); m = queueMax.Load() {
		}
		time.Sleep(100 * time.Millisecond)
		queueRunning.Add(-1)
		return int(queueCalls.Add(1))
	}, ui.Queue)
	// A call past its 300 ms limit: the browser aborts the request, which
	// cancels the function's context.
	_ = ui.NewProc0("e2eProcs.slow", func(cx *ui.Cx) int {
		select {
		case <-cx.Context().Done():
			limitCancelled.Store(true)
		case <-time.After(5 * time.Second):
		}
		return 1
	}, ui.TimeLimit(300*time.Millisecond))
	// A sign-in that greets the visitor on the page it redirects to.
	_ = ui.NewProc0("e2eProcs.signin", func(cx *ui.Cx) int {
		cx.Emit("app:toast", "welcome")
		cx.Redirect("/welcome")
		return 0
	})
)

// procsMarker writes data-ts-KEY.INDEX="TOKEN KIND NAME PAYLOAD".
func procsMarker(index, kind, name, payload string) string {
	return ` data-ts-` + procsKey + `.` + index + `="` + html.EscapeString(pageToken+" "+kind+" "+name+" "+payload) + `"`
}

// procsText writes a reactive text of the table.
func procsText(index, payload, text string) string {
	return `<!--ts$ ` + pageToken + ` ` + procsKey + `.` + index + ` ` + payload + `-->` + text + `<!--/ts$ ` + pageToken + `-->`
}

// procsHead is the head both pages share: the same build and head digest,
// so the redirect to /welcome is shown in place.
func procsHead(title string) string {
	return `<!DOCTYPE html><html lang="en"><head><meta charset="utf-8"><title>` + title + `</title>` +
		`<script src="/e2e/recorder.js"></script>` +
		`<script type="module" src="` + ui.AssetsPath + `runtime.js" data-templstack-token="` + pageToken +
		`" data-templstack-build="procs1" data-templstack-head="procshead1"></script></head><body>`
}

// procsWelcome shows the toast its window handler receives.
var procsWelcome = procsHead("Welcome") +
	`<div id="welcome"` + procsMarker("4", "w", "app:toast", `[[1,"t",""]]`) + `>` + procsText("3", `[[1,"t",""]]`, "") + `</div></body></html>`

var procsPage = procsHead("Procedures") +
	`<button id="pay"` + procsMarker("0", "e", "click", `[[0,"i","0"],["e2eProcs.pay","drop"]]`) + `>pay</button>` +
	`<span id="paid">` + procsText("1", `[[0,"i","0"]]`, "0") + `</span>` +
	`<input id="search"` + procsMarker("2", "e", "input", `[[1,"t",""],["e2eProcs.search","latest"]]`) + `>` +
	`<span id="found">` + procsText("3", `[[1,"t",""]]`, "") + `</span>` +
	`<button id="save"` + procsMarker("0", "e", "click", `[[2,"i","0"],"e2eProcs.save"]`) + `>save</button>` +
	`<div id="toast"` + procsMarker("4", "w", "app:toast", `[[3,"t",""]]`) + `>` + procsText("3", `[[3,"t",""]]`, "") + `</div>` +
	`<ul id="list"` + procsMarker("4", "e", "todo:saved", `[[4,"t",""]]`) + `><li><button id="child"` + procsMarker("5", "e", "click", `[]`) + `>child</button></li></ul>` +
	`<span id="last">` + procsText("3", `[[4,"t",""]]`, "") + `</span>` +
	`<button id="queue"` + procsMarker("6", "e", "click", `[[5,"t",""],["e2eProcs.queue","queue"]]`) + `>queue</button>` +
	`<span id="queued">` + procsText("3", `[[5,"t",""]]`, "") + `</span>` +
	`<button id="signin"` + procsMarker("0", "e", "click", `[[6,"i","0"],"e2eProcs.signin"]`) + `>sign in</button>` +
	`<script type="module" src="/e2e/procs.js"></script></body></html>`

// procsLimit holds a call of e2eProcs.slow, whose entry carries its limit,
// its result and its Failed().
var procsLimit = procsHead("Limit") +
	`<button id="slow"` + procsMarker("0", "e", "click", `[[7,"i","0"],["e2eProcs.slow","overlap",300]]`) + `>slow</button>` +
	`<span id="slowResult">` + procsText("1", `[[7,"i","0"]]`, "0") + `</span>` +
	`<span id="slowFailed">` + procsText("7", `[["e2eProcs.slow","overlap",300]]`, "") + `</span></body></html>`

func procsServer() http.Handler {
	mux := http.NewServeMux()
	script := func(body string) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
			w.Write([]byte(body))
		}
	}
	mux.Handle(ui.AssetsPath, anyBuild(ui.Assets()))
	mux.Handle("/e2e/recorder.js", script(recorder))
	mux.Handle("/e2e/procs.js", script(procsDriver))
	mux.HandleFunc("/e2e/payRuns", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(strconv.FormatInt(payRuns.Load(), 10)))
	})
	mux.HandleFunc("/e2e/queueMax", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(strconv.FormatInt(queueMax.Load(), 10)))
	})
	mux.HandleFunc("/e2e/limitCancelled", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(strconv.FormatBool(limitCancelled.Load())))
	})
	mux.Handle(ui.AssetsPath+"pages.js", script(`export default ["/","/welcome"];`))
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		pages := map[string]string{"/": procsPage, "/welcome": procsWelcome, "/limit": procsLimit}
		page, ok := pages[r.URL.Path]
		if !ok {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("X-Templstack-Page", "procs1")
		w.Write([]byte(page))
	})
	return mux
}

// Scenarios "Dropped double click", "Replaced search", "Queued saves",
// "Toast on the window", "After a redirect" and "Event to a parent" in a
// browser.
func TestProcedurePoliciesInTheBrowser(t *testing.T) {
	gen.RegisterScript(procsKey, procsExpressions)
	resetProcsCounters()
	srv := httptest.NewServer(procsServer())
	defer srv.Close()

	seen := reactiveDump(t, srv.URL+"/")
	want := map[string]any{
		"ready": true,
		// Two clicks, one run, its result shown.
		"paid": "1", "payRuns": "1",
		// "a" then "ab": the late answer for "a" is ignored.
		"found": "AB",
		// The toast a procedure emitted, shown as text by a window handler.
		"toast": "saved <b>ok</b>", "toastMarkup": false,
		// An event dispatched by a button, read by its list.
		"last": "7",
		// Three queued calls, one at a time, answered in order.
		"queued": "|1|2|3", "queueMax": "1",
		// A sign-in redirects in place, and the destination's window
		// handler shows the event the procedure emitted.
		"inPlace": true, "welcome": "welcome",
		"errors": []any{},
	}
	if !reflect.DeepEqual(seen, want) {
		t.Errorf("saw %v, want %v", seen, want)
	}
}

// A call declared with ui.TimeLimit(300*time.Millisecond) whose function
// waits for its context: the page shows Failed() "timeout" and the
// error event, the handler stops at the call, and the server saw its
// context cancelled. Real time, over the DevTools Protocol: under
// --virtual-time-budget time stands still while a request is under way, so
// no limit could pass.
func TestProcedureTimeLimitInTheBrowser(t *testing.T) {
	gen.RegisterScript(procsKey, procsExpressions)
	limitCancelled.Store(false)
	srv := httptest.NewServer(procsServer())
	defer srv.Close()

	c, stop := openPage(t, srv.URL+"/limit")
	defer stop()
	got := c.evaluate(`(async () => {
  const wait = (ms) => { const { promise, resolve } = Promise.withResolvers(); setTimeout(resolve, ms); return promise; };
  const text = (selector) => document.querySelector(selector).textContent;
  const events = [];
  document.addEventListener("templstack:error", (e) => events.push(e.detail));
  const started = performance.now();
  document.querySelector("#slow").click();
  for (let i = 0; i < 300 && text("#slowFailed") === ""; i++) await wait(10);
  const elapsed = performance.now() - started;
  let cancelled = "false";
  for (let i = 0; i < 100 && cancelled !== "true"; i++) {
    cancelled = await (await fetch("/e2e/limitCancelled")).text();
    if (cancelled !== "true") await wait(20);
  }
  return { failed: text("#slowFailed"), result: text("#slowResult"), events, cancelled, inTime: elapsed >= 290 && elapsed < 3000 };
})()`)
	var seen map[string]any
	if err := json.Unmarshal([]byte(got), &seen); err != nil {
		t.Fatal(err)
	}
	want := map[string]any{
		"failed": "timeout", "result": "0", "cancelled": "true", "inTime": true,
		"events": []any{map[string]any{"kind": "procedure", "name": "e2eProcs.slow", "status": 0.0, "reason": "timeout"}},
	}
	if !reflect.DeepEqual(seen, want) {
		t.Errorf("saw %v, want %v", seen, want)
	}
}

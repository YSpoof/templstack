//go:build e2e

package e2e_test

import (
	"context"
	"encoding/json/v2"
	"html"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strconv"
	"sync/atomic"
	"testing"
	"time"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/internal/testscale"
	"github.com/yspoof/templstack/ui"
	"github.com/yspoof/templstack/ui/gen"
	"github.com/yspoof/templstack/ui/uitest"
)

// capKey is the script key of this test's hand-written expression table.
const capKey = "e2eca970"

// capExpressions is the table; the comment on each line gives its index.
const capExpressions = `[` +
	`[(p) => async () => { (await p.call()); }, ["p"]],` + // 0: a click calls p
	`[(p) => p.failed(), ["p"]]` + // 1: p.Failed()
	`]`

// capCancelled tells whether e2eCap.hang saw its request's context
// cancelled.
var capCancelled atomic.Bool

// e2eCap.hang has no declared limit and waits for its context.
var _ = ui.NewProc0("e2eCap.hang", func(cx *ui.Cx) int {
	select {
	case <-cx.Context().Done():
		capCancelled.Store(true)
	case <-time.After(testscale.Limit(10 * time.Second)):
	}
	return 1
})

// A call of a procedure declared without a time limit, made on a page
// rendered while uitest.CapTimeLimits(t, 300ms) is on: the page announces
// the cap, the runtime reads it once, and the call fails with
// Failed() "timeout" and the error event of status 0 after 300 ms, not the
// default 30 s; the server saw its context cancelled. Real time, over the
// DevTools Protocol (TestProcedureTimeLimitInTheBrowser).
func TestCappedTimeLimitInTheBrowser(t *testing.T) {
	gen.RegisterScript(capKey, capExpressions)
	capCancelled.Store(false)
	uitest.CapTimeLimits(t, 300*time.Millisecond)
	mux := http.NewServeMux()
	mux.Handle(ui.AssetsPath, ui.Assets())
	mux.HandleFunc("/e2e/recorder.js", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
		w.Write([]byte(recorder))
	})
	mux.HandleFunc("/e2e/capCancelled", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(strconv.FormatBool(capCancelled.Load())))
	})
	mux.Handle("/", ui.Page(func(r *http.Request) templ.Component {
		return inOrder(
			rawHTML(func(context.Context) string {
				return `<!DOCTYPE html><html lang="en"><head><meta charset="utf-8"><title>Cap</title><script src="/e2e/recorder.js"></script>`
			}),
			ui.Scripts(),
			rawHTML(func(ctx context.Context) string {
				return `</head><body><button id="hang" data-ts-` + capKey + `.0="` + html.EscapeString(render.From(ctx).Marker(`e click ["e2eCap.hang"]`)) + `">hang</button>` +
					`<span id="failed">` + render.CommentStart(ctx, "ts$", capKey+`.1 ["e2eCap.hang"]`) + render.CommentEnd(ctx, "ts$") + `</span></body></html>`
			}),
		)
	}))
	srv := httptest.NewServer(mux)
	defer srv.Close()

	c, stop := openPage(t, srv.URL+"/")
	defer stop()
	got := c.evaluate(`(async () => {
  const wait = (ms) => { const { promise, resolve } = Promise.withResolvers(); setTimeout(resolve, ms); return promise; };
  const text = (selector) => document.querySelector(selector).textContent;
  const events = [];
  document.addEventListener("templstack:error", (e) => events.push(e.detail));
  const started = performance.now();
  document.querySelector("#hang").click();
  for (let i = 0; i < 300 && text("#failed") === ""; i++) await wait(10);
  const elapsed = performance.now() - started;
  let cancelled = "false";
  for (let i = 0; i < 100 && cancelled !== "true"; i++) {
    cancelled = await (await fetch("/e2e/capCancelled")).text();
    if (cancelled !== "true") await wait(20);
  }
  return { failed: text("#failed"), events, cancelled, inTime: elapsed >= 290 && elapsed < 3000 };
})()`)
	var seen map[string]any
	if err := json.Unmarshal([]byte(got), &seen); err != nil {
		t.Fatal(err)
	}
	want := map[string]any{
		"failed": "timeout", "cancelled": "true", "inTime": true,
		"events": []any{map[string]any{"kind": "procedure", "name": "e2eCap.hang", "status": 0.0, "reason": "timeout"}},
	}
	if !reflect.DeepEqual(seen, want) {
		t.Errorf("saw %v, want %v", seen, want)
	}
}

//go:build e2e

package e2e_test

import (
	"context"
	"encoding/json/v2"
	"fmt"
	"html"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strconv"
	"sync/atomic"
	"testing"
	"time"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/internal/testscale"
	"github.com/yspoof/templstack/rx/ref"
	"github.com/yspoof/templstack/ui"
	"github.com/yspoof/templstack/ui/gen"
)

// limitsKey is the script key of this test's hand-written expression
// table.
const limitsKey = "e2e71a17"

// limitsExpressions is the table; the comment on each line gives its index.
const limitsExpressions = `[` +
	`[(s) => s.failed(), "h"],` + // 0: the shard's Failed()
	`[(f) => f.failed(), "F"],` + // 1: the form's Failed()
	`[(f) => String(f.pending()), "F"]` + // 2: the form's Pending()
	`]`

type limitsInput struct{ Title string }

var (
	// The shard's requests, and those whose context the browser cancelled.
	limitsShardAsked, limitsShardCancelled atomic.Int64
	// limitsSlow is deferred and polled; each of its requests waits for its
	// context, which the browser cancels at 300 ms.
	limitsSlow = ui.NewShard0("e2eLimits.slow", func() templ.Component {
		return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
			limitsShardAsked.Add(1)
			select {
			case <-ctx.Done():
				limitsShardCancelled.Add(1)
				return ctx.Err()
			case <-time.After(testscale.Limit(5 * time.Second)):
			}
			_, err := w.Write([]byte(`<p id="content">late</p>`))
			return err
		})
	}, ui.Every(time.Second), ui.TimeLimit(300*time.Millisecond))
	// The form's submissions; the first waits for its context.
	limitsSubmits, limitsFormCancelled atomic.Int64
	limitsSave                         = ui.NewForm("e2eLimits.save", func(cx *ui.Cx, in limitsInput) error {
		if limitsSubmits.Add(1) == 1 {
			select {
			case <-cx.Context().Done():
				limitsFormCancelled.Add(1)
			case <-time.After(testscale.Limit(5 * time.Second)):
			}
		}
		cx.Stay()
		return nil
	}, ui.TimeLimit(300*time.Millisecond))
)

// limitsPage holds the deferred shard and its Failed(), and the form with
// its Failed() and Pending().
func limitsPage() templ.Component {
	return inOrder(
		rawHTML(func(context.Context) string {
			return `<!DOCTYPE html><html lang="en"><head><meta charset="utf-8"><title>Limits</title><script src="/e2e/recorder.js"></script>`
		}),
		ui.Scripts(),
		rawHTML(func(context.Context) string { return `</head><body>` }),
		limitsSlow.Defer(rawHTML(func(context.Context) string { return `<p id="fallback">wait</p>` })),
		rawHTML(func(context.Context) string { return `<p id="shardFailed">` }),
		ref.TextRef(limitsKey+".0", "", limitsSlow),
		rawHTML(func(ctx context.Context) string {
			attrs := ""
			for _, kv := range ref.FormRef(ctx, limitsSave).Items() {
				attrs += fmt.Sprintf(` %s="%s"`, kv.Key, html.EscapeString(fmt.Sprint(kv.Value)))
			}
			return `</p><form` + attrs + `><input name="Title" value="x"><button id="send">Send</button></form><p id="formFailed">`
		}),
		ref.TextRef(limitsKey+".1", "", limitsSave),
		rawHTML(func(context.Context) string { return `</p><p id="formPending">` }),
		ref.TextRef(limitsKey+".2", "false", limitsSave),
		rawHTML(func(context.Context) string { return `</p></body></html>` }),
	)
}

// limitsServer serves the page, the runtime and the recorder.
func limitsServer() *httptest.Server {
	mux := http.NewServeMux()
	mux.Handle(ui.AssetsPath, ui.Assets())
	mux.HandleFunc("/e2e/recorder.js", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
		w.Write([]byte(recorder))
	})
	mux.HandleFunc("/e2e/counts", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(strconv.FormatInt(limitsShardAsked.Load(), 10) + " " + strconv.FormatInt(limitsShardCancelled.Load(), 10) + " " +
			strconv.FormatInt(limitsSubmits.Load(), 10) + " " + strconv.FormatInt(limitsFormCancelled.Load(), 10)))
	})
	mux.Handle("/", ui.Page(func(r *http.Request) templ.Component { return limitsPage() }))
	return httptest.NewServer(mux)
}

// A shard and a form declared with ui.TimeLimit(300*time.Millisecond)
// whose functions wait for their context: the shard fails with "timeout",
// its fallback stays and it polls again after the backoff; the form fails
// with "timeout", is not pending, and a second submit is answered. Real
// time, over the DevTools Protocol, as TestProcedureTimeLimitInTheBrowser:
// --dump-dom stands time still while a request is under way.
func TestShardAndFormTimeLimitsInTheBrowser(t *testing.T) {
	gen.RegisterScript(limitsKey, limitsExpressions)
	for _, n := range []*atomic.Int64{&limitsShardAsked, &limitsShardCancelled, &limitsSubmits, &limitsFormCancelled} {
		n.Store(0)
	}
	srv := limitsServer()
	defer srv.Close()

	c, stop := openPage(t, srv.URL+"/")
	defer stop()
	got := c.evaluate(`(async () => {
  const wait = (ms) => { const { promise, resolve } = Promise.withResolvers(); setTimeout(resolve, ms); return promise; };
  const text = (selector) => document.querySelector(selector)?.textContent ?? null;
  const counts = async () => (await (await fetch("/e2e/counts")).text()).split(" ").map(Number);
  const events = [];
  document.addEventListener("templstack:error", (e) => events.push(e.detail));
  for (let i = 0; i < 300 && text("#shardFailed") !== "timeout"; i++) await wait(10);
  const shard = { failed: text("#shardFailed"), fallback: text("#fallback") };
  for (let i = 0; i < 500 && (await counts())[0] < 2; i++) await wait(10);
  shard.polledAgain = (await counts())[0] >= 2;
  document.querySelector("#send").click();
  for (let i = 0; i < 300 && text("#formFailed") !== "timeout"; i++) await wait(10);
  const form = { failed: text("#formFailed"), pending: text("#formPending") };
  document.querySelector("#send").click();
  for (let i = 0; i < 300 && (text("#formFailed") !== "" || text("#formPending") !== "false"); i++) await wait(10);
  form.again = { failed: text("#formFailed"), pending: text("#formPending") };
  const [, shardCancelled, submits, formCancelled] = await counts();
  return { shard, form, shardCancelled: shardCancelled >= 1, submits, formCancelled, events: events.map((e) => e.kind + " " + e.reason) };
})()`)
	var seen map[string]any
	if err := json.Unmarshal([]byte(got), &seen); err != nil {
		t.Fatal(err)
	}
	// The shard's events: one per failed poll before the form's.
	events, _ := seen["events"].([]any)
	formAt := -1
	for i, e := range events {
		if e == "form timeout" {
			formAt = i
		}
	}
	if formAt < 1 || events[0] != "shard timeout" {
		t.Errorf("events %v: a shard's timeout first, then the form's", events)
	}
	delete(seen, "events")
	want := map[string]any{
		"shard":          map[string]any{"failed": "timeout", "fallback": "wait", "polledAgain": true},
		"form":           map[string]any{"failed": "timeout", "pending": "false", "again": map[string]any{"failed": "", "pending": "false"}},
		"shardCancelled": true, "submits": 2.0, "formCancelled": 1.0,
	}
	if !reflect.DeepEqual(seen, want) {
		t.Errorf("saw %v\nwant %v", seen, want)
	}
}

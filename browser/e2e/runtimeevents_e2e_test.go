//go:build e2e

package e2e_test

import (
	"context"
	_ "embed"
	"html"
	"net/http"
	"reflect"
	"strconv"
	"sync/atomic"
	"testing"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/ui"
	"github.com/yspoof/templstack/ui/gen"
)

//go:embed runtimeEventsE2e.js
var runtimeEventsDriver string

// runtimeEventsKey is the script key of this test's expression table.
const runtimeEventsKey = "e2e0e7e0"

// runtimeEventsExpressions: 0 refreshes the shard, 1 calls the procedure
// that fails.
const runtimeEventsExpressions = `[` +
	`[(s) => () => { s.refresh(); }, "h"],` +
	`[(p) => async () => { (await p.call()); }, "p"]` +
	`]`

var (
	runtimeEventsRenders atomic.Int64
	// runtimeEventsStamp shows how often it was rendered.
	runtimeEventsStamp = ui.NewShard0("e2eRuntimeEvents.stamp", func() templ.Component {
		n := strconv.FormatInt(runtimeEventsRenders.Add(1), 10)
		return rawHTML(func(ctx context.Context) string { return `<p id="stamp">` + n + `</p>` })
	})
	// runtimeEventsFailGate holds the failing call's answer until the
	// driver saw the busy mark.
	runtimeEventsFailGate atomic.Pointer[gate]
	// runtimeEventsFail fails once the driver saw the busy mark.
	runtimeEventsFail = ui.NewProc0("e2eRuntimeEvents.fail", func(cx *ui.Cx) bool {
		runtimeEventsFailGate.Load().wait()
		cx.Fail(http.StatusInternalServerError)
		return false
	})
)

// runtimeEventsPage has the two buttons, the shard, the runtime and the
// driver.
func runtimeEventsPage() templ.Component {
	return inOrder(
		rawHTML(func(ctx context.Context) string {
			return `<!DOCTYPE html><html lang="en"><head><meta charset="utf-8"><title>Runtime events</title><script src="/e2e/recorder.js"></script>`
		}),
		ui.Scripts(),
		rawHTML(func(ctx context.Context) string {
			marker := func(index, payload string) string {
				return ` data-ts-` + runtimeEventsKey + `.` + index + `="` + html.EscapeString(render.From(ctx).Marker("e click "+payload)) + `"`
			}
			return `</head><body><button id="refresh"` + marker("0", `["e2eRuntimeEvents.stamp"]`) + `>refresh</button>` +
				`<button id="fail"` + marker("1", `["e2eRuntimeEvents.fail"]`) + `>fail</button>`
		}),
		runtimeEventsStamp.Component(),
		rawHTML(func(ctx context.Context) string {
			return `<script type="module" src="/e2e/runtimeEvents.js"></script></body></html>`
		}),
	)
}

// TestRuntimeEventsInTheBrowser: a shard refresh dispatches one
// templstack:shard after its markup changed, with its elements; a slow call
// answered 500 shows data-templstack-busy, then dispatches one
// templstack:error.
func TestRuntimeEventsInTheBrowser(t *testing.T) {
	gen.RegisterScript(runtimeEventsKey, runtimeEventsExpressions)
	// The page's render is the first: the refresh shows stamp 2, also under
	// -count=2.
	runtimeEventsRenders.Store(0)
	fail := newGate()
	runtimeEventsFailGate.Store(fail)
	mux := http.NewServeMux()
	script := func(body string) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
			w.Write([]byte(body))
		}
	}
	mux.Handle(ui.AssetsPath, ui.Assets())
	mux.Handle("/e2e/recorder.js", script(recorder))
	mux.Handle("/e2e/runtimeEvents.js", script(runtimeEventsDriver))
	mux.HandleFunc("POST /e2e/releaseFail", fail.release)
	mux.Handle("GET /{$}", ui.Page(func(r *http.Request) templ.Component { return runtimeEventsPage() }))
	seen := realTimeResult(t, mux, "/")
	if fail.missed.Load() {
		t.Errorf("the driver did not release the failing call within %v", gateLimit)
	}
	want := map[string]any{
		"ready": true,
		// One event per refresh, on the document, after the new markup.
		"shards": []any{map[string]any{"name": "e2eRuntimeEvents.stamp", "instanceIsText": true, "stamp": "2", "elements": []any{"stamp:true"}, "bubbles": false, "cancelable": false}},
		// templstack:content follows it, with the same elements.
		"contents": []any{map[string]any{"cause": "shard", "afterShard": 1.0, "elements": []any{"stamp:true"}, "bubbles": false, "cancelable": false}},
		"errors":   []any{map[string]any{"kind": "procedure", "name": "e2eRuntimeEvents.fail", "status": 500.0, "reason": "status 500", "bubbles": false}},
		// The slow call shows data-templstack-busy, removed when it ends.
		"busyBefore": false, "busyShown": true, "busyAfter": false,
	}
	if !reflect.DeepEqual(seen, want) {
		t.Errorf("saw %v, want %v", seen, want)
	}
}

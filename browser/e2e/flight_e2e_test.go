//go:build e2e

package e2e_test

import (
	"context"
	_ "embed"
	"encoding/json/v2"
	"html"
	"net/http"
	"reflect"
	"strconv"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/ui"
	"github.com/yspoof/templstack/ui/gen"
)

//go:embed flightE2e.js
var flightDriver string

// flightKey is the script key of this test's hand-written expression table.
const flightKey = "e2ef1170"

// flightExpressions is the table; the comment on each line gives its index.
const flightExpressions = `[` +
	// func() { msg.Set(toggle.Call()); done.Set(true); log.Call(); after.Set(true) },
	// with waits for values already settled before log.Call()
	`[(msg, done, toggle, log, after) => async () => { msg.set((await toggle.call())); done.set(true); for (let i = 0; i < 20; i++) await null; (await log.call()); after.set(true); }, ["st", "sb", "p", "p", "sb"]],` + // 0
	`[(v) => String(v.get()), ["st"]],` + // 1: a string as text
	`[(v) => String(v.get()), ["sb"]]` + // 2: a bool as text
	`]`

var (
	// flightRenders stamps the list's renders; flightCalls records the
	// procedures the server ran, in order.
	flightRenders atomic.Int64
	flightMu      sync.Mutex
	flightCalls   []string

	// flightList shows its stamp and, in its first render only, the button
	// whose handler calls toggle: the content that replaces it holds no
	// marker of the signals outside.
	flightList = ui.NewShard0("e2eFlight.list", func() templ.Component {
		n := flightRenders.Add(1)
		return rawHTML(func(ctx context.Context) string {
			out := `<p id="stamp">` + strconv.FormatInt(n, 10) + `</p>`
			if n == 1 { // the page's render
				payload := `[[0,"t",""],[1,"b",false],["e2eFlight.toggle","overlap",["e2eFlight.list"]],"e2eFlight.log",[2,"b",false]]`
				out += `<button id="toggle" data-ts-` + flightKey + `.0="` + html.EscapeString(render.From(ctx).Marker("e click "+payload)) + `">toggle</button>`
			}
			return out
		})
	})
	_ = ui.NewProc0("e2eFlight.toggle", func(cx *ui.Cx) string {
		flightRecord("toggle")
		cx.Refresh(flightList)
		return "ok"
	}, ui.Refreshes(flightList))
	_ = ui.NewProc0("e2eFlight.log", func(cx *ui.Cx) bool {
		flightRecord("log")
		return true
	})
)

func flightRecord(name string) {
	flightMu.Lock()
	defer flightMu.Unlock()
	flightCalls = append(flightCalls, name)
}

// flightText writes a reactive text of the table, index 1 or 2, of the
// signal entry.
func flightText(id, index, entry, fallback string) templ.Component {
	return rawHTML(func(ctx context.Context) string {
		return `<span id="` + id + `">` + render.CommentStart(ctx, "ts$", flightKey+"."+index+" [["+entry+"]]") + fallback + render.CommentEnd(ctx, "ts$") + `</span>`
	})
}

// TestHandlerInsideTheRefreshedShard: a handler inside the list calls a
// procedure that refreshes the list in its own answer. The statements after
// the call, up to the next call, run before the list's new content lands:
// msg and done, outside the list, are set; the second call is sent, and the
// statement after it runs when it answers, though the list rendered again
// (handler-runs-to-its-end).
func TestHandlerInsideTheRefreshedShard(t *testing.T) {
	gen.RegisterScript(flightKey, flightExpressions)
	flightRenders.Store(0)
	flightMu.Lock()
	flightCalls = nil
	flightMu.Unlock()
	mux := http.NewServeMux()
	mux.Handle(ui.AssetsPath, ui.Assets())
	script := func(body string) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
			w.Write([]byte(body))
		}
	}
	mux.Handle("/e2e/recorder.js", script(recorder))
	mux.Handle("/e2e/flight.js", script(flightDriver))
	mux.HandleFunc("/e2e/calls", func(w http.ResponseWriter, r *http.Request) {
		flightMu.Lock()
		defer flightMu.Unlock()
		body, _ := json.Marshal(append([]string{}, flightCalls...))
		w.Write(body)
	})
	mux.Handle("/", ui.Page(func(r *http.Request) templ.Component {
		return inOrder(
			rawHTML(func(context.Context) string {
				return `<!DOCTYPE html><html lang="en"><head><meta charset="utf-8"><title>Flight</title><script src="/e2e/recorder.js"></script>`
			}),
			ui.Scripts(),
			rawHTML(func(context.Context) string { return `</head><body>` }),
			flightText("msg", "1", `0,"t",""`, ""),
			flightText("done", "2", `1,"b",false`, "false"),
			flightText("after", "2", `2,"b",false`, "false"),
			flightList.Component(),
			rawHTML(func(context.Context) string {
				return `<script type="module" src="/e2e/flight.js"></script></body></html>`
			}),
		)
	}))
	seen := realTimeResult(t, mux, "/")
	want := map[string]any{
		"ready": true, "stamp": "1", "rendered": true, "msg": "ok", "done": "true", "after": "true",
		"calls": []any{"toggle", "log"}, "errors": []any{},
	}
	if !reflect.DeepEqual(seen, want) {
		t.Errorf("saw %v\nwant %v", seen, want)
	}
}

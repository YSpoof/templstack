//go:build e2e

package e2e_test

import (
	"context"
	_ "embed"
	"fmt"
	"html"
	"net/http"
	"reflect"
	"sync/atomic"
	"testing"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/ui"
	"github.com/yspoof/templstack/ui/gen"
)

//go:embed staleE2e.js
var staleDriver string

// staleKey is the script key of this test's expression table.
const staleKey = "e2e57a1e"

// staleExpressions: 0 calls the procedure that changes the server's build,
// 1 calls the one the stale page calls.
const staleExpressions = `[` +
	`[(p) => async () => { (await p.call()); }, "p"],` +
	`[(p) => async () => { (await p.call()); }, "p"]` +
	`]`

var (
	stalePings atomic.Int64
	staleBumps atomic.Int64
	// staleBump registers a new expression table, which changes exprs.js and
	// with it the server's build, as a deploy would.
	staleBump = ui.NewProc0("e2eStale.bump", func(cx *ui.Cx) bool {
		gen.RegisterScript(fmt.Sprintf("e2e57b%02x", staleBumps.Add(1)), `[]`)
		return true
	})
	stalePing = ui.NewProc0("e2eStale.ping", func(cx *ui.Cx) bool { stalePings.Add(1); return true })
)

// stalePage has the two buttons, the runtime and the driver.
func stalePage() templ.Component {
	return inOrder(
		rawHTML(func(ctx context.Context) string {
			return `<!DOCTYPE html><html lang="en"><head><meta charset="utf-8"><title>Stale</title><script src="/e2e/recorder.js"></script>`
		}),
		ui.Scripts(),
		rawHTML(func(ctx context.Context) string {
			marker := func(index, payload string) string {
				return ` data-ts-` + staleKey + `.` + index + `="` + html.EscapeString(render.From(ctx).Marker("e click "+payload)) + `"`
			}
			return `</head><body><button id="bump"` + marker("0", `["e2eStale.bump"]`) + `>bump</button>` +
				`<button id="ping"` + marker("1", `["e2eStale.ping"]`) + `>ping</button>` +
				`<script type="module" src="/e2e/stale.js"></script></body></html>`
		}),
	)
}

// TestStalePageReloadsOnce: after the server's build changed, the page's
// next call is answered 412 and the page reloads, once; the call of the
// reloaded page is served.
func TestStalePageReloadsOnce(t *testing.T) {
	gen.RegisterScript(staleKey, staleExpressions)
	// A repeated run (-count) counts its own calls.
	stalePings.Store(0)
	mux := http.NewServeMux()
	script := func(body string) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
			w.Write([]byte(body))
		}
	}
	mux.Handle(ui.AssetsPath, ui.Assets())
	mux.Handle("/e2e/recorder.js", script(recorder))
	mux.Handle("/e2e/stale.js", script(staleDriver))
	mux.HandleFunc("/e2e/pings", func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, stalePings.Load()) })
	mux.Handle("GET /{$}", ui.Page(func(r *http.Request) templ.Component { return stalePage() }))
	seen := realTimeResult(t, mux, "/")
	want := map[string]any{
		"loads": 2.0, "newBuild": true,
		// The stale page's call never ran; the reloaded page's did.
		"pingsBefore": 0.0, "pingsAfter": 1.0,
		"loadsAtEnd": 2.0, "errors": []any{},
	}
	if !reflect.DeepEqual(seen, want) {
		t.Errorf("saw %v, want %v", seen, want)
	}
}

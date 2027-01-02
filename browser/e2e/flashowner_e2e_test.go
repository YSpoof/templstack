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
	"time"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/internal/testscale"
	"github.com/yspoof/templstack/rx/ref"
	"github.com/yspoof/templstack/ui"
	"github.com/yspoof/templstack/ui/gen"
)

//go:embed flashOwnerE2e.js
var flashOwnerDriver string

// flashOwnerKey is the script key of this test's hand-written expression
// table.
const flashOwnerKey = "e2ef1a50"

// flashOwnerExpressions is the table; the comment on each line gives its
// index.
const flashOwnerExpressions = `[` +
	`[(p) => async () => { await p.call(); globalThis.e2eResumed = true; }, ["p"]],` + // 0: the save button
	`[(x) => () => { x.refresh(); }, "h"],` + // 1: the refresh button
	`[(p) => String(p.pending()), ["p"]]` + // 2: pending text
	`]`

var (
	// flashOwnerGate holds the procedure's answer until the driver saw the
	// shard rendered again; flashOwnerHeld tells whether it gave up after
	// 10 seconds (testscale) instead.
	flashOwnerGate atomic.Pointer[chan struct{}]
	flashOwnerHeld atomic.Bool
	flashOwnerSave = ui.NewProc0("e2eFlashOwner.save", func(cx *ui.Cx) int {
		select {
		case <-*flashOwnerGate.Load():
		case <-time.After(testscale.Limit(10 * time.Second)):
			flashOwnerHeld.Store(true)
		}
		ui.Flash(cx, "success", "Saved")
		cx.Emit("app:saved", "1")
		return 1
	})
	flashOwnerRenders atomic.Int64
	// flashOwnerBox holds the save button and a stamp of the render,
	// rendered again by the refresh button.
	flashOwnerBox = ui.NewShard0("e2eFlashOwner.box", func() templ.Component {
		n := strconv.FormatInt(flashOwnerRenders.Add(1), 10)
		return rawHTML(func(ctx context.Context) string {
			marker := render.From(ctx).Marker(`e click ["e2eFlashOwner.save"]`)
			return `<button id="save" data-ts-` + flashOwnerKey + `.0="` + html.EscapeString(marker) + `">S</button><p id="stamp">` + n + `</p>`
		})
	})
)

// flashOwnerPage has the refresh button, the shard, a pending text outside
// it and the driver.
func flashOwnerPage() templ.Component {
	return inOrder(
		rawHTML(func(context.Context) string {
			return `<!DOCTYPE html><html lang="en"><head><meta charset="utf-8"><title>Flash of a released handler</title><script src="/e2e/recorder.js"></script>`
		}),
		ui.Scripts(),
		rawHTML(func(ctx context.Context) string {
			refresh := render.From(ctx).Marker(`e click ["e2eFlashOwner.box"]`)
			return `</head><body><button id="refresh" data-ts-` + flashOwnerKey + `.1="` + html.EscapeString(refresh) + `">R</button><p id="pending">`
		}),
		ref.TextRef(flashOwnerKey+".2", "false", flashOwnerSave),
		rawHTML(func(context.Context) string { return `</p>` }),
		flashOwnerBox.Component(),
		rawHTML(func(context.Context) string {
			return `<script type="module" src="/e2e/flashOwner.js"></script></body></html>`
		}),
	)
}

// TestFlashOfHandlerReleasedByRender: a button in a shard calls a slow
// procedure that flashes and emits; the shard renders again before the
// answer, which releases the handler's part of the page. The page gets
// templstack:flash and the emitted event, and the handler resumes after
// them: its run belongs to the page (handler-runs-to-its-end).
func TestFlashOfHandlerReleasedByRender(t *testing.T) {
	gen.RegisterScript(flashOwnerKey, flashOwnerExpressions)
	flashOwnerRenders.Store(0)
	flashOwnerHeld.Store(false)
	gate := make(chan struct{})
	flashOwnerGate.Store(&gate)
	mux := http.NewServeMux()
	mux.HandleFunc("POST /e2e/sampled", func(w http.ResponseWriter, r *http.Request) { close(gate) })
	mux.Handle(ui.AssetsPath, ui.Assets())
	mux.HandleFunc("/e2e/recorder.js", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
		w.Write([]byte(recorder))
	})
	mux.HandleFunc("/e2e/flashOwner.js", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
		w.Write([]byte(flashOwnerDriver))
	})
	mux.Handle("/", ui.Page(func(r *http.Request) templ.Component { return flashOwnerPage() }))
	seen := realTimeResult(t, mux, "/")
	want := map[string]any{
		"ready": true, "pending": true, "rendered": true,
		"flashes": []any{map[string]any{"kind": "success", "text": "Saved"}},
		"events":  []any{"1"},
		"resumed": true, "pendingAfter": "false",
		"errors": []any{},
	}
	if !reflect.DeepEqual(seen, want) {
		t.Errorf("saw %v\nwant %v", seen, want)
	}
	if flashOwnerHeld.Load() {
		t.Errorf("the driver did not report the render within %v", testscale.Limit(10*time.Second))
	}
}

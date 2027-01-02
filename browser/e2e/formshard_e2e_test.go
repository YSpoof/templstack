//go:build e2e

package e2e_test

import (
	"context"
	_ "embed"
	"fmt"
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

//go:embed formShardE2e.js
var formShardDriver string

// formShardKey is the script key of this test's hand-written expression
// table.
const formShardKey = "e2e0f5a0"

// formShardExpressions is the table; the comment on each line gives its
// index.
const formShardExpressions = `[` +
	`[(f) => String(f.pending()), "F"],` + // 0
	`[(x) => () => { x.refresh(); }, "h"]` + // 1: the refresh button
	`]`

type formShardInput struct{ Title string }

var (
	// formShardGate holds the form's answer until the driver reported that
	// it sampled the shard's new content; formShardHeld tells whether it
	// gave up after 10 seconds (testscale) instead.
	formShardGate atomic.Pointer[chan struct{}]
	formShardHeld atomic.Bool
	formShardSave = ui.NewForm("e2eFormShard.save", func(cx *ui.Cx, in formShardInput) error {
		select {
		case <-*formShardGate.Load():
		case <-time.After(testscale.Limit(10 * time.Second)):
			formShardHeld.Store(true)
		}
		cx.Stay()
		return nil
	})
	formShardRenders atomic.Int64
	// formShardBox holds the form, its pending text and a stamp of the
	// render, rendered again by the refresh button.
	formShardBox = ui.NewShard0("e2eFormShard.box", func() templ.Component {
		n := strconv.FormatInt(formShardRenders.Add(1), 10)
		return inOrder(
			rawHTML(func(ctx context.Context) string {
				attrs := ""
				for _, kv := range ref.FormRef(ctx, formShardSave).Items() {
					attrs += fmt.Sprintf(` %s="%s"`, kv.Key, html.EscapeString(fmt.Sprint(kv.Value)))
				}
				return `<form` + attrs + `><input name="Title" value="x"><button id="send">Send</button></form><p id="stamp">` + n + `</p><p id="inside">`
			}),
			ref.TextRef(formShardKey+".0", "false", formShardSave),
			rawHTML(func(context.Context) string { return `</p>` }),
		)
	})
)

// formShardPage has the refresh button, the shard, a pending text outside
// it and the driver.
func formShardPage() templ.Component {
	return inOrder(
		rawHTML(func(context.Context) string {
			return `<!DOCTYPE html><html lang="en"><head><meta charset="utf-8"><title>Form in a shard</title><script src="/e2e/recorder.js"></script>`
		}),
		ui.Scripts(),
		rawHTML(func(ctx context.Context) string {
			marker := render.From(ctx).Marker(`e click ["e2eFormShard.box"]`)
			return `</head><body><button id="refresh" data-ts-` + formShardKey + `.1="` + html.EscapeString(marker) + `">R</button>`
		}),
		formShardBox.Component(),
		rawHTML(func(context.Context) string { return `<p id="outside">` }),
		ref.TextRef(formShardKey+".0", "false", formShardSave),
		rawHTML(func(context.Context) string {
			return `</p><script type="module" src="/e2e/formShard.js"></script></body></html>`
		}),
	)
}

// TestFormPendingInShardRenderedAgain: a shard renders again while its form
// is being sent, whose answer waits for the driver's samples; the pending
// text of the new content reads true until the answer, as the one outside
// the shard does.
func TestFormPendingInShardRenderedAgain(t *testing.T) {
	gen.RegisterScript(formShardKey, formShardExpressions)
	formShardRenders.Store(0)
	formShardHeld.Store(false)
	gate := make(chan struct{})
	formShardGate.Store(&gate)
	mux := http.NewServeMux()
	mux.HandleFunc("POST /e2e/sampled", func(w http.ResponseWriter, r *http.Request) { close(gate) })
	mux.Handle(ui.AssetsPath, ui.Assets())
	mux.HandleFunc("/e2e/recorder.js", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
		w.Write([]byte(recorder))
	})
	mux.HandleFunc("/e2e/formShard.js", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
		w.Write([]byte(formShardDriver))
	})
	mux.Handle("/", ui.Page(func(r *http.Request) templ.Component { return formShardPage() }))
	seen := realTimeResult(t, mux, "/")
	want := map[string]any{
		"ready": true, "pendingBefore": "true", "rendered": true,
		// What the new content's text showed while the outside one read
		// true, then after the answer.
		"insideWhilePending": []any{"true"}, "outsideWhileSampled": "true", "insideAfter": "false",
		"errors": []any{},
	}
	if !reflect.DeepEqual(seen, want) {
		t.Errorf("saw %v\nwant %v", seen, want)
	}
	if formShardHeld.Load() {
		t.Errorf("the driver did not report its samples within %v", testscale.Limit(10*time.Second))
	}
}

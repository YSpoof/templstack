//go:build e2e

package e2e_test

import (
	_ "embed"
	"errors"
	"net/http"
	"reflect"
	"strconv"
	"sync/atomic"
	"testing"

	"github.com/yspoof/templstack/ui"
	"github.com/yspoof/templstack/ui/gen"
)

//go:embed lastingE2e.js
var lastingDriver string

// lastingKey is the script key of the lasting stream page's expressions.
const lastingKey = "e2e1a57e"

const lastingExpressions = `[` +
	`[(rows, s) => async () => { (await s.each((r) => { rows.set(((rows.get() + "|") + r)); })); }, ["st", "p"]],` + // 0: reads the stream
	`[(rows) => rows.get(), ["st"]],` + // 1: the rows as text
	`[(s) => s.failed(), ["p"]]` + // 2: Failed()
	`]`

// lastingAttempts counts the stream's attempts: the first ends, the second
// fails, the third stays open.
var lastingAttempts atomic.Int64

var _ = ui.NewStream0("e2eLasting.feed", func(cx *ui.Cx, send func(string) error) error {
	switch lastingAttempts.Add(1) {
	case 1:
		return send("a")
	case 2:
		_ = send("b")
		return errors.New("the source failed")
	}
	if err := send("c"); err != nil {
		return err
	}
	<-cx.Done()
	return nil
}, ui.StreamLimits{Duration: ui.NoLimit}, ui.Restart)

const lastingEntry = `["e2eLasting.feed","latest","restart"]`

var lastingPage = `<!DOCTYPE html><html lang="en"><head><meta charset="utf-8"><title>Lasting stream</title>` +
	`<script src="/e2e/recorder.js"></script>` +
	`<script type="module" src="` + ui.AssetsPath + `runtime.js" data-templstack-token="` + pageToken + `" data-templstack-build="lasting1"></script></head>` +
	`<body>` +
	`<p id="feed"` + optionsMarkerOf(lastingKey, "0", "t", "visible/once", `[[0,"t",""],`+lastingEntry+`]`) + `>` +
	`<span id="rows"><!--ts$ ` + pageToken + ` ` + lastingKey + `.1 [[0,"t",""]]--><!--/ts$ ` + pageToken + `--></span>` +
	`<span id="failed"><!--ts$ ` + pageToken + ` ` + lastingKey + `.2 [` + lastingEntry + `]--><!--/ts$ ` + pageToken + `--></span></p>` +
	`<script type="module" src="/e2e/lasting.js"></script></body></html>`

// TestLastingStreamInTheBrowser: a stream declared with ui.Restart and no
// time limit, started by on.Visible without a click; the server ends it,
// then fails it, and the page starts it again each time and keeps showing
// its values, with one templstack:error for the failure.
func TestLastingStreamInTheBrowser(t *testing.T) {
	gen.RegisterScript(lastingKey, lastingExpressions)
	lastingAttempts.Store(0)
	mux := http.NewServeMux()
	mux.Handle(ui.AssetsPath, anyBuild(ui.Assets()))
	mux.Handle("/e2e/recorder.js", jsScript(recorder))
	mux.Handle("/e2e/lasting.js", jsScript(lastingDriver))
	mux.HandleFunc("/e2e/attempts", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(strconv.FormatInt(lastingAttempts.Load(), 10)))
	})
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write([]byte(lastingPage))
	})
	seen := realTimeResult(t, mux, "/")
	want := map[string]any{
		"ready": true, "rows": "|a|b|c", "failed": "", "attempts": "3",
		"events": []any{map[string]any{"kind": "stream", "name": "e2eLasting.feed", "status": 200.0, "reason": "stream failed"}},
		"errors": []any{},
	}
	if !reflect.DeepEqual(seen, want) {
		t.Errorf("saw %v, want %v", seen, want)
	}
}

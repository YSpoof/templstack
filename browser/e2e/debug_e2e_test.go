//go:build e2e

package e2e_test

import (
	_ "embed"
	"net/http"
	"net/http/httptest"
	"reflect"
	"sync/atomic"
	"testing"

	"github.com/yspoof/templstack/ui"
	"github.com/yspoof/templstack/ui/gen"
)

//go:embed debugE2e.js
var debugDriver string

// debugKey is the script key of the debug pages' expression table.
const debugKey = "e2e0deb0"

const debugExpressions = `[` +
	`[(n, s) => () => { n.set($.add(n.get(), 1n)); s.set(s.get() + "!"); }, ["si", "st"]]` + // 0: plus
	`]`

// debugPage is a page with the list; dev adds the development announcement
// the server writes in development mode.
func debugPage(dev bool) string {
	announce := ""
	if dev {
		announce = ` data-templstack-dev="debug1"`
	}
	return `<!DOCTYPE html><html lang="en"><head><meta charset="utf-8"><title>Debug</title>` +
		`<script src="/e2e/recorder.js"></script>` +
		`<script type="module" src="` + ui.AssetsPath + `runtime.js" data-templstack-token="` + pageToken + `" data-templstack-build="debug1"` + announce + `></script></head><body>` +
		`<button id="plus"` + optionsMarkerOf(debugKey, "0", "e", "click", `[[0,"i","2"],[1,"t","<b>x</b>"]]`) + `>+</button>` +
		`<pre class="templstack-debug" data-ts-debug="` + pageToken + ` signals"></pre>` +
		`<script type="module" src="/e2e/debug.js"></script></body></html>`
}

// TestDebugListInTheBrowser: a development page lists its signals as text
// and follows them; a page without development mode never loads debug.js.
func TestDebugListInTheBrowser(t *testing.T) {
	gen.RegisterScript(debugKey, debugExpressions)
	var loads atomic.Int32
	assets := ui.Assets()
	mux := http.NewServeMux()
	script := func(body string) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
			w.Write([]byte(body))
		}
	}
	mux.HandleFunc(ui.AssetsPath, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == ui.AssetsPath+"debug.js" {
			loads.Add(1)
		}
		assets.ServeHTTP(w, r)
	})
	mux.Handle("/e2e/recorder.js", script(recorder))
	mux.Handle("/e2e/debug.js", script(debugDriver))
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write([]byte(debugPage(r.URL.Path == "/dev")))
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	seen := reactiveDump(t, srv.URL+"/dev")
	want := map[string]any{
		"ready": true, "before": "0 i = 2\n1 t = \"<b>x</b>\"", "after": "0 i = 3\n1 t = \"<b>x</b>!\"", "elements": 0.0,
		"errors": []any{},
	}
	if !reflect.DeepEqual(seen, want) {
		t.Errorf("development page: saw %v, want %v", seen, want)
	}
	if loads.Load() != 1 {
		t.Errorf("debug.js loaded %d times on the development page", loads.Load())
	}

	loads.Store(0)
	seen = reactiveDump(t, srv.URL+"/prod")
	if seen["before"] != "" || seen["after"] != "" || loads.Load() != 0 {
		t.Errorf("production page: saw %v, debug.js loaded %d times", seen, loads.Load())
	}
}

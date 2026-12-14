//go:build e2e

package e2e_test

import (
	_ "embed"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"github.com/yspoof/templstack/ui"
	"github.com/yspoof/templstack/ui/gen"
)

//go:embed rangeE2e.js
var rangeDriver string

// rangeKey is the script key of the range page's expression table.
const rangeKey = "e2e0b711"

const rangeExpressions = `[` +
	`[(s) => () => { s.set(""); }, ["st"]],` + // 0: empty
	`[(s) => () => { s.set("150"); }, ["st"]],` + // 1: past max
	`[(s) => () => { s.set("33"); }, ["st"]],` + // 2: off the step
	`[(s) => s.get(), ["st"]]` + // 3: a text
	`]`

var rangePage = `<!DOCTYPE html><html lang="en"><head><meta charset="utf-8"><title>Range</title>` +
	`<script src="/e2e/recorder.js"></script>` +
	`<script type="module" src="` + ui.AssetsPath + `runtime.js" data-templstack-token="` + pageToken + `" data-templstack-build="range1"></script></head><body>` +
	`<input id="range" type="range" min="0" max="100" step="10"` + model(`[[0,"t","40"]]`) + `>` +
	`<button id="empty"` + optionsMarkerOf(rangeKey, "0", "e", "click", `[[0,"t","40"]]`) + `></button>` +
	`<button id="past"` + optionsMarkerOf(rangeKey, "1", "e", "click", `[[0,"t","40"]]`) + `></button>` +
	`<button id="offStep"` + optionsMarkerOf(rangeKey, "2", "e", "click", `[[0,"t","40"]]`) + `></button>` +
	`<span id="shown"><!--ts$ ` + pageToken + ` ` + rangeKey + `.3 [[0,"t","40"]]-->40<!--/ts$ ` + pageToken + `--></span>` +
	`<script type="module" src="/e2e/range.js"></script></body></html>`

// TestRangeFollowsItsString drives a range input bound to a string signal in
// Chrome: the signal is set to the empty text, to a value past max and to
// one off the step, and ends equal to what the input shows and submits.
func TestRangeFollowsItsString(t *testing.T) {
	gen.RegisterScript(rangeKey, rangeExpressions)
	mux := http.NewServeMux()
	mux.Handle(ui.AssetsPath, ui.Assets())
	mux.Handle("/e2e/recorder.js", jsScript(recorder))
	mux.Handle("/e2e/range.js", jsScript(rangeDriver))
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write([]byte(rangePage))
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	seen := reactiveDump(t, srv.URL+"/")
	want := map[string]any{
		"ready": true, "start": []any{"40", "40"},
		"empty": []any{"50", "50"}, "past": []any{"100", "100"}, "offStep": []any{"30", "30"},
		"errors": []any{},
	}
	if !reflect.DeepEqual(seen, want) {
		t.Errorf("saw %v, want %v", seen, want)
	}
}

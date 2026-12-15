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

//go:embed refsE2e.js
var refsDriver string

// refsKey is the script key of the refs page's expression table.
const refsKey = "e2e0ef00"

const refsExpressions = `[` +
	`[(field) => () => { field.focus(); field.select(); }, ["r"]],` + // 0: edit
	`[(dialog) => () => { dialog.showModal(); }, ["r"]],` + // 1: open
	`[(dialog) => () => { dialog.close(); }, ["r"]],` + // 2: close
	`[() => () => { $.byID("nowhere").focus(); }, []]` + // 3: an id no element has
	`]`

func refMarker(id string) string { return ` data-ts-ref="` + pageToken + ` ` + id + `"` }

var refsPage = `<!DOCTYPE html><html lang="en"><head><meta charset="utf-8"><title>Refs</title>` +
	`<script src="/e2e/recorder.js"></script>` +
	`<script type="module" src="` + ui.AssetsPath + `runtime.js" data-templstack-token="` + pageToken + `" data-templstack-build="refs1"></script></head><body>` +
	`<input id="field" value="hello"` + refMarker("0") + `>` +
	`<button id="edit"` + optionsMarkerOf(refsKey, "0", "e", "click", `[0]`) + `>edit</button>` +
	`<button id="open"` + optionsMarkerOf(refsKey, "1", "e", "click", `[1]`) + `>open</button>` +
	`<dialog id="dialog"` + refMarker("1") + `><button id="close"` + optionsMarkerOf(refsKey, "2", "e", "click", `[1]`) + `>close</button></dialog>` +
	// A paragraph named by a ref has no showModal: nothing happens.
	`<p` + refMarker("2") + `>text</p>` +
	`<button id="wrong"` + optionsMarkerOf(refsKey, "1", "e", "click", `[2]`) + `>wrong</button>` +
	// ElementByID("nowhere"): nothing happens, the focus stays.
	`<button id="missing"` + optionsMarkerOf(refsKey, "3", "e", "click", `[]`) + `>missing</button>` +
	`<script type="module" src="/e2e/refs.js"></script></body></html>`

// TestRefsInTheBrowser focuses and selects a field through a ref and opens
// and closes a dialog as a modal; a method of an element found by an id no
// element has does nothing. The focus back to an element of another shard is
// examples/refs/refs_e2e_test.go.
func TestRefsInTheBrowser(t *testing.T) {
	gen.RegisterScript(refsKey, refsExpressions)
	mux := http.NewServeMux()
	script := func(body string) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
			w.Write([]byte(body))
		}
	}
	mux.Handle(ui.AssetsPath, ui.Assets())
	mux.Handle("/e2e/recorder.js", script(recorder))
	mux.Handle("/e2e/refs.js", script(refsDriver))
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write([]byte(refsPage))
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	seen := reactiveDump(t, srv.URL+"/")
	want := map[string]any{
		"ready": true, "focused": "field", "selected": true, "modal": true, "closed": true, "stillHere": "/", "byIDMissing": "field",
		"errors": []any{},
	}
	if !reflect.DeepEqual(seen, want) {
		t.Errorf("saw %v, want %v", seen, want)
	}
}

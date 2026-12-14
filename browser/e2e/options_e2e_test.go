//go:build e2e

package e2e_test

import (
	_ "embed"
	"html"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"github.com/yspoof/templstack/ui"
	"github.com/yspoof/templstack/ui/gen"
)

//go:embed optionsE2e.js
var optionsDriver string

// optionsKey is the script key of the options page's expression table.
const optionsKey = "e2e0b710"

const optionsExpressions = `[` +
	`[(n) => () => { n.set($.add(n.get(), 1n)); }, ["si"]],` + // 0: counts
	`[(n) => n.get(), ["si"]],` + // 1: an int as text
	`[(from, to) => () => { to.set(from.get()); }, ["st", "st"]],` + // 2: copies a text
	`[(s) => s.get(), ["st"]]` + // 3: a text
	`]`

// optionMarker writes data-ts-KEY.INDEX="TOKEN KIND FIELD PAYLOAD" for the
// options page.
func optionMarker(index, kind, field, payload string) string {
	return optionsMarkerOf(optionsKey, index, kind, field, payload)
}

// optionsMarkerOf writes data-ts-KEY.INDEX="TOKEN KIND FIELD PAYLOAD".
func optionsMarkerOf(key, index, kind, field, payload string) string {
	return ` data-ts-` + key + `.` + index + `="` + pageToken + ` ` + kind + ` ` + field + ` ` + html.EscapeString(payload) + `"`
}

// optionText writes a reactive text that shows text at first.
func optionText(index, payload, text string) string {
	return `<!--ts$ ` + pageToken + ` ` + optionsKey + `.` + index + ` ` + payload + `-->` + text + `<!--/ts$ ` + pageToken + `-->`
}

var optionsPage = `<!DOCTYPE html><html lang="en"><head><meta charset="utf-8"><title>Options</title>` +
	`<script src="/e2e/recorder.js"></script>` +
	`<script type="module" src="` + ui.AssetsPath + `runtime.js" data-templstack-token="` + pageToken + `" data-templstack-build="options1"></script></head><body>` +
	`<input id="search" type="search"` + model(`[[0,"t",""]] debounce:300`) +
	optionMarker("2", "e", "keydown/prevent,keys:enter", `[[0,"t",""],[1,"t",""]]`) + `>` +
	`<span id="q">` + optionText("3", `[[0,"t",""]]`, "") + `</span>` +
	`<span id="echo">` + optionText("3", `[[1,"t",""]]`, "") + `</span>` +
	`<div` + optionMarker("0", "w", "keydown/prevent,keys:ctrl+k", `[[2,"i","0"]]`) + `></div>` +
	`<span id="shortcuts">` + optionText("1", `[[2,"i","0"]]`, "0") + `</span>` +
	`<ul id="menu"` + optionMarker("0", "e", "click/outside", `[[3,"i","0"]]`) + `><li id="item">item</li></ul>` +
	`<p id="elsewhere">elsewhere</p>` +
	`<span id="outside">` + optionText("1", `[[3,"i","0"]]`, "0") + `</span>` +
	`<form id="form" action="/nowhere"` + optionMarker("2", "e", "submit/prevent", `[[4,"t",""],[5,"t",""]]`) + `>` +
	`<input id="lazy"` + model(`[[4,"t",""]] lazy`) + `></form>` +
	`<span id="lazyText">` + optionText("3", `[[4,"t",""]]`, "") + `</span>` +
	`<span id="submitted">` + optionText("3", `[[5,"t",""]]`, "") + `</span>` +
	`<script type="module" src="/e2e/options.js"></script></body></html>`

// TestOptionsInTheBrowser drives handler and binding options in Chrome:
// debounce, keys with prevent, outside, a lazy field flushed by submit.
func TestOptionsInTheBrowser(t *testing.T) {
	gen.RegisterScript(optionsKey, optionsExpressions)
	mux := http.NewServeMux()
	script := func(body string) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
			w.Write([]byte(body))
		}
	}
	mux.Handle(ui.AssetsPath, ui.Assets())
	mux.Handle("/e2e/recorder.js", script(recorder))
	mux.Handle("/e2e/options.js", script(optionsDriver))
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write([]byte(optionsPage))
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	seen := reactiveDump(t, srv.URL+"/")
	want := map[string]any{
		"ready": true, "searchWhileTyping": "", "searchAfter": "abc", "enterPrevented": true, "echo": "abcd",
		"plainKPrevented": false, "ctrlKPrevented": true, "ctrlShiftKPrevented": false, "shortcuts": "1",
		"outsideAfterInside": "0", "outsideAfterElsewhere": "1", "outsideWhileHidden": "1",
		"lazyBeforeSubmit": "", "submitted": "typed", "stillHere": "/",
		"errors": []any{},
	}
	if !reflect.DeepEqual(seen, want) {
		t.Errorf("saw %v, want %v", seen, want)
	}
}

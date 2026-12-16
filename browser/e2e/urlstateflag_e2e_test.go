//go:build e2e

package e2e_test

import (
	_ "embed"
	"html"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strconv"
	"sync"
	"testing"

	irender "github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/ui"
	"github.com/yspoof/templstack/ui/gen"
)

//go:embed urlStateFlagE2e.js
var urlStateFlagDriver string

// urlStateFlagKey is the expression key of the page below: 0 opens the
// dialog when it is mounted and the flag is true, 1 (the button) sets the
// flag false,
// 2 and 3 are the effect that opens and closes the dialog with the flag.
const urlStateFlagKey = "e2e0f1a9"

const urlStateFlagExpressions = `[` +
	`[(add, dialog) => () => { if (add.get()) { dialog.showModal(); } }, ["sb", "r"]],` +
	`[(add) => () => { add.set(false); }, ["sb"]],` +
	`[(add) => add.get(), ["sb"]],` +
	`[(dialog) => (open) => { if (open) { dialog.showModal(); } else { dialog.close(); } }, ["r"]]` +
	`]`

// urlStateFlagPage is /flag as the server writes a page that declares add
// with QueryFlag (on: the request's address holds add) and a dialog that
// follows it, as examples/url_state does: a link that adds the key, and in
// the dialog a button that sets the flag false and a link without the key.
// The example's on.Close is left out: headless Chrome under a virtual time
// budget fires the close event seconds late, after the next step reopened
// the dialog, and its handler would set the flag false again.
func urlStateFlagPage(hide, on bool) string {
	entry := `[0,"b",` + strconv.FormatBool(on) + `,["q","add",false,"flag"]]`
	attr := func(index, kind, name, payload string) string {
		return ` data-ts-` + urlStateFlagKey + `.` + index + `="` + html.EscapeString(navToken+" "+kind+" "+name+" "+payload) + `"`
	}
	head := ""
	if hide {
		head = `<script src="/e2e/hide.js"></script>`
	}
	return `<!DOCTYPE html><html lang="en"><head>` + head + `<meta charset="utf-8">` +
		`<script src="/e2e/recorder.js"></script>` +
		`<script type="module" src="` + ui.AssetsPath + `runtime.js" data-templstack-token="` + navToken + `" data-templstack-build="` + navBuild + `" data-templstack-head="navhead1"></script>` +
		`<title>Flag</title></head><body>` +
		`<a id="add" href="/flag?add=">add</a>` +
		`<dialog id="dialog" data-ts-ref="` + navToken + ` 0"` + attr("0", "t", "mount", `[`+entry+`,0]`) + `>` +
		`<button id="close"` + attr("1", "e", "click", `[`+entry+`]`) + `>close</button> <a id="away" href="/flag">close</a></dialog>` +
		`<!--ts! ` + navToken + ` ` + urlStateFlagKey + `.2 ` + urlStateFlagKey + `.3 [[` + entry + `],[0]]-->` +
		`<script type="module" src="/e2e/flag.js"></script></body></html>`
}

// TestURLStateFlagInTheBrowser runs urlStateFlagE2e.js on /flag?add= and on
// /flag, once per navigation driver: the address that holds add opens the
// dialog, the button closes it and removes the key without a new entry, a
// link to ?add= opens it without a document load, a link without the key
// closes it, back opens it again and forward closes it; /flag shows none.
func TestURLStateFlagInTheBrowser(t *testing.T) {
	gen.RegisterScript(urlStateFlagKey, urlStateFlagExpressions)
	for _, driver := range []string{"api", "history"} {
		t.Run(driver, func(t *testing.T) {
			var mu sync.Mutex
			fetched := 0
			mux := http.NewServeMux()
			script := func(body string) http.HandlerFunc {
				return func(w http.ResponseWriter, r *http.Request) {
					w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
					w.Write([]byte(body))
				}
			}
			mux.Handle(ui.AssetsPath, ui.Assets())
			mux.Handle(ui.AssetsPath+"pages.js", script(`export default ["/flag"];`))
			mux.Handle("/e2e/recorder.js", script(recorder))
			mux.Handle("/e2e/flag.js", script(urlStateFlagDriver))
			mux.Handle("/e2e/hide.js", script(hideNavigationAPI))
			mux.HandleFunc("/flag", func(w http.ResponseWriter, r *http.Request) {
				mu.Lock()
				fetched++
				mu.Unlock()
				w.Header().Set("Content-Type", "text/html; charset=utf-8")
				w.Header().Set("X-Templstack-Page", navBuild)
				w.Write([]byte(urlStateFlagPage(driver == "history", irender.QueryHas(r.URL.RawQuery, "add"))))
			})
			srv := httptest.NewServer(mux)
			defer srv.Close()

			seen := reactiveDump(t, srv.URL+"/flag?add=")
			want := map[string]any{
				"ready":         true,
				"loaded":        []any{"?add=", true},
				"closed":        []any{"", false, 0.0},
				"linked":        []any{"?add=", true, 1.0},
				"away":          []any{"", false, 2.0},
				"back":          []any{"?add=", true},
				"forward":       []any{"", false},
				"marker":        true,
				"consoleErrors": []any{},
			}
			if !reflect.DeepEqual(seen, want) {
				t.Errorf("saw %v, want %v", seen, want)
			}
			seen = reactiveDump(t, srv.URL+"/flag")
			if want := map[string]any{"ready": true, "loaded": []any{"", false}, "consoleErrors": []any{}}; !reflect.DeepEqual(seen, want) {
				t.Errorf("/flag: saw %v, want %v", seen, want)
			}
			mu.Lock()
			defer mu.Unlock()
			if fetched != 2 {
				t.Errorf("/flag was requested %d times, want twice: the two document loads", fetched)
			}
		})
	}
}

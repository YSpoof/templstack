//go:build e2e

package e2e_test

import (
	_ "embed"
	"net/http"
	"reflect"
	"testing"

	"github.com/yspoof/templstack/ui"
	"github.com/yspoof/templstack/ui/gen"
)

//go:embed snapshotsE2e.js
var snapshotsDriver string

const snapshotsKey = "e2e0d4af"

const snapshotsExpressions = `[[(draft) => draft.get(), "s"]]`

// snapshotsPage writes /draft, with a box bound to the snapshot draft, or
// /other, with the same head, both with the driver.
func snapshotsPage(path string, hide bool) string {
	head := ""
	if hide {
		head = `<script src="/e2e/hide.js"></script>`
	}
	body := `<h1>Other</h1><a id="back" href="/draft">draft</a>`
	if path == "/draft" {
		draft := `[0,&quot;t&quot;,&quot;&quot;,[&quot;s&quot;,&quot;draft&quot;]]`
		body = `<h1>Draft</h1><textarea id="box" data-ts-model="` + navToken + ` [` + draft + `]"></textarea>` +
			`<span data-ts-` + snapshotsKey + `.0="` + navToken + ` b title [` + draft + `]"></span>` +
			`<a id="other" href="/other">other</a> <a id="otherDoc" href="/other" data-templstack-reload>other as a document</a>`
	}
	return `<!DOCTYPE html><html lang="en"><head>` + head + `<meta charset="utf-8">` +
		`<script src="/e2e/recorder.js"></script>` +
		`<script type="module" src="` + ui.AssetsPath + `runtime.js" data-templstack-token="` + navToken + `" data-templstack-build="` + navBuild + `" data-templstack-head="navhead1"></script>` +
		`<title>` + path + `</title></head><body>` + body +
		`<script type="module" src="/e2e/driver.js"></script></body></html>`
}

// TestSnapshotsInTheBrowser runs snapshotsE2e.js in real time, once per
// driver: a draft comes back by back in place, by forward and back again,
// and by back to a document load (a real one: the back-forward cache is off
// and the navigation type is checked); a reload starts from the server's
// value.
func TestSnapshotsInTheBrowser(t *testing.T) {
	gen.RegisterScript(snapshotsKey, snapshotsExpressions)
	for _, driver := range []string{"api", "history"} {
		t.Run(driver, func(t *testing.T) {
			mux := http.NewServeMux()
			script := func(body string) http.HandlerFunc {
				return func(w http.ResponseWriter, r *http.Request) {
					w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
					w.Write([]byte(body))
				}
			}
			mux.Handle(ui.AssetsPath, ui.Assets())
			mux.Handle(ui.AssetsPath+"pages.js", script(`export default ["/draft","/other"];`))
			mux.Handle("/e2e/recorder.js", script(recorder))
			mux.Handle("/e2e/driver.js", script(snapshotsDriver))
			mux.Handle("/e2e/hide.js", script(hideNavigationAPI))
			mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != "/draft" && r.URL.Path != "/other" {
					http.NotFound(w, r)
					return
				}
				w.Header().Set("Content-Type", "text/html; charset=utf-8")
				w.Header().Set("X-Templstack-Page", navBuild)
				w.Write([]byte(snapshotsPage(r.URL.Path, driver == "history")))
			})
			// Without the back-forward cache, back to /draft loads it as a
			// document, which the driver checks.
			seen := realTimeResult(t, mux, "/draft", "--disable-features=BackForwardCache")
			want := map[string]any{
				"inPlace":       "half a comment",
				"again":         "half a comment",
				"documentBack":  "half a comment",
				"documentType":  "back_forward",
				"persisted":     false,
				"reloaded":      "",
				"consoleErrors": []any{},
			}
			if !reflect.DeepEqual(seen, want) {
				t.Errorf("saw %v, want %v", seen, want)
			}
		})
	}
}

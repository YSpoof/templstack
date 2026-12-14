//go:build e2e

package e2e_test

import (
	_ "embed"
	"html"
	"net/http"
	"reflect"
	"testing"

	"github.com/yspoof/templstack/ui"
	"github.com/yspoof/templstack/ui/gen"
)

//go:embed mountNavE2e.js
var mountNavDriver string

// mountNavKey is the script key of this test's expression table: 0 is the
// heading's mount handler, which notes its page and focuses the heading
// through its element reference.
const mountNavKey = "e2e3a048"

const mountNavExpressions = `[` +
	`[(heading, name) => () => { (globalThis.e2eMounts ??= []).push(name); heading.focus(); }, ["r", "t"]]` +
	`]`

const mountNavToken = "MOUNTNAVTOKENMOUNTNAVTOKE1"

// mountNavPage writes page one or two of mode (api or history): a heading
// that takes focus with on.Mount and a link to the other page.
func mountNavPage(mode, name string) string {
	head := `<script src="/e2e/recorder.js"></script>`
	if mode == "history" {
		head += `<script>` + hideNavigationAPI + `</script>`
	}
	mount := ` data-ts-` + mountNavKey + `.0="` + html.EscapeString(mountNavToken+` t mount [0,"`+name+`"]`) + `"`
	other := map[string]string{"one": "two", "two": "one"}[name]
	return `<!DOCTYPE html><html lang="en"><head><meta charset="utf-8"><title>` + name + `</title>` + head +
		`<script type="module" src="` + ui.AssetsPath + `runtime.js" data-templstack-token="` + mountNavToken + `" data-templstack-build="mountnav1" data-templstack-head="mountnavhead"></script>` +
		`<script type="module" src="/e2e/mountnav.js"></script></head><body>` +
		`<h1 id="h` + name + `" tabindex="-1" data-ts-ref="` + mountNavToken + ` 0"` + mount + `>` + name + `</h1>` +
		`<a id="to" href="/mountnav/` + mode + `/` + other + `">` + other + `</a>` +
		`</body></html>`
}

func mountNavServer() *http.ServeMux {
	mux := http.NewServeMux()
	mux.Handle(ui.AssetsPath, anyBuild(ui.Assets()))
	mux.Handle(ui.AssetsPath+"pages.js", jsScript(`export default ["/mountnav/{}/one","/mountnav/{}/two"];`))
	mux.Handle("/e2e/recorder.js", jsScript(recorder))
	mux.Handle("/e2e/mountnav.js", jsScript(mountNavDriver))
	mux.HandleFunc("/mountnav/{mode}/{page}", func(w http.ResponseWriter, r *http.Request) {
		mode, page := r.PathValue("mode"), r.PathValue("page")
		if (mode != "api" && mode != "history") || (page != "one" && page != "two") {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("X-Templstack-Page", "mountnav1")
		w.Write([]byte(mountNavPage(mode, page)))
	})
	return mux
}

// TestMountNavigationFocusInTheBrowser follows a link in place, then goes
// back, under each driver: the heading of each page shown takes focus
// through on.Mount, and the browser does not reset it afterwards (under the
// Navigation API its focus reset is skipped when focus moved during the
// navigation; review finding 2 of add-mount-trigger).
func TestMountNavigationFocusInTheBrowser(t *testing.T) {
	gen.RegisterScript(mountNavKey, mountNavExpressions)
	for _, mode := range []string{"api", "history"} {
		t.Run(mode, func(t *testing.T) {
			seen := realTimeResult(t, mountNavServer(), "/mountnav/"+mode+"/one")
			// The History driver dispatches templstack:navigate in the task
			// of the swap, before the mounts' microtask: nothing has focus
			// yet. The Navigation API driver dispatches it once the
			// transition finished, after the browser's focus reset.
			atEvent := map[string]string{"api": "htwo", "history": ""}[mode]
			atBack := map[string]string{"api": "hone", "history": ""}[mode]
			want := map[string]any{
				"ready":  true,
				"api":    mode == "api",
				"first":  "hone",
				"steps":  []any{"/mountnav/" + mode + "/two " + atEvent + " htwo", "/mountnav/" + mode + "/one " + atBack + " hone"},
				"mounts": []any{"one", "two", "one"},
				"errors": []any{},
			}
			if !reflect.DeepEqual(seen, want) {
				t.Errorf("saw %v, want %v", seen, want)
			}
		})
	}
}

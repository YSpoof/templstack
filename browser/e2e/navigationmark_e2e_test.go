//go:build e2e

package e2e_test

import (
	_ "embed"
	"net/http"
	"reflect"
	"testing"

	"github.com/yspoof/templstack/ui"
)

//go:embed navigationMarkE2e.js
var navigationMarkDriver string

// markProbe defines x-mark-probe, which notes, as it is inserted, what
// holds then: the mark of the navigation, whether the page's CSS matched it,
// and whether the card before it is entering.
const markProbe = `globalThis.e2eProbes = [];
customElements.define("x-mark-probe", class extends HTMLElement {
  connectedCallback() {
    const root = document.documentElement;
    globalThis.e2eProbes.push({
      mark: root.getAttribute("data-templstack-navigation"),
      selected: getComputedStyle(root).getPropertyValue("--e2e-back").trim(),
      entering: Number(getComputedStyle(this.previousElementSibling).opacity) < 0.5,
    });
  }
});
`

// markStyle lets a card enter by @starting-style, except on a move back.
const markStyle = `html[data-templstack-navigation~="back"] { --e2e-back: yes; }
.card { transition: opacity 30s linear; }
@starting-style { html:not([data-templstack-navigation~="back"]) .card { opacity: 0; } }
`

// TestNavigateMarkWithoutTransition: on pages that opt in to no view
// transition, html holds data-templstack-navigation while the new content
// is inserted and styled, so the page's CSS keeps a card from entering on a
// move back, and no longer two frames later; with the Navigation API and
// without it.
func TestNavigateMarkWithoutTransition(t *testing.T) {
	for _, driver := range []string{"api", "history"} {
		t.Run(driver, func(t *testing.T) {
			hiding := ""
			if driver == "history" {
				hiding = hideNavigationAPI
			}
			page := func(name, links string) string {
				return `<!DOCTYPE html><html lang="en"><head><meta charset="utf-8">` +
					`<link rel="stylesheet" href="/e2e/mark.css">` +
					`<script src="/e2e/recorder.js"></script><script src="/e2e/hide.js"></script><script src="/e2e/probe.js"></script>` +
					`<script type="module" src="` + ui.AssetsPath + `runtime.js" data-templstack-token="` + navToken + `" data-templstack-build="markbuild1" data-templstack-head="markhead1"></script>` +
					`<!--ts^ ` + navToken + `--><title>` + name + `</title><!--/ts^ ` + navToken + `--></head>` +
					`<body class="` + name + `"><div class="card">` + name + `</div><x-mark-probe></x-mark-probe>` + links +
					`<script type="module" src="/e2e/mark.js"></script></body></html>`
			}
			mux := http.NewServeMux()
			asset := func(path, kind, body string) {
				mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
					w.Header().Set("Content-Type", kind+"; charset=utf-8")
					w.Write([]byte(body))
				})
			}
			mux.Handle(ui.AssetsPath, ui.Assets())
			asset(ui.AssetsPath+"pages.js", "text/javascript", `export default ["/one","/two"];`)
			asset("/e2e/recorder.js", "text/javascript", recorder)
			asset("/e2e/hide.js", "text/javascript", hiding)
			asset("/e2e/probe.js", "text/javascript", markProbe)
			asset("/e2e/mark.js", "text/javascript", navigationMarkDriver)
			asset("/e2e/mark.css", "text/css", markStyle)
			for _, path := range []string{"/one", "/two"} {
				mux.HandleFunc("GET "+path, func(w http.ResponseWriter, r *http.Request) {
					w.Header().Set("Content-Type", "text/html; charset=utf-8")
					w.Header().Set("X-Templstack-Page", "markbuild1")
					switch {
					case path == "/two":
						w.Write([]byte(page("two", `<a id="toOne" href="/one">1</a>`)))
					case r.URL.Query().Get("page") == "2":
						w.Write([]byte(page("pageTwo", `<a id="toOne" href="/one">1</a>`)))
					default:
						w.Write([]byte(page("one", `<a id="toTwo" href="/two">two</a><a id="toPage2" href="/one?page=2">2</a>`)))
					}
				})
			}
			seen := realTimeResult(t, mux, "/one")
			step := func(shown, mark string, back bool) map[string]any {
				selected := ""
				if back {
					selected = "yes"
				}
				return map[string]any{"mark": mark, "selected": selected, "entering": !back, "after": nil, "shown": shown}
			}
			want := map[string]any{
				"ready": true, "api": driver == "api",
				"forward": step("two", "forward", false), "back": step("one", "back", true),
				"page": step("pageTwo", "forward same", false), "pageBack": step("one", "back same", true),
				"errors": []any{},
			}
			if !reflect.DeepEqual(seen, want) {
				t.Errorf("saw %v, want %v", seen, want)
			}
		})
	}
}

//go:build e2e

package e2e_test

import (
	"encoding/json/v2"
	"net/http"
	"net/http/httptest"
	"reflect"
	"sync"
	"testing"

	"github.com/yspoof/templstack/ui"
)

// shadowCard defines x-card: an open shadow root holding a link to the
// address in its data-href.
const shadowCard = `customElements.define("x-card", class extends HTMLElement {
  connectedCallback() {
    if (this.shadowRoot) return;
    const link = document.createElement("a");
    link.href = this.dataset.href;
    link.textContent = "B";
    this.attachShadow({ mode: "open" }).append(link);
  }
});
`

// shadowLinkPage is the page at path: what it shows, and an x-card linking
// to /b inside a div with around's attributes.
func shadowLinkPage(hide bool, path, around string) string {
	head := ""
	if hide {
		head = `<script src="/e2e/hide.js"></script>`
	}
	return `<!DOCTYPE html><html lang="en"><head>` + head + `<meta charset="utf-8">` +
		`<script src="/e2e/recorder.js"></script><script src="/e2e/card.js"></script>` +
		`<script type="module" src="` + ui.AssetsPath + `runtime.js" data-templstack-token="` + navToken + `" data-templstack-build="` + navBuild + `" data-templstack-head="navhead1"></script>` +
		`<title>Shadow link</title></head><body>` +
		`<p id="shown">` + path + `</p><div id="around"` + around + `><x-card data-href="/b"></x-card></div></body></html>`
}

// shadowLinkScript clicks the link inside the card's shadow root and
// returns what it saw: a marker on window survives a navigation in place.
const shadowLinkScript = `(async () => {
  const wait = (ms) => {
    const { promise, resolve } = Promise.withResolvers();
    setTimeout(resolve, ms);
    return promise;
  };
  const until = async (check) => {
    for (let i = 0; i < 500 && !check(); i++) await wait(10);
    return check();
  };
  window.e2eShadowMarker = true;
  const before = history.length;
  document.querySelector("x-card").shadowRoot.querySelector("a").click();
  const shown = await until(() => document.querySelector("#shown").textContent === "/b");
  return {
    shown,
    marker: window.e2eShadowMarker === true,
    address: location.pathname,
    added: history.length - before,
    consoleErrors: globalThis.e2eErrors,
  };
})()`

// TestShadowLinkInTheBrowser: a link inside a custom element's open shadow
// root is followed in place under both drivers: no document load (the
// marker survives, /b is never requested as a document) and one new entry;
// with data-templstack-replace on an ancestor outside the shadow tree, the
// entry is replaced.
func TestShadowLinkInTheBrowser(t *testing.T) {
	for _, driver := range []string{"api", "history"} {
		for _, c := range []struct {
			name, around string
			added        float64
		}{
			{"push", "", 1},
			{"replace", " data-templstack-replace", 0},
		} {
			t.Run(driver+"/"+c.name, func(t *testing.T) {
				var mu sync.Mutex
				documents := 0
				mux := http.NewServeMux()
				script := func(body string) http.HandlerFunc {
					return func(w http.ResponseWriter, r *http.Request) {
						w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
						w.Write([]byte(body))
					}
				}
				mux.Handle(ui.AssetsPath, ui.Assets())
				mux.Handle(ui.AssetsPath+"pages.js", script(`export default ["/a", "/b"];`))
				mux.Handle("/e2e/recorder.js", script(recorder))
				mux.Handle("/e2e/hide.js", script(hideNavigationAPI))
				mux.Handle("/e2e/card.js", script(shadowCard))
				for _, path := range []string{"/a", "/b"} {
					mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
						if path == "/b" && r.Header.Get("X-Templstack-Navigate") == "" {
							mu.Lock()
							documents++
							mu.Unlock()
						}
						w.Header().Set("Content-Type", "text/html; charset=utf-8")
						w.Header().Set("X-Templstack-Page", navBuild)
						w.Write([]byte(shadowLinkPage(driver == "history", path, c.around)))
					})
				}
				srv := httptest.NewServer(mux)
				defer srv.Close()
				page, stop := openPage(t, srv.URL+"/a")
				defer stop()
				var seen map[string]any
				if err := json.Unmarshal([]byte(page.evaluate(shadowLinkScript)), &seen); err != nil {
					t.Fatal(err)
				}
				want := map[string]any{"shown": true, "marker": true, "address": "/b", "added": c.added, "consoleErrors": []any{}}
				if !reflect.DeepEqual(seen, want) {
					t.Errorf("saw %v, want %v", seen, want)
				}
				mu.Lock()
				defer mu.Unlock()
				if documents != 0 {
					t.Errorf("/b was loaded as a document %d times, want 0", documents)
				}
			})
		}
	}
}

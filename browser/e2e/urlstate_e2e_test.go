//go:build e2e

package e2e_test

import (
	_ "embed"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync"
	"testing"

	"github.com/yspoof/templstack/ui"
	"github.com/yspoof/templstack/ui/gen"
)

//go:embed urlStateE2e.js
var urlStateDriver string

// urlStateKey is the expression key of the page below: 0 reads q, 1 reads
// page.
const urlStateKey = "e2e0a11e"

const urlStateExpressions = `[[(q) => q.get(), "s"], [(page) => page.get(), "s"]]`

// urlStatePage is /search, written as the server writes a page that
// declares q (a string, "" at first) and page (an int, 1 at first) with
// Query: a field bound to q, the values shown, a pager link and a link to
// another page. Every entry of the signals carries the binding.
func urlStatePage(hide bool) string { return urlStatePageAt(hide, "", "/e2e/driver.js") }

// urlStatePageAt is urlStatePage rendered for the term query, as a server
// that reads q from the request writes it (no other characters than
// letters), with the given driver.
func urlStatePageAt(hide bool, query, driver string) string {
	q := `[0,&quot;t&quot;,&quot;` + query + `&quot;,[&quot;q&quot;,&quot;q&quot;,&quot;&quot;]]`
	page := `[1,&quot;i&quot;,&quot;1&quot;,[&quot;q&quot;,&quot;page&quot;,&quot;1&quot;]]`
	head := ""
	if hide {
		head = `<script src="/e2e/hide.js"></script>`
	}
	return `<!DOCTYPE html><html lang="en"><head>` + head + `<meta charset="utf-8">` +
		`<script src="/e2e/recorder.js"></script>` +
		`<script type="module" src="` + ui.AssetsPath + `runtime.js" data-templstack-token="` + navToken + `" data-templstack-build="` + navBuild + `" data-templstack-head="navhead1"></script>` +
		`<title>Search</title></head><body>` +
		`<input type="search" id="q" value="` + query + `" data-ts-model="` + navToken + ` [` + q + `]">` +
		`<p id="shownQ"><!--ts$ ` + navToken + ` ` + urlStateKey + `.0 [[0,"t","` + query + `",["q","q",""]]]-->` + query + `<!--/ts$ ` + navToken + `--></p>` +
		`<p id="shownPage"><!--ts$ ` + navToken + ` ` + urlStateKey + `.1 [[1,"i","1",["q","page","1"]]]-->1<!--/ts$ ` + navToken + `--></p>` +
		`<span data-ts-` + urlStateKey + `.1="` + navToken + ` b title [` + page + `]"></span>` +
		`<a id="p2" href="/search?page=2">2</a> <a id="other" href="/other">other</a>` +
		`<script type="module" src="` + driver + `"></script></body></html>`
}

// TestURLStateInTheBrowser runs urlStateE2e.js once with the Navigation API
// driver and once with the History driver: typing writes q back without a
// new entry, a pager link sets page without a fetch, back and forward set
// both again.
func TestURLStateInTheBrowser(t *testing.T) {
	gen.RegisterScript(urlStateKey, urlStateExpressions)
	for _, driver := range []string{"api", "history"} {
		t.Run(driver, func(t *testing.T) {
			var mu sync.Mutex
			fetched := map[string]int{}
			mux := http.NewServeMux()
			script := func(body string) http.HandlerFunc {
				return func(w http.ResponseWriter, r *http.Request) {
					w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
					w.Write([]byte(body))
				}
			}
			mux.Handle(ui.AssetsPath, ui.Assets())
			mux.Handle(ui.AssetsPath+"pages.js", script(`export default ["/search","/other"];`))
			mux.Handle("/e2e/recorder.js", script(recorder))
			mux.Handle("/e2e/driver.js", script(urlStateDriver))
			mux.Handle("/e2e/hide.js", script(hideNavigationAPI))
			mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
				mu.Lock()
				fetched[r.URL.Path]++
				mu.Unlock()
				w.Header().Set("Content-Type", "text/html; charset=utf-8")
				w.Header().Set("X-Templstack-Page", navBuild)
				w.Write([]byte(strings.Replace(urlStatePage(driver == "history"), "<title>Search", "<title>"+r.URL.Path, 1)))
			})
			srv := httptest.NewServer(mux)
			defer srv.Close()
			seen := reactiveDump(t, srv.URL+"/search")
			want := map[string]any{
				"driver":       driver,
				"ready":        true,
				"typed":        "?q=go",
				"typedShown":   "go",
				"typedEntries": 0.0,
				// The link names page alone: q goes back to its initial value.
				"pager":         "?page=2",
				"pagerShown":    "2",
				"pagerEntries":  1.0,
				"pagerSwap":     []any{"none"},
				"back":          "?q=go",
				"backShown":     []any{"go", "1"},
				"forward":       "?page=2",
				"forwardShown":  []any{"", "2"},
				"marker":        true,
				"consoleErrors": []any{},
			}
			if !reflect.DeepEqual(seen, want) {
				t.Errorf("saw %v, want %v", seen, want)
			}
			mu.Lock()
			defer mu.Unlock()
			if fetched["/search"] != 1 {
				t.Errorf("/search was requested %d times, want once: the document load", fetched["/search"])
			}
		})
	}
}

//go:embed urlStateReloadE2e.js
var urlStateReloadDriver string

// TestURLStateReloadInTheBrowser follows what --dump-dom cannot, in real
// time, once per driver: typing writes q, a reload renders the term from the
// URL on the server and binds it again, and a link that changes more than
// URL state (another page) is fetched.
func TestURLStateReloadInTheBrowser(t *testing.T) {
	gen.RegisterScript(urlStateKey, urlStateExpressions)
	for _, driver := range []string{"api", "history"} {
		t.Run(driver, func(t *testing.T) {
			var mu sync.Mutex
			fetched := map[string]int{}
			mux := http.NewServeMux()
			script := func(body string) http.HandlerFunc {
				return func(w http.ResponseWriter, r *http.Request) {
					w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
					w.Write([]byte(body))
				}
			}
			mux.Handle(ui.AssetsPath, ui.Assets())
			mux.Handle(ui.AssetsPath+"pages.js", script(`export default ["/search","/other"];`))
			mux.Handle("/e2e/recorder.js", script(recorder))
			mux.Handle("/e2e/reload.js", script(urlStateReloadDriver))
			mux.Handle("/e2e/hide.js", script(hideNavigationAPI))
			mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
				mu.Lock()
				fetched[r.URL.Path]++
				mu.Unlock()
				w.Header().Set("Content-Type", "text/html; charset=utf-8")
				w.Header().Set("X-Templstack-Page", navBuild)
				query := r.URL.Query().Get("q")
				if strings.Trim(query, "abcdefghijklmnopqrstuvwxyz") != "" {
					query = ""
				}
				w.Write([]byte(strings.Replace(urlStatePageAt(driver == "history", query, "/e2e/reload.js"), "<title>Search", "<title>"+r.URL.Path, 1)))
			})
			seen := realTimeResult(t, mux, "/search")
			want := map[string]any{
				"reloadedAddress": "?q=go",
				"reloadedField":   "go",
				"reloadedShown":   "go",
				"otherPath":       "/other",
				"consoleErrors":   []any{},
			}
			if !reflect.DeepEqual(seen, want) {
				t.Errorf("saw %v, want %v", seen, want)
			}
			mu.Lock()
			defer mu.Unlock()
			if fetched["/search"] != 2 || fetched["/other"] != 1 {
				t.Errorf("requests %v: want /search twice (the load and the reload) and /other once", fetched)
			}
		})
	}
}

//go:embed urlStateEarlyE2e.js
var urlStateEarlyDriver string

// urlStateEarlyKey is the expression key of the page below: 0 reads n, 1
// sets load from it, 2 sets n.
const urlStateEarlyKey = "e2e0ea71"

const urlStateEarlyExpressions = `[[(n) => n.get(), "s"], [(load) => (v) => load.set("c" + v), "s"], [(n) => () => n.set(1n), "s"]]`

// urlStateEarlyPage is a page whose only reference to load (URL state, "a"
// at first, rendered as "b" from the address) is an effect written before
// <!DOCTYPE html>, so it binds before the page's first element. A button
// sets n, which the effect reads.
const urlStateEarlyPage = `<!--ts! ` + navToken + ` ` + urlStateEarlyKey + `.0 ` + urlStateEarlyKey + `.1 [[[1,"i","0"]],[[0,"t","b",["q","load","a"]]]]-->` +
	`<!DOCTYPE html><html lang="en"><head><meta charset="utf-8">` +
	`<script src="/e2e/recorder.js"></script>` +
	`<script type="module" src="` + ui.AssetsPath + `runtime.js" data-templstack-token="` + navToken + `" data-templstack-build="` + navBuild + `" data-templstack-head="navhead1"></script>` +
	`<title>Early</title></head><body>` +
	`<button id="set" data-ts-` + urlStateEarlyKey + `.2="` + navToken + ` e click [[1,&quot;i&quot;,&quot;0&quot;]]">set</button>` +
	`<script type="module" src="/e2e/early.js"></script></body></html>`

// TestURLStateBoundBeforeTheFirstElement: URL state first read by a marker
// before the page's first element is bound to the address like any other.
func TestURLStateBoundBeforeTheFirstElement(t *testing.T) {
	gen.RegisterScript(urlStateEarlyKey, urlStateEarlyExpressions)
	mux := http.NewServeMux()
	script := func(body string) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
			w.Write([]byte(body))
		}
	}
	mux.Handle(ui.AssetsPath, ui.Assets())
	mux.Handle(ui.AssetsPath+"pages.js", script(`export default ["/early"];`))
	mux.Handle("/e2e/recorder.js", script(recorder))
	mux.Handle("/e2e/early.js", script(urlStateEarlyDriver))
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("X-Templstack-Page", navBuild)
		w.Write([]byte(urlStateEarlyPage))
	})
	seen := realTimeResult(t, mux, "/early?load=b")
	want := map[string]any{"ready": true, "before": "?load=b", "after": "?load=c1", "consoleErrors": []any{}}
	if !reflect.DeepEqual(seen, want) {
		t.Errorf("saw %v, want %v", seen, want)
	}
}

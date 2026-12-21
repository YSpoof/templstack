//go:build e2e

package e2e_test

import (
	_ "embed"
	"net/http"
	"net/http/httptest"
	"reflect"
	"sync"
	"testing"

	"github.com/yspoof/templstack/ui"
	"github.com/yspoof/templstack/ui/gen"
)

//go:embed sameEntryE2e.js
var sameEntryDriver string

// sameEntryPage is /search rendered for page (digits only), as a server
// that reads page from the request writes it: page declared with Query (an
// int, 1 at first), shown, a link that changes it and adds a fragment, and
// the element of that fragment.
func sameEntryPage(hide bool, page string) string {
	binding := `[1,&quot;i&quot;,&quot;` + page + `&quot;,[&quot;q&quot;,&quot;page&quot;,&quot;1&quot;]]`
	head := ""
	if hide {
		head = `<script src="/e2e/hide.js"></script>`
	}
	return `<!DOCTYPE html><html lang="en"><head>` + head + `<meta charset="utf-8">` +
		`<script src="/e2e/recorder.js"></script>` +
		`<script type="module" src="` + ui.AssetsPath + `runtime.js" data-templstack-token="` + navToken + `" data-templstack-build="` + navBuild + `" data-templstack-head="navhead1"></script>` +
		`<title>Search</title></head><body>` +
		`<p id="shownPage"><!--ts$ ` + navToken + ` ` + urlStateKey + `.1 [[1,"i","` + page + `",["q","page","1"]]]-->` + page + `<!--/ts$ ` + navToken + `--></p>` +
		`<span data-ts-` + urlStateKey + `.1="` + navToken + ` b title [` + binding + `]"></span>` +
		`<a id="p2" href="/search?page=2#sec">2</a><p id="sec">section</p>` +
		`<script type="module" src="/e2e/driver.js"></script></body></html>`
}

// TestSameEntryInTheBrowser runs sameEntryE2e.js once with the Navigation
// API driver and once with the History driver: a link from /search to
// /search?page=2#sec (a followed key changed, a fragment added) is fetched
// and adds an entry under both, as a normal load does; back shows /search
// again without a fetch.
func TestSameEntryInTheBrowser(t *testing.T) {
	gen.RegisterScript(urlStateKey, urlStateExpressions)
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
			mux.Handle(ui.AssetsPath+"pages.js", script(`export default ["/search"];`))
			mux.Handle("/e2e/recorder.js", script(recorder))
			mux.Handle("/e2e/driver.js", script(sameEntryDriver))
			mux.Handle("/e2e/hide.js", script(hideNavigationAPI))
			mux.HandleFunc("/search", func(w http.ResponseWriter, r *http.Request) {
				mu.Lock()
				fetched++
				mu.Unlock()
				page := r.URL.Query().Get("page")
				if page != "2" {
					page = "1"
				}
				w.Header().Set("Content-Type", "text/html; charset=utf-8")
				w.Header().Set("X-Templstack-Page", navBuild)
				w.Write([]byte(sameEntryPage(driver == "history", page)))
			})
			srv := httptest.NewServer(mux)
			defer srv.Close()
			seen := reactiveDump(t, srv.URL+"/search")
			want := map[string]any{
				"driver":        driver,
				"ready":         true,
				"link":          "?page=2#sec",
				"linkShown":     "2",
				"linkEntries":   1.0,
				"back":          "",
				"backShown":     "1",
				"swaps":         []any{"body"},
				"marker":        true,
				"consoleErrors": []any{},
			}
			if !reflect.DeepEqual(seen, want) {
				t.Errorf("saw %v, want %v", seen, want)
			}
			mu.Lock()
			defer mu.Unlock()
			if fetched != 2 {
				t.Errorf("/search was requested %d times, want twice: the document load and the link", fetched)
			}
		})
	}
}

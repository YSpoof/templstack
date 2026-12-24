//go:build e2e

package e2e_test

import (
	_ "embed"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/yspoof/templstack/ui"
)

//go:embed transitionNavE2e.js
var transitionNavDriver string

//go:embed transitionVirtualE2e.js
var transitionVirtualDriver string

// transitionPage writes a page of the view transition test, opted in on html,
// with a link to the other page. Both share their head, token and build, so
// they are shown in place. Its stylesheet sets --e2e-same only under the type
// same: served as a file, so the pages also run under a policy without inline
// styles (csp_e2e_test.go).
func transitionPage(name, linkID, href string) string {
	return `<!DOCTYPE html><html lang="en" data-templstack-transition><head><meta charset="utf-8">` +
		`<link rel="stylesheet" href="/e2e/transition.css">` +
		`<script src="/e2e/recorder.js"></script><script src="/e2e/hide.js"></script>` +
		`<script type="module" src="` + ui.AssetsPath + `runtime.js" data-templstack-token="` + navToken + `" data-templstack-build="vtbuild1" data-templstack-head="vthead1"></script>` +
		`<!--ts^ ` + navToken + `--><title>` + name + `</title><!--/ts^ ` + navToken + `--></head>` +
		`<body class="` + name + `"><h1>` + name + `</h1><a id="` + linkID + `" href="` + href + `">next</a>` +
		`<script type="module" src="/e2e/transition.js"></script></body></html>`
}

// transitionServer serves the two pages, and page two of the first one at
// /one?page=2, which its pager links to; with driver as the page's test
// script; hide hides the Navigation API (the History driver).
func transitionServer(driver string, hide bool) *http.ServeMux {
	mux := http.NewServeMux()
	script := func(body string) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
			w.Write([]byte(body))
		}
	}
	hiding := ""
	if hide {
		hiding = hideNavigationAPI
	}
	mux.Handle(ui.AssetsPath, ui.Assets())
	mux.Handle(ui.AssetsPath+"pages.js", script(`export default ["/one","/two"];`))
	mux.Handle("/e2e/recorder.js", script(recorder))
	mux.Handle("/e2e/hide.js", script(hiding))
	mux.Handle("/e2e/transition.js", script(driver))
	mux.HandleFunc("/e2e/transition.css", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/css; charset=utf-8")
		w.Write([]byte(`html:active-view-transition-type(same) { --e2e-same: yes; }`))
	})
	pager := `<a id="toPage2" href="/one?page=2">2</a>`
	one := strings.Replace(transitionPage("one", "toTwo", "/two"), "</h1>", "</h1>"+pager, 1)
	for name, page := range map[string]string{"one": one, "two": transitionPage("two", "toOne", "/one")} {
		mux.HandleFunc("GET /"+name, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Header().Set("X-Templstack-Page", "vtbuild1")
			if r.URL.Query().Get("page") == "2" {
				w.Write([]byte(transitionPage("pageTwo", "toOne", "/one")))
				return
			}
			w.Write([]byte(page))
		})
	}
	return mux
}

// TestNavigationTransitionUnderVirtualTime follows a link and goes back in
// Chrome under a virtual time budget, which renders no frame, so the browser
// never calls a view transition's update: each navigation in place still
// completes, without the transition, under both drivers.
func TestNavigationTransitionUnderVirtualTime(t *testing.T) {
	for _, driver := range []string{"api", "history"} {
		t.Run(driver, func(t *testing.T) {
			srv := httptest.NewServer(transitionServer(transitionVirtualDriver, driver == "history"))
			defer srv.Close()
			seen := reactiveDump(t, srv.URL+"/one")
			want := map[string]any{"ready": true, "forward": "two", "forwardAddress": "/two", "back": "one", "backAddress": "/one", "pending": false, "inPlace": true, "errors": []any{}}
			if !reflect.DeepEqual(seen, want) {
				t.Errorf("saw %v, want %v", seen, want)
			}
		})
	}
}

// transitionWant is what transitionNavE2e.js sees of transitionServer, with
// the Navigation API (api) or without it.
func transitionWant(api bool) map[string]any {
	step := func(shown string, same bool, types ...any) map[string]any {
		return map[string]any{"animated": true, "types": types, "styledSame": same, "announcedBeforeTheEnd": true, "shown": shown}
	}
	return map[string]any{
		"ready": true, "api": api,
		"forward": step("two", false, "forward"), "back": step("one", false, "back"),
		"page": step("pageTwo", true, "forward", "same"), "pageBack": step("one", true, "back", "same"),
		"inPlace": true, "errors": []any{},
	}
}

// TestNavigationTransitionInRealTime follows a link and goes back in Chrome
// running in real time, with the Navigation API and without it: each swap
// runs in a view transition, forward then back, and the navigation is
// announced before its animation ended. A link to page two of the same path
// and back from it are typed same too, which the page's CSS selects.
func TestNavigationTransitionInRealTime(t *testing.T) {
	for _, driver := range []string{"api", "history"} {
		t.Run(driver, func(t *testing.T) {
			mux := transitionServer(transitionNavDriver, driver == "history")
			seen := realTimeResult(t, mux, "/one")
			want := transitionWant(driver == "api")
			if !reflect.DeepEqual(seen, want) {
				t.Errorf("saw %v, want %v", seen, want)
			}
		})
	}
}

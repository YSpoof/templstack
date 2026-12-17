//go:build e2e

package e2e_test

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/ui"
)

// The runtime directory in the browser (add-runtime-bundle): pages written
// by ui.Scripts under a nonce-based policy. Each driver checks first that
// the page's script element names the runtime directory.

//go:embed runtimedirE2e.js
var runtimeDirDriver string

//go:embed runtimeoldE2e.js
var runtimeOldDriver string

//go:embed runtimegoneE2e.js
var runtimeGoneDriver string

// violations is a classic script in the head, before the runtime's
// elements, so it sees every violation of the policy.
const violations = `globalThis.e2eViolations = [];
document.addEventListener("securitypolicyviolation", (e) => globalThis.e2eViolations.push(e.effectiveDirective + " " + e.blockedURI));
`

// runtimeDirPage is a page of the runtime directory tests: the recorders,
// ui.Scripts, links to both pages and one that loads a document, and the
// driver at driver.
func runtimeDirPage(title, driver string) templ.Component {
	nonce := func(ctx context.Context) string { return ` nonce="` + templ.GetNonce(ctx) + `"` }
	return inOrder(
		rawHTML(func(ctx context.Context) string {
			return `<!DOCTYPE html><html lang="en"><head><meta charset="utf-8"><title>` + title + `</title>` +
				`<script src="/e2e/recorder.js"` + nonce(ctx) + `></script><script src="/e2e/violations.js"` + nonce(ctx) + `></script>`
		}),
		ui.Scripts(),
		rawHTML(func(ctx context.Context) string {
			return `</head><body><h1>` + title + `</h1><a id="one" href="/rd/one">one</a> <a id="two" href="/rd/two">two</a> ` +
				`<a id="reload" href="/rd/two" data-templstack-reload>two as a document</a>` +
				`<script type="module" src="` + driver + `"` + nonce(ctx) + `></script></body></html>`
		}),
	)
}

// rdPages is the page list of the runtime directory tests, which the
// program does not register (its pages.js is null). It is served in the
// runtime directory under its own content name, rdPagesName, which the
// pages announce and preload in place of the program's, as a server whose
// pages those are would.
const rdPages = `export default ["/rd/one","/rd/two"];`

var rdPagesName = func() string {
	sum := sha256.Sum256([]byte(rdPages))
	return "pages-" + hex.EncodeToString(sum[:12]) + ".js"
}()

// pagesName finds the content name of pages.js in a page.
var pagesName = regexp.MustCompile(`pages-[0-9a-f]{24}\.js`)

// runtimeDirMux serves the two pages under the policy of examples/csp,
// with the page list naming them, and the scripts of the tests; edit, when
// not nil, changes each page's HTML.
func runtimeDirMux(edit func(r *http.Request, page string) string) *http.ServeMux {
	app := http.NewServeMux()
	app.Handle(ui.AssetsPath, ui.Assets())
	app.HandleFunc("GET "+ui.AssetsPath+"{dir}/"+rdPagesName, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		jsScript(rdPages)(w, r)
	})
	app.Handle("GET /rd/one", ui.Page(func(*http.Request) templ.Component { return runtimeDirPage("One", "/e2e/driver.js") }))
	app.Handle("GET /rd/two", ui.Page(func(*http.Request) templ.Component { return runtimeDirPage("Two", "/e2e/driver.js") }))
	app.Handle("/e2e/recorder.js", jsScript(recorder))
	app.Handle("/e2e/violations.js", jsScript(violations))
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		nonce := rand.Text()
		w.Header().Set("Content-Security-Policy",
			"default-src 'none'; script-src 'nonce-"+nonce+"' 'strict-dynamic'; connect-src 'self'; "+
				"style-src 'self'; img-src 'self'; base-uri 'none'; form-action 'self'; object-src 'none'; frame-ancestors 'none'")
		r = r.WithContext(templ.WithNonce(r.Context(), nonce))
		if r.Method != http.MethodGet || strings.HasPrefix(r.URL.Path, ui.AssetsPath) {
			app.ServeHTTP(w, r)
			return
		}
		page := httptest.NewRecorder()
		app.ServeHTTP(page, r)
		for name, values := range page.Header() {
			w.Header()[name] = values
		}
		w.WriteHeader(page.Code)
		html := pagesName.ReplaceAllString(page.Body.String(), rdPagesName)
		if edit != nil {
			html = edit(r, html)
		}
		w.Write([]byte(html))
	})
	return mux
}

// jsScript answers with a JavaScript body.
func jsScript(body string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
		w.Write([]byte(body))
	}
}

// preloadLinks finds the preload links of a page.
var preloadLinks = regexp.MustCompile(`<link rel="modulepreload"[^>]*>`)

// TestRuntimeDirectoryInTheBrowser: scenario "Loaded equals preloaded": a
// page served without its preload links loads at start exactly runtime.js,
// recover.js and the modules the links name, and so does a page with them; "Second
// visit": a page loaded again as a document gets every runtime module and
// exprs.js and pages.js under their content names from the browser's
// cache; a navigation in place asks for no module; "Strict policy": the
// policy refuses nothing.
func TestRuntimeDirectoryInTheBrowser(t *testing.T) {
	mux := runtimeDirMux(func(r *http.Request, page string) string {
		if r.URL.Query().Get("bare") == "" {
			return page
		}
		return preloadLinks.ReplaceAllString(page, "")
	})
	mux.Handle("/e2e/driver.js", jsScript(runtimeDirDriver))
	seen := realTimeResult(t, mux, "/rd/one?first=1&bare=1")
	compareRuntimeDir(t, seen, map[string]any{
		"directory":      true,
		"firstReady":     true,
		"firstFetched":   true,
		"secondReady":    true,
		"secondFetched":  []any{},
		"generatedAsked": []any{},
		"inPlace":        true,
		"inPlaceLoaded":  []any{},
		"violations":     []any{},
		"errors":         []any{},
	})
	preloaded, _ := seen["preloaded"].([]any)
	if !slices.Contains(preloaded, any(rdPagesName)) || slices.Contains(preloaded, any("exprs.js")) || slices.Contains(preloaded, any("pages.js")) {
		t.Errorf("preloaded %v, want exprs.js and pages.js under their content names", preloaded)
	}
	// recover.js, a classic script beside the runtime, is not preloaded.
	want := slices.SortedFunc(slices.Values(append([]any{"runtime.js", "recover.js"}, preloaded...)), func(a, b any) int { return strings.Compare(a.(string), b.(string)) })
	if len(preloaded) == 0 || !reflect.DeepEqual(seen["loaded"], want) || !reflect.DeepEqual(seen["secondLoaded"], want) {
		t.Errorf("loaded at start without the links %v, with them %v; want runtime.js, recover.js and the preloaded %v", seen["loaded"], seen["secondLoaded"], preloaded)
	}
}

//go:embed contentnamesE2e.js
var contentNamesDriver string

// TestContentNamesInTheBrowser counts on the server the requests for
// exprs.js and pages.js, in any spelling: the first document load, in an
// empty cache and with the preload links, asks once for each under its
// content name, the preload and the import being one request; the second
// document load asks for neither.
func TestContentNamesInTheBrowser(t *testing.T) {
	var mu sync.Mutex
	var asked []string // name and status of each request since the last mark
	steps := map[string][]string{}
	inner := runtimeDirMux(nil)
	inner.Handle("/e2e/driver.js", jsScript(contentNamesDriver))
	inner.HandleFunc("POST /e2e/mark", func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		steps[r.URL.Query().Get("step")], asked = asked, nil
	})
	outer := http.NewServeMux()
	outer.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		name := path.Base(r.URL.Path)
		if !strings.HasPrefix(r.URL.Path, ui.AssetsPath) || !(strings.HasPrefix(name, "exprs") || strings.HasPrefix(name, "pages")) {
			inner.ServeHTTP(w, r)
			return
		}
		rw := httptest.NewRecorder()
		inner.ServeHTTP(rw, r)
		mu.Lock()
		asked = append(asked, fmt.Sprintf("%s %d", name, rw.Code))
		mu.Unlock()
		for key, values := range rw.Header() {
			w.Header()[key] = values
		}
		w.WriteHeader(rw.Code)
		w.Write(rw.Body.Bytes())
	})
	compareRuntimeDir(t, realTimeResult(t, outer, "/rd/one?names=1"), map[string]any{
		"firstReady":  true,
		"firstNamed":  true,
		"secondReady": true,
		"secondNamed": true,
		"violations":  []any{},
		"errors":      []any{},
	})
	mu.Lock()
	defer mu.Unlock()
	first := slices.Sorted(slices.Values(steps["first"]))
	if len(first) != 2 || !regexp.MustCompile(`^exprs-[0-9a-f]{24}\.js 200$`).MatchString(first[0]) || first[1] != rdPagesName+" 200" {
		t.Errorf("first load asked for %q; want exprs.js and pages.js once each, under their content names", first)
	}
	if len(steps["second"]) != 0 {
		t.Errorf("second load asked for %q; want nothing", steps["second"])
	}
	t.Logf("requests for exprs.js and pages.js by step: %q", steps)
}

// compareRuntimeDir reports each key of want that seen does not hold.
func compareRuntimeDir(t *testing.T, seen, want map[string]any) {
	t.Helper()
	for key, value := range want {
		if !reflect.DeepEqual(seen[key], value) {
			t.Errorf("%s: saw %#v, want %#v", key, seen[key], value)
		}
	}
}

// runtimeDirectory finds the runtime directory in a page.
var runtimeDirectory = regexp.MustCompile(`/_templstack/runtime-[0-9a-f]{24}/`)

// TestRuntimeOfAnotherVersionMissing: a page whose script element names a
// runtime directory the server does not serve stays plain HTML, and its
// link loads a document of the current build, whose runtime starts.
func TestRuntimeOfAnotherVersionMissing(t *testing.T) {
	mux := runtimeDirMux(func(r *http.Request, page string) string {
		if r.URL.Query().Get("old") == "" {
			return page
		}
		return runtimeDirectory.ReplaceAllString(page, "/_templstack/runtime-000000000000000000000000/")
	})
	mux.Handle("/e2e/driver.js", jsScript(runtimeOldDriver))
	compareRuntimeDir(t, realTimeResult(t, mux, "/rd/one?old=1"), map[string]any{
		"plainHTML":    true,
		"oldDirectory": true,
		"directory":    true,
		"ready":        true,
		"violations":   []any{},
		"errors":       []any{},
	})
}

// TestNavigationModuleOfAGoneRuntime: the navigation module of the page's
// runtime directory answers 404 while the first document loads, as after a
// deploy that upgraded the framework: the page reloads once, and the
// reloaded page, whose request reaches a server with the module, starts.
func TestNavigationModuleOfAGoneRuntime(t *testing.T) {
	var documents, refused atomic.Int64
	mux := runtimeDirMux(func(r *http.Request, page string) string {
		if r.URL.Path == "/rd/one" && r.Header.Get("X-Templstack-Navigate") == "" {
			documents.Add(1)
		}
		return page
	})
	mux.Handle("/e2e/driver.js", jsScript(runtimeGoneDriver))
	inner := mux
	outer := http.NewServeMux()
	outer.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if documents.Load() < 2 && runtimeDirectory.MatchString(r.URL.Path) && strings.HasSuffix(r.URL.Path, "/navigate.js") {
			refused.Add(1)
			w.Header().Set("Cache-Control", "no-store")
			http.NotFound(w, r)
			return
		}
		inner.ServeHTTP(w, r)
	})
	compareRuntimeDir(t, realTimeResult(t, outer, "/rd/one"), map[string]any{
		"reloaded":    true,
		"goneReloads": 1.0,
		"ready":       true,
		"directory":   true,
		"violations":  []any{},
		"errors":      []any{},
	})
	if documents.Load() != 2 || refused.Load() == 0 {
		t.Errorf("%d document loads, %d navigation module requests refused; want 2 and some", documents.Load(), refused.Load())
	}
}

// TestContentNamesOfAnOlderBuild: the first document load names exprs.js
// and pages.js by an older build's content, as a tab rendered before a
// deploy that changed them: the server answers both 404, not cached, and
// the page reloads once; the reloaded page names the current files and
// starts.
func TestContentNamesOfAnOlderBuild(t *testing.T) {
	var documents atomic.Int64
	old := regexp.MustCompile(`(exprs|pages)-[0-9a-f]{24}\.js`)
	mux := runtimeDirMux(func(r *http.Request, page string) string {
		if r.URL.Path != "/rd/one" || r.Header.Get("X-Templstack-Navigate") != "" || documents.Add(1) > 1 {
			return page
		}
		return old.ReplaceAllString(page, "${1}-000000000000000000000000.js")
	})
	mux.Handle("/e2e/driver.js", jsScript(runtimeGoneDriver))
	compareRuntimeDir(t, realTimeResult(t, mux, "/rd/one"), map[string]any{
		"reloaded":    true,
		"goneReloads": 1.0,
		"ready":       true,
		"directory":   true,
		"violations":  []any{},
		"errors":      []any{},
	})
	if documents.Load() != 2 {
		t.Errorf("%d document loads, want 2", documents.Load())
	}
}

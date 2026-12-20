package ui

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json/v2"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/internal/render"
)

// workerApp is a site as an application builds one: the framework's files
// and a page that writes the script element.
func workerApp() http.Handler {
	mux := http.NewServeMux()
	mux.Handle(AssetsPath, Assets())
	mux.Handle("/", Page(func(*http.Request) templ.Component {
		return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
			io.WriteString(w, "<!DOCTYPE html><html><head>")
			if err := Scripts().Render(ctx, w); err != nil {
				return err
			}
			_, err := io.WriteString(w, "</head><body></body></html>")
			return err
		})
	}))
	return mux
}

func workerGet(t *testing.T, h http.Handler, method, target string, header http.Header) *httptest.ResponseRecorder {
	t.Helper()
	r := httptest.NewRequest(method, target, nil)
	r.Host = "127.0.0.1" // served in development mode too
	for name, values := range header {
		r.Header[name] = values
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, r)
	return rec
}

// readBuildModule returns the exports of the build module, each decoded.
func readBuildModule(t *testing.T, body string) map[string]any {
	t.Helper()
	exports := map[string]any{}
	for line := range strings.SplitSeq(strings.TrimSpace(body), "\n") {
		if strings.HasPrefix(line, "//") {
			continue
		}
		name, value, ok := strings.Cut(strings.TrimPrefix(line, "export const "), " = ")
		if !ok {
			t.Fatalf("line %q", line)
		}
		var v any
		if err := json.Unmarshal([]byte(strings.TrimSuffix(value, ";")), &v); err != nil {
			t.Fatalf("line %q: %v", line, err)
		}
		exports[name] = v
	}
	return exports
}

func TestServiceWorkerServesTheWorker(t *testing.T) {
	t.Cleanup(render.SwitchDev(false))
	for _, tc := range []struct {
		name   string
		source string
		body   string
	}{
		{"builtIn", "", builtinWorker},
		{"source", "self.x = 1;\n", "self.x = 1;\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h := ServiceWorker(workerApp(), Worker{Source: tc.source})
			rec := workerGet(t, h, http.MethodGet, "/_templstack/serviceWorker.js", nil)
			if rec.Code != http.StatusOK {
				t.Fatalf("status %d", rec.Code)
			}
			if want := "// templstack build " + currentBuild() + "\n" + tc.body; rec.Body.String() != want {
				t.Errorf("body\n%s\nwant\n%s", rec.Body, want)
			}
			for name, want := range map[string]string{
				"Content-Type":           "text/javascript; charset=utf-8",
				"Cache-Control":          "no-cache",
				"X-Content-Type-Options": "nosniff",
				"Service-Worker-Allowed": "/",
			} {
				if got := rec.Header().Get(name); got != want {
					t.Errorf("%s: %q, want %q", name, got, want)
				}
			}
			// A query changes nothing: the same bytes, the same scope.
			if query := workerGet(t, h, http.MethodGet, "/_templstack/serviceWorker.js?v=2", nil); query.Body.String() != rec.Body.String() || query.Header().Get("Service-Worker-Allowed") != "/" {
				t.Errorf("with a query:\n%s", query.Body)
			}
			etag := rec.Header().Get("ETag")
			if rec := workerGet(t, h, http.MethodGet, "/_templstack/serviceWorker.js", http.Header{"If-None-Match": {etag}}); rec.Code != http.StatusNotModified {
				t.Errorf("revalidation: %d", rec.Code)
			}
			if rec := workerGet(t, h, http.MethodHead, "/_templstack/serviceWorker.js", nil); rec.Code != http.StatusOK || rec.Body.Len() != 0 {
				t.Errorf("HEAD: %d, %d bytes", rec.Code, rec.Body.Len())
			}
			if rec := workerGet(t, h, http.MethodPost, "/_templstack/serviceWorker.js", nil); rec.Code != http.StatusMethodNotAllowed {
				t.Errorf("POST: %d", rec.Code)
			}
		})
	}
}

// TestServiceWorkerNewBuild: a new build changes the worker's bytes, so the
// browser installs it again.
func TestServiceWorkerNewBuild(t *testing.T) {
	t.Cleanup(render.SwitchDev(false))
	h := ServiceWorker(workerApp(), Worker{})
	before := workerGet(t, h, http.MethodGet, "/_templstack/serviceWorker.js", nil)
	// A key no earlier run registered, as in build_test.go.
	registerScript(fmt.Sprintf("uiBuildTest%d", buildKeys.Add(1)), "[]")
	after := workerGet(t, h, http.MethodGet, "/_templstack/serviceWorker.js", nil)
	if first, _, _ := strings.Cut(after.Body.String(), "\n"); first != "// templstack build "+currentBuild() {
		t.Errorf("first line %q, build %s", first, currentBuild())
	}
	if before.Header().Get("ETag") == after.Header().Get("ETag") {
		t.Error("the ETag stayed")
	}
}

func TestServiceWorkerBuildModule(t *testing.T) {
	t.Cleanup(render.SwitchDev(false))
	t.Cleanup(ResetStyles(t))
	registerStyles(".sw{color:red}")
	h := ServiceWorker(workerApp(), Worker{PublicFiles: []string{"/icon.svg", "/a/manifest.webmanifest"}, Network: []string{"/cleanup", "/account/sign-out"}})
	rec := workerGet(t, h, http.MethodGet, "/_templstack/serviceWorkerBuild.js", nil)
	if rec.Code != http.StatusOK || rec.Header().Get("Content-Type") != "text/javascript; charset=utf-8" || rec.Header().Get("Cache-Control") != "no-cache" {
		t.Fatalf("status %d, header %v", rec.Code, rec.Header())
	}
	if rec.Header().Get("Service-Worker-Allowed") != "" {
		t.Error("the build module allows a scope")
	}
	exports := readBuildModule(t, rec.Body.String())
	stylesheet.Lock()
	styles := AssetsPath + stylesheet.name
	stylesheet.Unlock()
	if exports["version"] != currentBuild() {
		t.Errorf("version %v, build %s", exports["version"], currentBuild())
	}
	dir := AssetsPath + runtimeDir() + "/"
	exprs, pages := dir+contentName("exprs", exprsAsset()), dir+contentName("pages", pagesAsset())
	if got := exports["buildFiles"].([]any); len(got) != 3 || got[0] != styles || got[1] != exprs || got[2] != pages {
		t.Errorf("buildFiles %v, want [%s %s %s]", got, styles, exprs, pages)
	}
	if got := exports["publicFiles"].([]any); len(got) != 2 || got[0] != "/icon.svg" || got[1] != "/a/manifest.webmanifest" {
		t.Errorf("publicFiles %v", got)
	}
	if got := exports["network"].([]any); len(got) != 2 || got[0] != "/cleanup" || got[1] != "/account/sign-out" {
		t.Errorf("network %v", got)
	}
	runtime := map[string]bool{}
	for _, url := range exports["runtimeFiles"].([]any) {
		runtime[url.(string)] = true
	}
	for _, name := range []string{"runtime.js", "recover.js", "workerCache.js", "workerRemove.js"} {
		if !runtime[dir+name] {
			t.Errorf("runtimeFiles lacks %s", dir+name)
		}
	}
	// exprs.js and pages.js are build files, under their content names.
	for _, name := range []string{"exprs.js", "pages.js"} {
		if runtime[dir+name] {
			t.Errorf("runtimeFiles lists %s", dir+name)
		}
	}
	// Scenario "No plain path listed": every entry is in the runtime
	// directory.
	for url := range runtime {
		if !strings.HasPrefix(url, dir) {
			t.Errorf("runtimeFiles lists %s, outside %s", url, dir)
		}
	}
	integrity := exports["integrity"].(map[string]any)
	if len(integrity) != len(runtime)+3 {
		t.Errorf("integrity has %d entries, want %d", len(integrity), len(runtime)+3)
	}
	for _, url := range []string{dir + "runtime.js", dir + "recover.js", exprs, pages, styles} {
		served := workerGet(t, h, http.MethodGet, url, nil)
		sum := sha256.Sum256(served.Body.Bytes())
		if want := "sha256-" + base64.StdEncoding.EncodeToString(sum[:]); integrity[url] != want {
			t.Errorf("integrity of %s: %v, want %s", url, integrity[url], want)
		}
	}
	// Scenario "URLs the page loads".
	page := workerGet(t, h, http.MethodGet, "/", nil).Body.String()
	src := strings.TrimPrefix(regexp.MustCompile(render.RuntimeScriptPattern).FindString(page), `<script type="module" src="`)
	if src = strings.TrimSuffix(src, `"`); !runtime[src] {
		t.Errorf("the script element's src %q is not in runtimeFiles", src)
	}
	// Scenario "Preloaded modules": the runtime's modules, then exprs.js
	// and pages.js under the names the page announces.
	for _, m := range preloadLink.FindAllStringSubmatch(page, -1) {
		if !runtime[m[1]] && m[1] != exprs && m[1] != pages {
			t.Errorf("the preload link's href %q is not in runtimeFiles or the build's exprs.js or pages.js", m[1])
		}
	}
	if !strings.Contains(page, ` data-templstack-exprs="`+strings.TrimPrefix(exprs, dir)+`" data-templstack-pages="`+strings.TrimPrefix(pages, dir)+`"`) {
		t.Errorf("the page does not name %s and %s: %s", exprs, pages, page)
	}
}

// A new build's build module lists the new exprs.js under its new content
// name, with its integrity; the old name is gone from both.
func TestServiceWorkerListsNewNames(t *testing.T) {
	t.Cleanup(render.SwitchDev(false))
	h := ServiceWorker(workerApp(), Worker{})
	dir := AssetsPath + runtimeDir() + "/"
	old := dir + contentName("exprs", exprsAsset())
	registerScript(fmt.Sprintf("uiBuildTest%d", buildKeys.Add(1)), "[]")
	current := dir + contentName("exprs", exprsAsset())
	exports := readBuildModule(t, workerGet(t, h, http.MethodGet, "/_templstack/serviceWorkerBuild.js", nil).Body.String())
	files, integrity := exports["buildFiles"].([]any), exports["integrity"].(map[string]any)
	if !slices.Contains(files, any(current)) || integrity[current] == nil || current == old {
		t.Errorf("buildFiles %v, integrity %v: want %s", files, integrity, current)
	}
	if slices.Contains(files, any(old)) || integrity[old] != nil {
		t.Errorf("buildFiles %v still lists %s", files, old)
	}
}

// TestServiceWorkerBuildModuleEmpty: no stylesheet, no public files and no
// network list still give lists, not null: the build files are exprs.js
// and pages.js.
func TestServiceWorkerBuildModuleEmpty(t *testing.T) {
	t.Cleanup(render.SwitchDev(false))
	t.Cleanup(ResetStyles(t))
	rec := workerGet(t, ServiceWorker(workerApp(), Worker{}), http.MethodGet, "/_templstack/serviceWorkerBuild.js", nil)
	dir := AssetsPath + runtimeDir() + "/"
	files := `["` + dir + contentName("exprs", exprsAsset()) + `","` + dir + contentName("pages", pagesAsset()) + `"]`
	if !strings.Contains(rec.Body.String(), "export const buildFiles = "+files+";\nexport const publicFiles = [];\nexport const network = [];\n") {
		t.Errorf("body\n%s", rec.Body)
	}
}

func TestServiceWorkerDevelopment(t *testing.T) {
	t.Cleanup(render.SwitchDev(true))
	builtIn := ServiceWorker(workerApp(), Worker{PublicFiles: []string{"/icon.svg"}, Network: []string{"/cleanup"}})
	exports := readBuildModule(t, workerGet(t, builtIn, http.MethodGet, "/_templstack/serviceWorkerBuild.js", nil).Body.String())
	if exports["version"] != currentBuild() {
		t.Errorf("version %v", exports["version"])
	}
	// The network list is no cache: an author's worker needs it here too.
	if got := exports["network"].([]any); len(got) != 1 || got[0] != "/cleanup" {
		t.Errorf("network %v, want [/cleanup]", got)
	}
	for _, name := range []string{"buildFiles", "publicFiles", "runtimeFiles"} {
		if got := exports[name].([]any); len(got) != 0 {
			t.Errorf("%s %v, want empty", name, got)
		}
	}
	if got := exports["integrity"].(map[string]any); len(got) != 0 {
		t.Errorf("integrity %v", got)
	}
	// The built-in worker is not registered: its path gets the remover.
	if rec := workerGet(t, builtIn, http.MethodGet, "/_templstack/serviceWorker.js", nil); rec.Body.String() != removerWorker {
		t.Errorf("worker in development\n%s", rec.Body)
	}
	if page := workerGet(t, builtIn, http.MethodGet, "/", nil).Body.String(); strings.Contains(page, "data-templstack-worker") {
		t.Errorf("built-in worker announced in development: %s", page)
	}
	// An author's worker is.
	own := ServiceWorker(workerApp(), Worker{Source: "self.x = 1;\n"})
	if rec := workerGet(t, own, http.MethodGet, "/_templstack/serviceWorker.js", nil); !strings.HasSuffix(rec.Body.String(), "\nself.x = 1;\n") {
		t.Errorf("author's worker in development\n%s", rec.Body)
	}
	if page := workerGet(t, own, http.MethodGet, "/", nil).Body.String(); !strings.Contains(page, ` data-templstack-worker=""`) {
		t.Errorf("author's worker not announced in development: %s", page)
	}
}

// TestServiceWorkerAnnounced: only pages under the wrapper announce it.
func TestServiceWorkerAnnounced(t *testing.T) {
	t.Cleanup(render.SwitchDev(false))
	if page := workerGet(t, ServiceWorker(workerApp(), Worker{}), http.MethodGet, "/", nil).Body.String(); !strings.Contains(page, `data-templstack-build="`+currentBuild()+`" data-templstack-head="`) ||
		!strings.Contains(page, ` data-templstack-worker=""`+contentAttributes()+`></script>`) {
		t.Errorf("page under the wrapper: %s", page)
	}
	if page := workerGet(t, workerApp(), http.MethodGet, "/", nil).Body.String(); strings.Contains(page, "data-templstack-worker") {
		t.Errorf("page without the wrapper: %s", page)
	}
}

// TestServiceWorkerRemover: without the wrapper, Assets answers the
// worker's path with the removing worker and has no build module.
func TestServiceWorkerRemover(t *testing.T) {
	rec := workerGet(t, workerApp(), http.MethodGet, "/_templstack/serviceWorker.js", nil)
	if rec.Code != http.StatusOK || rec.Body.String() != removerWorker {
		t.Fatalf("status %d\n%s", rec.Code, rec.Body)
	}
	if rec.Header().Get("Service-Worker-Allowed") != "/" || rec.Header().Get("Cache-Control") != "no-cache" || rec.Header().Get("Content-Type") != "text/javascript; charset=utf-8" {
		t.Errorf("header %v", rec.Header())
	}
	if rec := workerGet(t, workerApp(), http.MethodGet, "/_templstack/serviceWorkerBuild.js", nil); rec.Code != http.StatusNotFound {
		t.Errorf("build module without the wrapper: %d", rec.Code)
	}
}

func TestServiceWorkerRefuses(t *testing.T) {
	for _, tc := range []struct {
		worker Worker
		want   string
	}{
		{Worker{PublicFiles: []string{"/_templstack/runtime.js"}}, `"/_templstack/runtime.js": below /_templstack/`},
		{Worker{PublicFiles: []string{"/_templstack"}}, `"/_templstack": below`},
		{Worker{PublicFiles: []string{"/ok.svg", "/a/../icon.svg"}}, `"/a/../icon.svg": not a clean path`},
		{Worker{PublicFiles: []string{"icon.svg"}}, `"icon.svg": not an absolute path`},
		{Worker{PublicFiles: []string{"//cdn.example/icon.svg"}}, `not an absolute path`},
		{Worker{PublicFiles: []string{"/icon.svg?v=1"}}, `"/icon.svg?v=1": only letters`},
		{Worker{PublicFiles: []string{"/my icon.svg"}}, `only letters`},
		{Worker{PublicFiles: []string{"/dir/"}}, `not a clean path`},
		{Worker{Network: []string{"/_templstack/call/app.save"}}, `Network: "/_templstack/call/app.save": below /_templstack/`},
		{Worker{Network: []string{"/cleanup", "/cleanup/"}}, `Network: "/cleanup/": not a clean path`},
		{Worker{Network: []string{"cleanup"}}, `Network: "cleanup": not an absolute path`},
		{Worker{Network: []string{"/cleanup?all=1"}}, `Network: "/cleanup?all=1": only letters`},
		{Worker{Source: "\xff"}, "Source is not valid UTF-8"},
	} {
		func() {
			defer func() {
				if got, _ := recover().(string); !strings.Contains(got, tc.want) {
					t.Errorf("%+v: panic %q, want it to contain %q", tc.worker, got, tc.want)
				}
			}()
			ServiceWorker(http.NotFoundHandler(), tc.worker)
		}()
	}
}

// In development mode the wrapper's own files are refused for a host name
// that is not local, as Assets refuses every file below it: a page of
// another site under a name of its own that resolves to the server's
// address (DNS rebinding) reads neither the author's worker nor the build.
func TestServiceWorkerRefusesDevHost(t *testing.T) {
	setDev(t, true)
	own := ServiceWorker(workerApp(), Worker{Source: "self.x = 1;\n"})
	for _, path := range []string{"/_templstack/serviceWorker.js", "/_templstack/serviceWorkerBuild.js"} {
		r := httptest.NewRequest(http.MethodGet, path, nil)
		r.Host = "rebind.example:8080"
		rec := httptest.NewRecorder()
		own.ServeHTTP(rec, r)
		if rec.Code != http.StatusForbidden || strings.Contains(rec.Body.String(), currentBuild()) || strings.Contains(rec.Body.String(), "self.x") {
			t.Errorf("%s for another host: %d %s", path, rec.Code, rec.Body)
		}
		if rec := workerGet(t, own, http.MethodGet, path, nil); rec.Code != http.StatusOK {
			t.Errorf("%s for a local host: %d", path, rec.Code)
		}
	}
}

// TestServiceWorkerNetworkPreload: the navigation preload of a page of
// Network is answered 204 without reaching next, so the page runs once, for
// the browser's own request that follows; anything else reaches next.
func TestServiceWorkerNetworkPreload(t *testing.T) {
	preload := http.Header{"Service-Worker-Navigation-Preload": {"true"}}
	for _, dev := range []bool{false, true} {
		t.Run(fmt.Sprintf("dev=%v", dev), func(t *testing.T) {
			t.Cleanup(render.SwitchDev(dev))
			calls := 0
			h := ServiceWorker(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { calls++ }), Worker{Network: []string{"/cleanup"}})
			for _, target := range []string{"/cleanup", "/cleanup/", "/cleanup?token=1", "/clean%75p", "/cleanup%2F"} {
				for _, method := range []string{http.MethodGet, http.MethodHead} {
					rec := workerGet(t, h, method, target, preload)
					if rec.Code != http.StatusNoContent || rec.Body.Len() != 0 || rec.Header().Get("Cache-Control") != "no-store" || rec.Header().Get("Vary") != "Service-Worker-Navigation-Preload" {
						t.Errorf("%s %s preload: %d %v %q", method, target, rec.Code, rec.Header(), rec.Body)
					}
				}
			}
			if calls != 0 {
				t.Fatalf("next ran %d times for preloads", calls)
			}
			for _, c := range []struct {
				method, target string
				header         http.Header
			}{
				{http.MethodGet, "/cleanup", nil},          // the browser's own request
				{http.MethodGet, "/", preload},             // an ordinary page's preload, which the worker uses
				{http.MethodGet, "/cleanup/more", preload}, // an exact path
				{http.MethodPost, "/cleanup", preload},     // a preload is a GET
			} {
				calls = 0
				workerGet(t, h, c.method, c.target, c.header)
				if calls != 1 {
					t.Errorf("%s %s %v: next ran %d times, want 1", c.method, c.target, c.header, calls)
				}
			}
		})
	}
}

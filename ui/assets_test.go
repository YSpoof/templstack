package ui_test

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io/fs"
	"maps"
	"net/http"
	"net/http/httptest"
	"regexp"
	"slices"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/yspoof/templstack/browser"
	internalrender "github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/ui"
	"github.com/yspoof/templstack/ui/gen"
)

func request(method, path string, header ...string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, nil)
	for i := 0; i+1 < len(header); i += 2 {
		req.Header.Set(header[i], header[i+1])
	}
	rec := httptest.NewRecorder()
	ui.Assets().ServeHTTP(rec, req)
	return rec
}

func etagOf(body string) string {
	sum := sha256.Sum256([]byte(body))
	return `"` + hex.EncodeToString(sum[:]) + `"`
}

func TestAssetsEmbeddedFiles(t *testing.T) {
	names, err := fs.Glob(browser.Files, "*.js")
	if err != nil {
		t.Fatal(err)
	}
	// runtime.js imports navigate.js, which imports current.js; a fixed list
	// would miss them.
	for _, module := range []string{"navigate.js", "runtime.js", "expr.js", "current.js"} {
		if !slices.Contains(names, module) {
			t.Fatalf("embedded files %v lack %s", names, module)
		}
	}
	for _, name := range names {
		want, err := browser.Files.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		rec := request(http.MethodGet, ui.AssetsPath+name)
		if rec.Code != http.StatusOK || rec.Body.String() != string(want) {
			t.Errorf("%s: status %d, body differs: %v", name, rec.Code, rec.Body.String() != string(want))
		}
		header := rec.Header()
		if got := header.Get("Content-Type"); got != "text/javascript; charset=utf-8" {
			t.Errorf("%s: Content-Type %q", name, got)
		}
		if got := header.Get("Cache-Control"); got != "no-cache" {
			t.Errorf("%s: Cache-Control %q", name, got)
		}
		if got := header.Get("ETag"); got != etagOf(string(want)) {
			t.Errorf("%s: ETag %q, want %q", name, got, etagOf(string(want)))
		}
	}
}

// Scenario "Unchanged file".
func TestAssetsNotModified(t *testing.T) {
	etag := request(http.MethodGet, ui.AssetsPath+"runtime.js").Header().Get("ETag")
	for _, match := range []string{etag, "W/" + etag, `"other", ` + etag, "*"} {
		rec := request(http.MethodGet, ui.AssetsPath+"runtime.js", "If-None-Match", match)
		if rec.Code != http.StatusNotModified || rec.Body.Len() != 0 {
			t.Errorf("If-None-Match %s: status %d, %d body bytes; want 304 and none", match, rec.Code, rec.Body.Len())
		}
	}
	rec := request(http.MethodGet, ui.AssetsPath+"runtime.js", "If-None-Match", `"stale"`)
	if rec.Code != http.StatusOK {
		t.Errorf("stale validator: status %d, want 200", rec.Code)
	}
}

func TestAssetsHead(t *testing.T) {
	rec := request(http.MethodHead, ui.AssetsPath+"expr.js")
	if rec.Code != http.StatusOK || rec.Body.Len() != 0 || rec.Header().Get("ETag") == "" {
		t.Errorf("HEAD: status %d, %d body bytes, ETag %q", rec.Code, rec.Body.Len(), rec.Header().Get("ETag"))
	}
}

func TestAssetsNotFound(t *testing.T) {
	for _, path := range []string{ui.AssetsPath, ui.AssetsPath + "embed.go", ui.AssetsPath + "x/runtime.js", "/runtime.js", "/other/exprs.js"} {
		if rec := request(http.MethodGet, path); rec.Code != http.StatusNotFound {
			t.Errorf("%s: status %d, want 404", path, rec.Code)
		}
	}
}

// TestAssetsOneSpelling: a name is served under its plain spelling only,
// also with Assets mounted alone, where no generated handler redirected
// another spelling first.
func TestAssetsOneSpelling(t *testing.T) {
	for _, path := range []string{"/_templstack/%72untime.js", "/_templstack/runtime%2Ejs", "/_templstack/call/x%2Fy", "/_templstack/l%69ve"} {
		if rec := request(http.MethodGet, path); rec.Code != http.StatusNotFound || rec.Header().Get("Cache-Control") != "no-store" {
			t.Errorf("%s: status %d, Cache-Control %q, want 404 no-store", path, rec.Code, rec.Header().Get("Cache-Control"))
		}
	}
	if rec := request(http.MethodGet, ui.AssetsPath+"runtime.js"); rec.Code != http.StatusOK {
		t.Errorf("runtime.js: status %d, want 200", rec.Code)
	}
}

func TestAssetsMethods(t *testing.T) {
	rec := request(http.MethodPost, ui.AssetsPath+"runtime.js")
	if rec.Code != http.StatusMethodNotAllowed || rec.Header().Get("Allow") != "GET, HEAD" {
		t.Errorf("POST: status %d, Allow %q", rec.Code, rec.Header().Get("Allow"))
	}
}

// exprsRuns counts the runs of TestAssetsExprs.
var exprsRuns atomic.Int64

func TestAssetsExprs(t *testing.T) {
	// The registry is global: keys are unique to this test.
	gen.RegisterScript("uiTestB", `[[(a) => a.get(), "s"]]`)
	gen.RegisterScript("uiTestA", `[[(x) => $.text(x), "i"]]`)
	gen.RegisterScript("uiTestA", `[[(x) => $.text(x), "i"]]`) // same source again is fine

	rec := request(http.MethodGet, ui.AssetsPath+"exprs.js")
	body := rec.Body.String()
	if rec.Code != http.StatusOK || rec.Header().Get("ETag") != etagOf(body) {
		t.Fatalf("status %d, ETag %q for body %q", rec.Code, rec.Header().Get("ETag"), body)
	}
	if !strings.HasPrefix(body, "import * as $ from \"./expr.js\";\nexport default {") || !strings.HasSuffix(body, "};\n") {
		t.Errorf("body %q is not the expected module", body)
	}
	pair := `"uiTestA": [[(x) => $.text(x), "i"]], "uiTestB": [[(a) => a.get(), "s"]]`
	if !strings.Contains(body, pair) {
		t.Errorf("body %q does not hold %q in key order", body, pair)
	}

	// A new registration changes the module and its validator. The key is
	// new on every run, so the test also passes with -count above 1.
	key := fmt.Sprintf("uiTestC%d", exprsRuns.Add(1))
	gen.RegisterScript(key, `[]`)
	again := request(http.MethodGet, ui.AssetsPath+"exprs.js", "If-None-Match", rec.Header().Get("ETag"))
	if again.Code != http.StatusOK || !strings.Contains(again.Body.String(), `"`+key+`": []`) {
		t.Errorf("after a registration: status %d, body %q", again.Code, again.Body.String())
	}
}

func TestRegisterScriptConflict(t *testing.T) {
	gen.RegisterScript("uiTestConflict", `[]`)
	defer func() {
		p := recover()
		if message, _ := p.(string); !strings.Contains(message, "uiTestConflict") {
			t.Errorf("recovered %v, want a panic naming the key", p)
		}
	}()
	gen.RegisterScript("uiTestConflict", `[[]]`)
}

// runtimeDir returns the runtime directory computed from the embedded
// files as the spec defines it: the first 12 bytes of a SHA-256 over every
// module's name and ETag, sorted, in hex.
func runtimeDir(t *testing.T) string {
	t.Helper()
	names, err := fs.Glob(browser.Files, "*.js")
	if err != nil {
		t.Fatal(err)
	}
	slices.Sort(names)
	h := sha256.New()
	for _, name := range names {
		body, err := browser.Files.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		fmt.Fprintf(h, "%s\x00%s\x00", name, etagOf(string(body)))
	}
	return ui.AssetsPath + "runtime-" + hex.EncodeToString(h.Sum(nil)[:12]) + "/"
}

// localRequest is request with Host localhost, which development mode
// serves.
func localRequest(method, path string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, nil)
	req.Host = "localhost"
	rec := httptest.NewRecorder()
	ui.Assets().ServeHTTP(rec, req)
	return rec
}

// scriptsOf renders ui.Scripts in a render context and returns the
// runtime directory its src names and the build it announces.
func scriptsOf(t *testing.T) (dir, build string) {
	t.Helper()
	var b strings.Builder
	if err := ui.Scripts().Render(ui.NewContext(context.Background()), &b); err != nil {
		t.Fatal(err)
	}
	m := regexp.MustCompile(`<script type="module" src="(/_templstack/runtime-[0-9a-f]{24}/)runtime\.js"[^>]* data-templstack-build="([0-9a-f]{24})"`).FindStringSubmatch(b.String())
	if m == nil {
		t.Fatalf("no script element with a runtime directory in %s", b.String())
	}
	return m[1], m[2]
}

// Scenarios of "Runtime directory named by content" and "Script element".
func TestAssetsRuntimeDirectory(t *testing.T) {
	dir := runtimeDir(t)
	names, err := fs.Glob(browser.Files, "*.js")
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range names {
		want, _ := browser.Files.ReadFile(name)
		rec := request(http.MethodGet, dir+name)
		h := rec.Header()
		if rec.Code != http.StatusOK || rec.Body.String() != string(want) || h.Get("Cache-Control") != "public, max-age=31536000, immutable" || h.Get("ETag") != etagOf(string(want)) {
			t.Errorf("%s: %d, Cache-Control %q, ETag %q", dir+name, rec.Code, h.Get("Cache-Control"), h.Get("ETag"))
		}
	}
	// exprs.js and pages.js there are the plain path's, revalidated.
	for _, name := range []string{"exprs.js", "pages.js"} {
		plain, inDir := request(http.MethodGet, ui.AssetsPath+name), request(http.MethodGet, dir+name)
		if inDir.Code != http.StatusOK || inDir.Body.String() != plain.Body.String() || inDir.Header().Get("Cache-Control") != "no-cache" || inDir.Header().Get("ETag") != plain.Header().Get("ETag") {
			t.Errorf("%s: %d, Cache-Control %q; plain %d", dir+name, inDir.Code, inDir.Header().Get("Cache-Control"), plain.Code)
		}
	}
	// The script element names the directory.
	src, build := scriptsOf(t)
	if src != dir {
		t.Errorf("script element in %s, want %s", src, dir)
	}
	// Scenario "Same runtime, new build": a late table changes the build,
	// not the directory.
	gen.RegisterScript(fmt.Sprintf("uiTestDir%d", exprsRuns.Add(1)), `[]`)
	if src2, build2 := scriptsOf(t); src2 != dir || build2 == build {
		t.Errorf("after a registration: directory %s (was %s), build %s (was %s)", src2, dir, build2, build)
	}
}

// Scenario "Development mode": the same directory and module bodies.
func TestAssetsRuntimeDirectoryDevelopment(t *testing.T) {
	t.Cleanup(internalrender.SwitchDev(false))
	names, err := fs.Glob(browser.Files, "*.js")
	if err != nil {
		t.Fatal(err)
	}
	served := func() (string, map[string]string) {
		dir, _ := scriptsOf(t)
		bodies := map[string]string{}
		for _, name := range names {
			rec := localRequest(http.MethodGet, dir+name)
			if rec.Code != http.StatusOK {
				t.Fatalf("%s: %d", dir+name, rec.Code)
			}
			bodies[name] = rec.Body.String()
		}
		return dir, bodies
	}
	prodDir, prod := served()
	internalrender.SwitchDev(true)
	devDir, dev := served()
	internalrender.SwitchDev(false)
	if devDir != prodDir || !maps.Equal(dev, prod) {
		t.Errorf("development: directory %s, production %s; bodies equal: %v", devDir, prodDir, maps.Equal(dev, prod))
	}
}

// Scenarios of "Missing hashed names are never cached".
func TestAssetsMissingHashedNames(t *testing.T) {
	dir := runtimeDir(t)
	for _, path := range []string{
		ui.AssetsPath + "runtime-000000000000000000000000/dom.js",
		ui.AssetsPath + "runtime-000000000000000000000000/exprs.js",
		dir + "none.js",
		dir + "a/dom.js",
		dir,
		dir + "serviceWorker.js",
		dir + "styles.css",
		strings.TrimSuffix(dir, "/"),
		ui.AssetsPath + "none.js",
	} {
		rec := request(http.MethodGet, path)
		if rec.Code != http.StatusNotFound || rec.Header().Get("Cache-Control") != "no-store" {
			t.Errorf("%s: %d, Cache-Control %q; want 404, no-store", path, rec.Code, rec.Header().Get("Cache-Control"))
		}
	}
}

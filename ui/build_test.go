package ui

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"regexp"
	"runtime"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/internal/render"
)

// TestBuildIdentity computes BUILD from injected contents: equal contents
// give equal identities, a change of any part another one.
func TestBuildIdentity(t *testing.T) {
	modules := func(runtime string) map[string]*asset {
		return map[string]*asset{"runtime.js": newAsset([]byte(runtime)), "expr.js": newAsset([]byte("export {};"))}
	}
	exprs, pages := newAsset([]byte("export default {};")), newAsset([]byte(`export default ["/"];`))
	base := buildIdentity(modules("start();"), exprs, pages, "")
	if !regexp.MustCompile(`^[0-9a-f]{24}$`).MatchString(base) {
		t.Fatalf("BUILD %q is not 24 hexadecimal digits", base)
	}
	if again := buildIdentity(modules("start();"), newAsset([]byte("export default {};")), newAsset([]byte(`export default ["/"];`)), ""); again != base {
		t.Errorf("same contents: %s and %s", base, again)
	}
	for name, other := range map[string]string{
		"another runtime":          buildIdentity(modules("start(1);"), exprs, pages, ""),
		"another expression table": buildIdentity(modules("start();"), newAsset([]byte(`export default {"a": []};`)), pages, ""),
		"another page list":        buildIdentity(modules("start();"), exprs, newAsset([]byte(`export default ["/", "/about"];`)), ""),
		"tables swapped":           buildIdentity(modules("start();"), pages, exprs, ""),
		"another program":          buildIdentity(modules("start();"), exprs, pages, "abc"),
		"a module renamed": buildIdentity(map[string]*asset{"runtime2.js": newAsset([]byte("start();")), "expr.js": newAsset([]byte("export {};"))},
			exprs, pages, ""),
	} {
		if other == base {
			t.Errorf("%s: the same BUILD %s", name, base)
		}
	}
	if again := buildIdentity(modules("start();"), exprs, pages, "abc"); again != buildIdentity(modules("start();"), exprs, pages, "abc") {
		t.Errorf("the same program: two BUILDs")
	}
}

// The running program's digest is read from its executable, the test
// binary here, and is part of the current build.
func TestBuildCoversTheProgram(t *testing.T) {
	digest := programDigest()
	if !regexp.MustCompile(`^[0-9a-f]{64}$`).MatchString(digest) {
		t.Fatalf("program digest %q", digest)
	}
	if currentBuild() != buildIdentity(staticAssets(), exprsAsset(), pagesAsset(), digest) {
		t.Error("the current build leaves the program out")
	}
}

// buildKeys makes script keys unique per run, so the test can register a
// new table again under -count=2.
var buildKeys atomic.Int64

// TestBuildFollowsRegistration: a table registered after pages were served
// changes exprs.js, and BUILD with it.
func TestBuildFollowsRegistration(t *testing.T) {
	before := currentBuild()
	if currentBuild() != before {
		t.Fatal("BUILD changed without a registration")
	}
	registerScript(fmt.Sprintf("uiBuildTest%d", buildKeys.Add(1)), `[]`)
	if after := currentBuild(); after == before {
		t.Errorf("BUILD %s did not change with exprs.js", after)
	}
}

// pageKeys makes page patterns unique per run, so the test can register new
// ones again under -count=2.
var pageKeys atomic.Int64

// TestBuildFollowsPageRegistration: a page list registered late, not an
// expression table, changes pages.js, and BUILD with it.
func TestBuildFollowsPageRegistration(t *testing.T) {
	before := currentBuild()
	RegisterPages(fmt.Sprintf("/uiBuildPages%d", pageKeys.Add(1)))
	after := currentBuild()
	if after == before {
		t.Fatalf("BUILD %s did not change with pages.js", after)
	}
	if currentBuild() != after {
		t.Error("BUILD changed without a registration")
	}
	// A pattern registered twice counts once: BUILD stays.
	RegisterPages(fmt.Sprintf("/uiBuildPages%d", pageKeys.Load()))
	if currentBuild() != after {
		t.Error("registering a known pattern again changed BUILD")
	}
}

// scriptBuild finds the build the script element announces.
var scriptBuild = regexp.MustCompile(render.RuntimeScriptPattern + ` data-templstack-token="[A-Z2-7]{26}" data-templstack-build="([0-9a-f]{24})" data-templstack-head="[0-9a-f]{24}" data-templstack-exprs="exprs-[0-9a-f]{24}\.js" data-templstack-pages="pages-[0-9a-f]{24}\.js"></script>`)

// headPage renders a document whose head loads the runtime.
var headPage = Page(func(r *http.Request) templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		if _, err := io.WriteString(w, "<!DOCTYPE html><html><head>"); err != nil {
			return err
		}
		if err := Scripts().Render(ctx, w); err != nil {
			return err
		}
		if r.URL.Path == "/missing" {
			return NotFound(text("</head><body>gone</body></html>")).Render(ctx, w)
		}
		_, err := io.WriteString(w, "</head><body>page</body></html>")
		return err
	})
})

// TestPageHeader: every rendered page names BUILD in its header and in its
// script element, for GET and HEAD and for the not-found status; a failed
// render does not.
func TestPageHeader(t *testing.T) {
	for _, c := range []struct {
		method, path string
		status       int
	}{{http.MethodGet, "/", 200}, {http.MethodHead, "/", 200}, {http.MethodGet, "/missing", 404}} {
		rec := httptest.NewRecorder()
		headPage.ServeHTTP(rec, httptest.NewRequest(c.method, c.path, nil))
		header := rec.Header().Get(pageHeader)
		if rec.Code != c.status || header != currentBuild() {
			t.Errorf("%s %s: %d, %s %q; want %d and %q", c.method, c.path, rec.Code, pageHeader, header, c.status, currentBuild())
		}
		if m := scriptBuild.FindStringSubmatch(rec.Body.String()); c.method == http.MethodGet && (m == nil || m[1] != header) {
			t.Errorf("%s %s: the script element does not announce %q: %s", c.method, c.path, header, rec.Body)
		}
	}
	failed := Page(func(*http.Request) templ.Component { return nil })
	rec := httptest.NewRecorder()
	failed.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	if _, ok := rec.Header()[pageHeader]; ok || rec.Code != http.StatusInternalServerError {
		t.Errorf("failed render: %d with %s %q", rec.Code, pageHeader, rec.Header().Get(pageHeader))
	}
}

// TestNoPageHeaderElsewhere: what is not a rendered page carries no page
// header, the framework's files and endpoints included, and above all an
// HTML file another handler of the same server writes with a copy of a
// page's head (the case the header exists for).
func TestNoPageHeaderElsewhere(t *testing.T) {
	page := httptest.NewRecorder()
	headPage.ServeHTTP(page, httptest.NewRequest(http.MethodGet, "/", nil))
	copied := page.Body.String()

	mux := http.NewServeMux()
	mux.Handle("/", headPage)
	mux.Handle(AssetsPath, Assets())
	mux.HandleFunc("/uploads/page.html", func(rw http.ResponseWriter, r *http.Request) {
		rw.Header().Set("Content-Type", "text/html; charset=utf-8")
		io.WriteString(rw, copied)
	})
	post := func(path, body string) *http.Request {
		r := httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("X-Templstack-Request", "1")
		r.Header.Set("Sec-Fetch-Site", "same-origin")
		return r
	}
	for name, r := range map[string]*http.Request{
		"uploaded copy":  httptest.NewRequest(http.MethodGet, "/uploads/page.html", nil),
		"runtime.js":     httptest.NewRequest(http.MethodGet, AssetsPath+"runtime.js", nil),
		"exprs.js":       httptest.NewRequest(http.MethodGet, AssetsPath+"exprs.js", nil),
		"pages.js":       httptest.NewRequest(http.MethodGet, AssetsPath+"pages.js", nil),
		"procedure call": post(callPath+"uiCallTest.none", `[]`),
		"shard":          post(shardPath+"uiShardTest.none", `{"instance":"1","args":[],"signals":{}}`),
	} {
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, r)
		if _, ok := rec.Header()[pageHeader]; ok || rec.Code != http.StatusOK {
			t.Errorf("%s: %d with %s %q", name, rec.Code, pageHeader, rec.Header().Get(pageHeader))
		}
	}
	if rec := httptest.NewRecorder(); true {
		mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
		if rec.Header().Get(pageHeader) == "" {
			t.Error("the page itself carries no header")
		}
	}
}

// TestPageHeaderAgreesDuringRegistration: a registration that lands while a
// page renders changes BUILD, yet the response's header and its script
// element name the same value.
func TestPageHeaderAgreesDuringRegistration(t *testing.T) {
	registering := Page(func(*http.Request) templ.Component {
		return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
			if _, err := io.WriteString(w, "<html><head>"); err != nil {
				return err
			}
			registerScript(fmt.Sprintf("uiBuildTest%d", buildKeys.Add(1)), `[]`)
			if err := Scripts().Render(ctx, w); err != nil {
				return err
			}
			registerScript(fmt.Sprintf("uiBuildTest%d", buildKeys.Add(1)), `[]`)
			_, err := io.WriteString(w, "</head></html>")
			return err
		})
	})
	rec := httptest.NewRecorder()
	registering.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	header := rec.Header().Get(pageHeader)
	m := scriptBuild.FindStringSubmatch(rec.Body.String())
	if m == nil || m[1] != header {
		t.Errorf("header %q, script element %q", header, m)
	}
	if header == currentBuild() {
		t.Error("the registrations did not change BUILD, so the test proves nothing")
	}
}

// TestPageHeaderAgreesDuringPageRegistration is the same with RegisterPages
// landing while the page renders, not registerScript.
func TestPageHeaderAgreesDuringPageRegistration(t *testing.T) {
	registering := Page(func(*http.Request) templ.Component {
		return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
			if _, err := io.WriteString(w, "<html><head>"); err != nil {
				return err
			}
			RegisterPages(fmt.Sprintf("/uiBuildPages%d", pageKeys.Add(1)))
			if err := Scripts().Render(ctx, w); err != nil {
				return err
			}
			RegisterPages(fmt.Sprintf("/uiBuildPages%d", pageKeys.Add(1)))
			_, err := io.WriteString(w, "</head></html>")
			return err
		})
	})
	rec := httptest.NewRecorder()
	registering.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	header := rec.Header().Get(pageHeader)
	m := scriptBuild.FindStringSubmatch(rec.Body.String())
	if m == nil || m[1] != header {
		t.Errorf("header %q, script element %q", header, m)
	}
	if header == currentBuild() {
		t.Error("the page registrations did not change BUILD, so the test proves nothing")
	}
}

// TestNoPageHeaderOnFailure: a render that returns an error or panics is a
// 500 without the page and without its header.
func TestNoPageHeaderOnFailure(t *testing.T) {
	captureShardLog(t)
	for name, c := range map[string]templ.Component{
		"error": templ.ComponentFunc(func(context.Context, io.Writer) error { return fmt.Errorf("broken") }),
		"panic": templ.ComponentFunc(func(context.Context, io.Writer) error { panic("broken") }),
	} {
		rec := httptest.NewRecorder()
		Page(func(*http.Request) templ.Component { return c }).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
		if _, ok := rec.Header()[pageHeader]; ok || rec.Code != http.StatusInternalServerError {
			t.Errorf("%s: %d with %s %q", name, rec.Code, pageHeader, rec.Header().Get(pageHeader))
		}
	}
}

// TestPageHeaderOnlyForGetAndHead: a page answered to another method, such
// as the not-found page for a POST to an unknown path, carries no header:
// the runtime fetches pages with GET only.
func TestPageHeaderOnlyForGetAndHead(t *testing.T) {
	for _, method := range []string{http.MethodPost, http.MethodPut, http.MethodDelete, http.MethodOptions} {
		rec := httptest.NewRecorder()
		headPage.ServeHTTP(rec, httptest.NewRequest(method, "/missing", nil))
		if _, ok := rec.Header()[pageHeader]; ok || rec.Code != http.StatusNotFound {
			t.Errorf("%s /missing: %d with %s %q", method, rec.Code, pageHeader, rec.Header().Get(pageHeader))
		}
	}
}

// A server that cannot hash its executable falls back to the browser's
// files and says so once, at warning level, not as a failure.
func TestProgramDigestFallback(t *testing.T) {
	log := captureCallLog(t)
	failures := recordFailures(t)
	digest := startProgramDigest(func() []string { return []string{"/nonexistent/templstack-test"} })
	if got := digest(); got != "" {
		t.Errorf("digest %q, want none", got)
	}
	digest()
	if n := strings.Count(log.String(), "cannot be hashed"); n != 1 || !strings.Contains(log.String(), "level=WARN") {
		t.Errorf("logged %d times:\n%s", n, log)
	}
	if got := failures(); len(got) != 0 {
		t.Errorf("reported %v", got)
	}
}

// The digest is taken from the running image when the platform has one
// (/proc/self/exe on Linux), before the first page needs it.
func TestProgramDigestFromTheRunningImage(t *testing.T) {
	paths := programPaths()
	if runtime.GOOS == "linux" && paths[0] != "/proc/self/exe" {
		t.Errorf("paths %v: the running image first", paths)
	}
	if startProgramDigest(programPaths)() != programDigest() {
		t.Error("two digests of one program differ")
	}
}

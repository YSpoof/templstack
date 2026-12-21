package ui

import (
	"maps"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
	"testing/fstest"
)

// The framework's own 404 of a file under AssetsPath names the server's
// build, as every page answer does: the runtime probes a code module that
// failed to import and tells a deploy (another build) from a middleware's
// refusal. A module refused by its middleware carries the header only when
// the middleware wrote it (a page of this build it renders): serveChain
// sends what the chain answers as written, so nothing here adds it.
func TestNotFoundNamesTheBuild(t *testing.T) {
	dir := AssetsPath + runtimeDir() + "/"
	for _, path := range []string{
		AssetsPath + "runtime-000000000000000000000000/" + codeName("example.com/app/admin"), // another runtime
		dir + "code-000000000000000000000000.js",                                             // a code name this build lacks: the runtime's build probe
		AssetsPath + "runtime-000000000000000000000000/code-000000000000000000000000.js",     // the build probe of a page of another runtime
		dir + "none.js",
	} {
		for _, method := range []string{http.MethodGet, http.MethodHead} {
			rec := httptest.NewRecorder()
			Assets().ServeHTTP(rec, httptest.NewRequest(method, path, nil))
			if rec.Code != http.StatusNotFound || rec.Header().Get("Cache-Control") != "no-store" || rec.Header().Get(pageHeader) != currentBuild() {
				t.Errorf("%s %s: %d, Cache-Control %q, %s %q; want 404, no-store, the build %q",
					method, path, rec.Code, rec.Header().Get("Cache-Control"), pageHeader, rec.Header().Get(pageHeader), currentBuild())
			}
		}
	}
}

// The 404 of a stylesheet name of an old build (the fingerprint changed
// with a deploy) and of a ui.Files miss are the framework's own answers, and
// carry the build as the 404 of a code module does.
func TestStylesAndFilesNotFoundNameTheBuild(t *testing.T) {
	set := Files("/notfoundbuild/", fstest.MapFS{"a.txt": {Data: []byte("a")}})
	for _, c := range []struct {
		what string
		h    http.Handler
		path string
	}{
		{"an old stylesheet name", Assets(), AssetsPath + stylesPrefix + "000000000000000000000000" + stylesSuffix},
		{"a file the set lacks", set, "/notfoundbuild/none.txt"},
		{"a path of the set that spells a file another way", set, "/notfoundbuild/a%2Etxt"},
	} {
		for _, method := range []string{http.MethodGet, http.MethodHead} {
			rec := httptest.NewRecorder()
			c.h.ServeHTTP(rec, httptest.NewRequest(method, c.path, nil))
			if rec.Code != http.StatusNotFound || rec.Header().Get("Cache-Control") != "no-store" || rec.Header().Get(pageHeader) != currentBuild() {
				t.Errorf("%s, %s %s: %d, Cache-Control %q, %s %q; want 404, no-store, the build %q",
					c.what, method, c.path, rec.Code, rec.Header().Get("Cache-Control"), pageHeader, rec.Header().Get(pageHeader), currentBuild())
			}
		}
	}
}

// Security: the pairs that must answer alike keep their headers alike
// (docs/securityanswers.md, "Refused names, unknown names and pages"), the
// build header included: a name nothing declares gets http.NotFound's plain
// 404, which has none, so the refused or failed name of the other side has
// none either; neither side carries X-Templstack-Page unless both do.
// notFound, which sets it, is for the framework's files, never for a name.
func TestAlikePairsCarryTheBuildHeaderAlike(t *testing.T) {
	captureCallLog(t)
	assets := Assets()
	withGuard(t, procEndpoint.key, "uiAlikeTest.proc", alikeChain)
	procedure := alikeSend(assets, http.MethodPost, "application/json", `[]`, requestHeader, "1")
	places := placeTree(t)
	withGuard(t, formEndpoint.key, "uiPlaceTest.form", placeHiddenChain)
	form := func(target string) *httptest.ResponseRecorder {
		r := namesRequest(target, "application/x-www-form-urlencoded", "A=1")
		rec := httptest.NewRecorder()
		places.ServeHTTP(rec, r)
		return rec
	}
	for _, c := range []struct {
		pair         string
		unknown, was *httptest.ResponseRecorder
	}{
		{"an unknown procedure and a procedure that fails with 404", procedure(callPath+"uiAlikeTest.nothing", ""), procedure(callPath+"uiAlikeTest.proc", "")},
		{"an unknown procedure and a procedure its guard refuses with 404", procedure(callPath+"uiAlikeTest.nothing", ""), procedure(callPath+"uiAlikeTest.proc", "page")},
		{"an unknown form and a form posted at a page of another chain", form("/pub?_form=uiPlaceTest.nothing"), form("/pub?_form=uiPlaceTest.form")},
		{"an unknown form and a form posted at a page of a sibling directory", form("/sibling/x?_form=uiPlaceTest.nothing"), form("/sibling/x?_form=uiPlaceTest.form")},
	} {
		if c.unknown.Code != http.StatusNotFound || c.was.Code != http.StatusNotFound {
			t.Errorf("%s: %d and %d, want 404 both", c.pair, c.unknown.Code, c.was.Code)
		}
		a, b := c.unknown.Result().Header, c.was.Result().Header
		if !maps.EqualFunc(a, b, slices.Equal) {
			t.Errorf("%s: headers %v and %v", c.pair, a, b)
		}
		if (a.Get(pageHeader) != "") != (b.Get(pageHeader) != "") {
			t.Errorf("%s: %s %q and %q", c.pair, pageHeader, a.Get(pageHeader), b.Get(pageHeader))
		}
	}
}

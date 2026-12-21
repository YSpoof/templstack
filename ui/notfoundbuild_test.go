package ui

import (
	"maps"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
)

// probeName is the code name the runtime asks for to learn the server's
// build (refusedCode in browser/code.js): public, the same in every
// program, and no module's.
var probeName = "code-" + strings.Repeat("0", 24) + ".js"

// Security: the framework's 404 names the server's build in
// X-Templstack-Page for the runtime's build probe alone, which no module
// has. A code module's name is the first 12 bytes of the SHA-256 of its
// directory's import path, which anyone who guesses the path computes: the
// name is no secret, so the 404 of a name this build lacks must be the
// answer a guard gives an existing module (ErrorPage, 404), which carries
// no build. Every other 404 of the framework carries none either: an
// unknown code or view name, another runtime directory, a file the
// runtime lacks, a stylesheet of another build, a ui.Files miss.
func TestOnlyTheBuildProbeNamesTheBuild(t *testing.T) {
	set := Files("/notfoundbuild/", fstest.MapFS{"a.txt": {Data: []byte("a")}})
	dir := AssetsPath + runtimeDir() + "/"
	for _, c := range []struct {
		what  string
		h     http.Handler
		path  string
		build bool
	}{
		{"the build probe", Assets(), dir + probeName, true},
		{"a code name this build lacks", Assets(), dir + "code-" + strings.Repeat("1", 24) + ".js", false},
		{"a view name this build lacks", Assets(), dir + "view-" + strings.Repeat("0", 24) + ".js", false},
		{"a code module of another runtime", Assets(), AssetsPath + "runtime-000000000000000000000000/" + codeName("example.com/app/admin"), false},
		{"the build probe of a page of another runtime", Assets(), AssetsPath + "runtime-000000000000000000000000/" + probeName, false},
		{"the build probe spelled with an escape", Assets(), dir + "code-000000000000000000000000%2Ejs", false},
		{"a file the runtime lacks", Assets(), dir + "none.js", false},
		{"an old stylesheet name", Assets(), AssetsPath + stylesPrefix + "000000000000000000000000" + stylesSuffix, false},
		{"a file the set lacks", set, "/notfoundbuild/none.txt", false},
		{"a path of the set that spells a file another way", set, "/notfoundbuild/a%2Etxt", false},
	} {
		want := ""
		if c.build {
			want = currentBuild()
		}
		for _, method := range []string{http.MethodGet, http.MethodHead} {
			rec := httptest.NewRecorder()
			c.h.ServeHTTP(rec, httptest.NewRequest(method, c.path, nil))
			if rec.Code != http.StatusNotFound || rec.Header().Get("Cache-Control") != "no-store" || rec.Header().Get(pageHeader) != want {
				t.Errorf("%s, %s %s: %d, Cache-Control %q, %s %q; want 404, no-store, %q",
					c.what, method, c.path, rec.Code, rec.Header().Get("Cache-Control"), pageHeader, rec.Header().Get(pageHeader), want)
			}
		}
	}
}

// The probe answers every other method as GET: one public answer, before
// any module or chain.
func TestBuildProbeAnswersEveryMethodAlike(t *testing.T) {
	for _, method := range moduleMethods {
		rec := httptest.NewRecorder()
		Assets().ServeHTTP(rec, httptest.NewRequest(method, AssetsPath+runtimeDir()+"/"+probeName, nil))
		if rec.Code != http.StatusNotFound || rec.Header().Get("Cache-Control") != "no-store" || rec.Header().Get(pageHeader) != currentBuild() || rec.Header().Get("Allow") != "" {
			t.Errorf("%s: %d %v", method, rec.Code, rec.Header())
		}
	}
}

// The runtime asks for the probe under the name the server reserves.
func TestBuildProbeNameIsTheRuntimes(t *testing.T) {
	source, err := os.ReadFile("../browser/code.js")
	if err != nil {
		t.Fatal(err)
	}
	if want := `const buildProbe = "` + probeName + `";`; !strings.Contains(string(source), want) {
		t.Errorf("browser/code.js does not declare %s", want)
	}
}

// alikePair is two answers that must be alike: of a name nothing declares,
// and of a refused, failed or passed one.
type alikePair struct {
	pair         string
	unknown, was *httptest.ResponseRecorder
}

// Security: the pairs that must answer alike keep their status, body and
// every header alike (docs/securityanswers.md, "Refused names, unknown
// names and pages"), the build header included: a name nothing declares
// gets http.NotFound's plain 404, which has none, so the refused or failed
// name of the other side has none either. A code or view module's name is
// no secret (TestOnlyTheBuildProbeNamesTheBuild): an unknown one and one
// whose guard refuses with ErrorPage(404) answer alike for every method,
// and to a method other than GET and HEAD so does one its guard would hand
// on (modulePairs); a refusal offers no ETag, Vary or Content-Encoding.
func TestAlikePairsCarryTheBuildHeaderAlike(t *testing.T) {
	captureCallLog(t)
	assets := Assets()
	pairs := modulePairs(t)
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
	pairs = append(pairs,
		alikePair{"an unknown procedure and a procedure that fails with 404", procedure(callPath+"uiAlikeTest.nothing", ""), procedure(callPath+"uiAlikeTest.proc", "")},
		alikePair{"an unknown procedure and a procedure its guard refuses with 404", procedure(callPath+"uiAlikeTest.nothing", ""), procedure(callPath+"uiAlikeTest.proc", "page")},
		alikePair{"an unknown form and a form posted at a page of another chain", form("/pub?_form=uiPlaceTest.nothing"), form("/pub?_form=uiPlaceTest.form")},
		alikePair{"an unknown form and a form posted at a page of a sibling directory", form("/sibling/x?_form=uiPlaceTest.nothing"), form("/sibling/x?_form=uiPlaceTest.form")},
	)
	for _, c := range pairs {
		s1, b1, h1 := alikeAnswer(c.unknown)
		s2, b2, h2 := alikeAnswer(c.was)
		if s1 != http.StatusNotFound || s2 != http.StatusNotFound {
			t.Errorf("%s: %d and %d, want 404 both", c.pair, s1, s2)
		}
		if b1 != b2 || !maps.EqualFunc(h1, h2, slices.Equal) {
			t.Errorf("%s:\n%q %v\n%q %v", c.pair, b1, h1, b2, h2)
		}
		for _, name := range []string{"ETag", "Vary", "Content-Encoding"} {
			if h2.Get(name) != "" {
				t.Errorf("%s: %s %q", c.pair, name, h2.Get(name))
			}
		}
		if h1.Get(pageHeader) != "" || h2.Get(pageHeader) != "" {
			t.Errorf("%s: %s %q and %q", c.pair, pageHeader, h1.Get(pageHeader), h2.Get(pageHeader))
		}
	}
}

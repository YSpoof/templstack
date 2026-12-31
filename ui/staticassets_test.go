package ui

import (
	"maps"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/yspoof/templstack/browser"
)

// staticAssets is embeddedModules for the tests that compare a module's
// bytes: the same assets, each with a copy of its content in body.
var staticAssets = sync.OnceValue(func() map[string]*asset {
	files := maps.Clone(embeddedModules())
	for name, file := range files {
		held := *file
		held.body, held.source = []byte(file.text()), nil
		files[name] = &held
	}
	return files
})

// Every module is answered as http.ServeContent answers its bytes held in
// memory: whole, HEAD, ranges and validators, status, headers and body, but
// for the no-store of a range or a precondition it refuses.
func TestEmbeddedAssetsAnswerAsHeldBytes(t *testing.T) {
	for name, file := range embeddedModules() {
		body, err := browser.Files.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		if file.etag != etagOf(body) || file.text() != string(body) {
			t.Errorf("%s: ETag %s or content is not the embedded file's", name, file.etag)
		}
		for _, tc := range []struct {
			method string
			pairs  []string
		}{
			{http.MethodGet, nil},
			{http.MethodHead, nil},
			{http.MethodGet, []string{"Range", "bytes=0-9"}},
			{http.MethodHead, []string{"Range", "bytes=0-9"}},
			{http.MethodGet, []string{"Range", "bytes=20-"}},
			{http.MethodGet, []string{"Range", "bytes=-7"}},
			{http.MethodGet, []string{"Range", "bytes=99999999-"}},
			{http.MethodGet, []string{"Range", "bytes=5-9", "If-Range", file.etag}},
			{http.MethodGet, []string{"Range", "bytes=5-9", "If-Range", `"other"`}},
			{http.MethodGet, []string{"If-None-Match", file.etag}},
			{http.MethodHead, []string{"If-None-Match", file.etag}},
			{http.MethodGet, []string{"If-None-Match", `"other"`}},
			{http.MethodGet, []string{"If-Match", `"other"`}},
		} {
			got := encodingGet(tc.method, AssetsPath+name, tc.pairs...)
			want := httptest.NewRecorder()
			r := httptest.NewRequest(tc.method, AssetsPath+name, nil)
			for i := 0; i+1 < len(tc.pairs); i += 2 {
				r.Header.Set(tc.pairs[i], tc.pairs[i+1])
			}
			want.Header().Set("Content-Type", "text/javascript; charset=utf-8")
			want.Header().Set("Cache-Control", "no-cache")
			want.Header().Set("Vary", "Accept-Encoding")
			want.Header().Set("ETag", etagOf(body))
			http.ServeContent(want, r, name, time.Time{}, strings.NewReader(string(body)))
			if want.Code >= 400 {
				want.Header().Set("Cache-Control", "no-store")
			}
			if got.Code != want.Code || got.Body.String() != want.Body.String() || !maps.EqualFunc(got.Header(), want.Header(), func(a, b []string) bool {
				return strings.Join(a, "\n") == strings.Join(b, "\n")
			}) {
				t.Errorf("%s %s %q: %d %v, %d bytes\nwant %d %v, %d bytes", tc.method, name, tc.pairs, got.Code, got.Header(), got.Body.Len(), want.Code, want.Header(), want.Body.Len())
			}
		}
	}
}

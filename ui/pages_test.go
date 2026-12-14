package ui

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

// These tests are inside the package, so each can start from an empty page
// registry; no generated route tree registers in this test binary.

func resetPages(t *testing.T) {
	t.Helper()
	clear := func() {
		pageRegistry.Lock()
		pageRegistry.patterns, pageRegistry.pages = nil, nil
		pageRegistry.Unlock()
	}
	clear()
	t.Cleanup(clear)
}

func getPages(t *testing.T, method string, header ...string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, AssetsPath+"pages.js", nil)
	for i := 0; i+1 < len(header); i += 2 {
		req.Header.Set(header[i], header[i+1])
	}
	rec := httptest.NewRecorder()
	Assets().ServeHTTP(rec, req)
	return rec
}

func TestPagesNothingRegistered(t *testing.T) {
	resetPages(t)
	rec := getPages(t, http.MethodGet)
	if rec.Code != http.StatusOK || rec.Body.String() != "export default null;\n" {
		t.Errorf("status %d, body %q", rec.Code, rec.Body.String())
	}
}

func TestPagesMergeSortDeduplicate(t *testing.T) {
	resetPages(t)
	RegisterPages("/posts/{}", "/", "/posts")
	RegisterPages("/about", "/posts", "/café/{}/edit")
	want := `export default ["/","/about","/café/{}/edit","/posts","/posts/{}"];` + "\n"
	if got := getPages(t, http.MethodGet).Body.String(); got != want {
		t.Errorf("body %q, want %q", got, want)
	}
}

func TestPagesConcurrentRegistration(t *testing.T) {
	resetPages(t)
	var wg sync.WaitGroup
	for range 50 {
		wg.Go(func() {
			RegisterPages("/a", "/b/{}")
			pagesAsset()
		})
	}
	wg.Wait()
	if got := getPages(t, http.MethodGet).Body.String(); got != `export default ["/a","/b/{}"];`+"\n" {
		t.Errorf("body %q", got)
	}
}

func TestPagesBadPatternsPanic(t *testing.T) {
	resetPages(t)
	for _, p := range []string{"", "posts", "/posts/", "//", "/a//b", "/{id}", "/a{}", "/{}x", "/{", "/a/./b", "/..", "/\xff",
		"/{...}/x", "/a{...}", "/{...}x", "/{x...}", "/files/{...}/", "!", "!posts", "!/a//b", "!!/a"} {
		func() {
			defer func() {
				msg, _ := recover().(string)
				if !strings.HasPrefix(msg, fmt.Sprintf("ui: RegisterPages: pattern %q: ", p)) {
					t.Errorf("pattern %q: panic %q", p, msg)
				}
			}()
			RegisterPages("/fine", p)
		}()
	}
	// A list with a bad pattern registers nothing.
	if got := getPages(t, http.MethodGet).Body.String(); got != "export default null;\n" {
		t.Errorf("after the panics: %q", got)
	}
}

func TestPagesEscaping(t *testing.T) {
	resetPages(t)
	RegisterPages("/say\"hi\"", "/line\u2028sep\u2029", "/back\\slash", "/tag</script>")
	want := `export default ["/back\\slash","/line\u2028sep\u2029","/say\"hi\"","/tag</script>"];` + "\n"
	if got := getPages(t, http.MethodGet).Body.String(); got != want {
		t.Errorf("body %q, want %q", got, want)
	}
}

func TestPagesHeadersAndMethods(t *testing.T) {
	resetPages(t)
	RegisterPages("/")
	rec := getPages(t, http.MethodGet)
	h := rec.Header()
	if h.Get("Content-Type") != "text/javascript; charset=utf-8" || h.Get("Cache-Control") != "no-cache" || h.Get("ETag") == "" {
		t.Errorf("headers %v", h)
	}
	if again := getPages(t, http.MethodGet, "If-None-Match", h.Get("ETag")); again.Code != http.StatusNotModified {
		t.Errorf("revalidation: status %d", again.Code)
	}
	if head := getPages(t, http.MethodHead); head.Code != http.StatusOK || head.Body.Len() != 0 {
		t.Errorf("HEAD: status %d, body %q", head.Code, head.Body.String())
	}
	if post := getPages(t, http.MethodPost); post.Code != http.StatusMethodNotAllowed || post.Header().Get("Allow") != "GET, HEAD" {
		t.Errorf("POST: status %d, Allow %q", post.Code, post.Header().Get("Allow"))
	}
	// A new registration changes the validator.
	RegisterPages("/new")
	if changed := getPages(t, http.MethodGet, "If-None-Match", h.Get("ETag")); changed.Code != http.StatusOK || !strings.Contains(changed.Body.String(), `"/new"`) {
		t.Errorf("after a registration: status %d, body %q", changed.Code, changed.Body.String())
	}
}

// TestPagesRest: {...} is accepted as the last segment, also of the root.
func TestPagesRest(t *testing.T) {
	resetPages(t)
	RegisterPages("/files/{...}", "/{...}", "/posts/{}/files/{...}")
	want := `export default ["/files/{...}","/posts/{}/files/{...}","/{...}"];` + "\n"
	if got := getPages(t, http.MethodGet).Body.String(); got != want {
		t.Errorf("body %q, want %q", got, want)
	}
}

// TestPagesNotPages: entries that start with ! are accepted, validated as
// patterns after the !, and sorted with the rest.
func TestPagesNotPages(t *testing.T) {
	resetPages(t)
	RegisterPages("/posts/{}", "!/posts/feed", "/", "!/api/{...}")
	want := `export default ["!/api/{...}","!/posts/feed","/","/posts/{}"];` + "\n"
	if got := getPages(t, http.MethodGet).Body.String(); got != want {
		t.Errorf("body %q, want %q", got, want)
	}
}

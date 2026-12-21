package uitest

import (
	"encoding/json/v2"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/yspoof/templstack/ui/uitest/internal/fixture"
	"github.com/yspoof/templstack/ui/uitest/internal/other"
)

// A guarded view's module is served through its package's middleware
// alone, whatever the request: HEAD, a conditional request with the
// module's own ETag, a range, a query. The handler of another tree of the
// same program answers its name as a name of no file (404, no-store), for
// a visitor the guard admits too, so it tells nothing of the view. Another
// method answers as a name of no file (404, no-store, no Allow) before the
// chain, for a visitor the guard admits too.
func TestGuardedViewOnlyThroughItsChain(t *testing.T) {
	withPageData(t)
	c := New(t, fixture.App())
	dir, text := pagesFile(t, c, "/")
	_, list, _ := strings.Cut(text, "export const views = ")
	var views map[string]string
	if err := json.Unmarshal([]byte(strings.TrimSuffix(list, ";\n")), &views); err != nil || views["/data/guarded"] == "" {
		t.Fatalf("pages.js: %v\n%s", err, text)
	}
	name := dir + views["/data/guarded"]
	request := func(method, path string, header ...string) *http.Request {
		r := httptest.NewRequest(method, path, nil)
		for i := 0; i+1 < len(header); i += 2 {
			r.Header.Set(header[i], header[i+1])
		}
		return r
	}
	member := New(t, fixture.App())
	member.SetCookie("member", "1")
	served := member.Get(name)
	etag := served.Header.Get("ETag")
	if served.Status != http.StatusOK || etag == "" || served.Header.Get("Cache-Control") != "private, no-cache" {
		t.Fatalf("a member: %d %v", served.Status, served.Header)
	}
	for what, r := range map[string]*http.Request{
		"GET":            request(http.MethodGet, name),
		"HEAD":           request(http.MethodHead, name),
		"its ETag":       request(http.MethodGet, name, "If-None-Match", etag),
		"any ETag":       request(http.MethodGet, name, "If-None-Match", "*"),
		"a range":        request(http.MethodGet, name, "Range", "bytes=0-99"),
		"a query":        request(http.MethodGet, name+"?v=1"),
		"gzip":           request(http.MethodGet, name, "Accept-Encoding", "gzip"),
		"a navigation":   request(http.MethodGet, name, "X-Templstack-Navigate", "1", "X-Templstack-Request", "1"),
		"a data request": request(http.MethodGet, name, "X-Templstack-Data", "1", "X-Templstack-Request", "1"),
	} {
		if a := c.Do(r); a.Status != http.StatusForbidden || a.Header.Get("ETag") != "" || strings.Contains(a.Body, "export") {
			t.Errorf("%s, refused by the guard: %d %v %q", what, a.Status, a.Header, a.Body)
		}
	}
	if a := member.Do(request(http.MethodGet, name, "If-None-Match", etag)); a.Status != http.StatusNotModified {
		t.Errorf("a member's revalidation: %d", a.Status)
	}
	for _, method := range []string{http.MethodPost, http.MethodPut, http.MethodDelete, http.MethodOptions} {
		if a := member.Do(request(method, name)); a.Status != http.StatusNotFound || a.Header.Get("Cache-Control") != "no-store" || a.Header.Get("Allow") != "" || strings.Contains(a.Body, "export") {
			t.Errorf("%s: %d %v %q", method, a.Status, a.Header, a.Body)
		}
	}
	unknown := dir + "view-000000000000000000000000.js"
	for _, visitor := range []string{"", "1"} {
		o := New(t, other.Handler())
		if visitor != "" {
			o.SetCookie("member", visitor)
		}
		for _, method := range []string{http.MethodGet, http.MethodHead, http.MethodPost} {
			got, none := o.Do(request(method, name)), o.Do(request(method, unknown))
			if got.Status != http.StatusNotFound || got.Header.Get("Cache-Control") != "no-store" || got.Status != none.Status || got.Body != none.Body || len(got.Header) != len(none.Header) {
				t.Errorf("another tree, member %q, %s: %d %v %q; a name of no view: %d %v", visitor, method, got.Status, got.Header, got.Body, none.Status, none.Header)
			}
		}
	}
	for what, path := range map[string]string{
		"outside the runtime directory": "/_templstack/" + views["/data/guarded"],
		"another runtime directory":     "/_templstack/runtime-000000000000000000000000/" + views["/data/guarded"],
	} {
		if a := member.Get(path); a.Status != http.StatusNotFound || a.Header.Get("Cache-Control") != "no-store" {
			t.Errorf("%s: %d %v", what, a.Status, a.Header)
		}
	}
}

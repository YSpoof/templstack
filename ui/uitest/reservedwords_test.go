package uitest

import (
	"bytes"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/yspoof/templstack/ui/uitest/internal/hidden"
	"github.com/yspoof/templstack/ui/uitest/internal/hidden/admin"
	"github.com/yspoof/templstack/ui/uitest/internal/hidden/admin/posts"
	"github.com/yspoof/templstack/ui/uitest/internal/hidden/kit"
)

// reservedSend answers the POST of body, of type kind, to target of the
// tree hidden for a signed-in visitor, with the headers of pairs.
func reservedSend(target, kind string, body []byte, pairs ...string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(http.MethodPost, target, bytes.NewReader(body))
	r.AddCookie(&http.Cookie{Name: "user", Value: "ann"})
	r.Header.Set("Content-Type", kind)
	r.Header.Set("Sec-Fetch-Site", "same-origin")
	for i := 0; i < len(pairs); i += 2 {
		r.Header.Set(pairs[i], pairs[i+1])
	}
	rw := httptest.NewRecorder()
	hidden.Handler().ServeHTTP(rw, r)
	return rw
}

// A route tree reserves _form, _upload and X-Templstack-Data on every
// address: a page, a path that names no page and an endpoint, behind a
// chain or none, screen such a request alike before any chain. An open
// endpoint still takes another site's request without them, and an
// endpoint's own answer keeps its own cache headers.
func TestTreeReservesTheFrameworkWords(t *testing.T) {
	const form = "application/x-www-form-urlencoded"
	cross := []string{"Sec-Fetch-Site", "cross-site"}
	runs, exported := hidden.Runs.Load(), admin.Exported.Load()
	for _, target := range []string{"/hook", "/submit", "/admin/hook", "/admin/export", "/", "/nothing", "/admin/posts/new", "/admin/nothing"} {
		if rw := reservedSend(target+"?_form=adminPosts.create", form, []byte("Title=a"), cross...); rw.Code != http.StatusForbidden || rw.Body.String() != "403 forbidden: cross-site request\n" {
			t.Errorf("%s, a cross-site form post: %d %q", target, rw.Code, rw.Body)
		}
		if rw := reservedSend(target+"?_form=adminPosts.create", "text/plain", []byte("Title=a")); rw.Code != http.StatusUnsupportedMediaType {
			t.Errorf("%s, a form post of another type: %d %q", target, rw.Code, rw.Body)
		}
	}
	if n, m := hidden.Runs.Load()-runs, admin.Exported.Load()-exported; n != 0 || m != 0 {
		t.Errorf("the endpoints ran %d and %d times", n, m)
	}
	for _, target := range []string{"/hook", "/admin/hook"} {
		if rw := reservedSend(target, form, []byte("a=1"), cross...); rw.Code != http.StatusOK || rw.Body.String() != "hooked" {
			t.Errorf("%s, another site's request: %d %q", target, rw.Code, rw.Body)
		}
	}
	for _, target := range []string{"/submit", "/admin/export"} {
		rw := reservedSend(target+"?_form=adminPosts.create", form, []byte("Title=a"))
		if rw.Code != http.StatusOK || rw.Header().Get("Cache-Control") != "" {
			t.Errorf("%s, a well-formed form post: %d %v %q", target, rw.Code, rw.Header(), rw.Body)
		}
	}
	withPageData(t)
	for _, target := range []string{"/submit", "/admin/export", "/nothing"} {
		if rw := reservedSend(target, "application/json", []byte("[]"), "X-Templstack-Data", "1"); rw.Code != http.StatusForbidden {
			t.Errorf("%s, a data request without X-Templstack-Request: %d %q", target, rw.Code, rw.Body)
		}
	}
}

// A form with a file field and a limit above 1 MiB takes a 3 MiB file
// through its directory's chain: the generic bound of a page's body does
// not apply to a form post, and a middleware that reads the body whole
// reads all of it, within the form's own limit.
func TestFormUploadThroughAChain(t *testing.T) {
	var body bytes.Buffer
	w := multipart.NewWriter(&body)
	part, _ := w.CreateFormFile("File", "a.bin")
	_, _ = part.Write(bytes.Repeat([]byte("x"), 3<<20))
	_ = w.Close()
	for _, read := range []bool{false, true} {
		posts.CoverSize.Store(0)
		kit.Read.Store(0)
		var pairs []string
		if read {
			pairs = []string{"X-Read-Body", "1"}
		}
		rw := reservedSend("/admin/posts/new?_form=adminPosts.cover", w.FormDataContentType(), body.Bytes(), pairs...)
		if rw.Code != http.StatusSeeOther || posts.CoverSize.Load() != 3<<20 {
			t.Errorf("read %t: %d %q, the file %d bytes", read, rw.Code, rw.Body, posts.CoverSize.Load())
		}
		if want := int64(0); read {
			want = int64(body.Len())
			if kit.Read.Load() != want {
				t.Errorf("the middleware read %d bytes, want %d", kit.Read.Load(), want)
			}
		}
	}
}

// A guarded POST endpoint and a guarded page answer HEAD and a method
// token in lower case as a path that names no page; for a visitor the
// guard admits, 405 with Allow, the endpoint not run.
func TestOddMethodsBehindAGuard(t *testing.T) {
	h := hidden.Handler()
	exported := admin.Exported.Load()
	for _, method := range []string{http.MethodHead, "get"} {
		send := func(target string, signed bool) *httptest.ResponseRecorder {
			r := httptest.NewRequest(method, target, nil)
			if signed {
				r.AddCookie(&http.Cookie{Name: "user", Value: "ann"})
			}
			rw := httptest.NewRecorder()
			h.ServeHTTP(rw, r)
			return rw
		}
		none := send("/admin/nothing", false)
		for target, allow := range map[string]string{"/admin/export": "POST", "/admin/posts/new": "GET, HEAD, POST"} {
			a := send(target, false)
			if a.Code != none.Code || alikeDrawn.ReplaceAllString(a.Body.String(), "") != alikeDrawn.ReplaceAllString(none.Body.String(), "") {
				t.Errorf("%s %s: %d %q, no page %d %q", method, target, a.Code, a.Body, none.Code, none.Body)
			}
			if method == http.MethodHead && target == "/admin/posts/new" {
				continue // a page's HEAD is its GET
			}
			if s := send(target, true); s.Code != http.StatusMethodNotAllowed || s.Header().Get("Allow") != allow {
				t.Errorf("%s %s, signed in: %d %v", method, target, s.Code, s.Header())
			}
		}
	}
	if n := admin.Exported.Load() - exported; n != 0 {
		t.Errorf("the endpoint ran %d times", n)
	}
}

// A POST endpoint behind no middleware, open or not, answers another
// method with 405 and Allow: POST, its function not run.
func TestWrongMethodAtAnEndpointWithoutAChain(t *testing.T) {
	h := hidden.Handler()
	runs := hidden.Runs.Load()
	for _, target := range []string{"/submit", "/hook"} {
		for _, method := range []string{http.MethodGet, http.MethodHead, http.MethodPut, "get"} {
			rw := httptest.NewRecorder()
			h.ServeHTTP(rw, httptest.NewRequest(method, target, nil))
			if rw.Code != http.StatusMethodNotAllowed || rw.Header().Get("Allow") != "POST" {
				t.Errorf("%s %s: %d %v %q", method, target, rw.Code, rw.Header(), rw.Body)
			}
		}
	}
	if n := hidden.Runs.Load() - runs; n != 0 {
		t.Errorf("the endpoints ran %d times", n)
	}
}

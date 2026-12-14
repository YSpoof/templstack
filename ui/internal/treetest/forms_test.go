package treetest_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/ui"
	"github.com/yspoof/templstack/ui/internal/treetest/lan"
	"github.com/yspoof/templstack/ui/internal/treetest/web"
)

// The stay answer of a form names in its refresh header only the shards
// its handler serves.
func TestStayRefreshNamesOfOtherTreesDropped(t *testing.T) {
	rw := submitRuntime(lanH, "/p/abc", "lan.stay", "X=1", nil)
	if got := rw.Header().Get("X-Templstack-Refresh"); rw.Code != 204 || got != "lan.list" {
		t.Errorf("stay of lan.stay: %d, refresh %q; want 204 and lan.list only", rw.Code, got)
	}
}

// Another tree's form is refused at its lookup, before the stay, the flash
// and the content type: a runtime submission carrying a flash cookie gets,
// byte for byte, the answer of an unknown name, and the flash is untouched.
func TestOtherTreesFormBeforeFlashAndStay(t *testing.T) {
	flash := func(r *http.Request) {
		runtimeRequest(r)
		r.AddCookie(&http.Cookie{Name: "__Host-flash", Value: "notice%3AHi"})
	}
	unknown := submitRuntime(lanH, "/p/abc", "nothing.here", "X=1", flash)
	if unknown.Code != 404 || unknown.Header().Get("Set-Cookie") != "" {
		t.Fatalf("unknown name: %d %v", unknown.Code, unknown.Header())
	}
	sameAnswer(t, "web.notice on lan", submitRuntime(lanH, "/p/abc", "web.notice", "X=1", flash), unknown)
	sameAnswer(t, "web.notice on lan, multipart", send(lanH, http.MethodPost, "/p/abc?_form=web.notice", "multipart/form-data; boundary=x", "--x--\r\n", flash), unknown)
}

// A flash set on web's handler reaches lan's handler of the same host name
// only as the cookie the browser sends back: one host name per listener
// keeps it on its own listener.
func TestFlashAcrossTreesOnlyThroughTheCookie(t *testing.T) {
	web.Views["about"] = func() templ.Component { return templ.Raw("about") }
	lan.Views["flash"] = view(func(ctx context.Context, w io.Writer) error {
		kind, text := ui.Flashed(ctx)
		_, err := io.WriteString(w, "flash "+kind+" "+text)
		return err
	})
	set := submit(webH, "/t/about", "web.notice", urlencoded, "X=1")
	var cookie *http.Cookie
	for _, c := range set.Result().Cookies() {
		if c.Name == "__Host-flash" {
			cookie = c
		}
	}
	if set.Code != 303 || cookie == nil {
		t.Fatalf("web.notice: %d %v, want 303 with the flash cookie", set.Code, set.Header())
	}
	without := get(lanH, "/t/flash")
	if !strings.Contains(without.Body.String(), "flash  ") {
		t.Errorf("lan without the cookie: %q, want no flash", without.Body)
	}
	r := httptest.NewRequest(http.MethodGet, "/t/flash", nil)
	r.AddCookie(cookie)
	with := httptest.NewRecorder()
	lanH.ServeHTTP(with, r)
	if !strings.Contains(with.Body.String(), "flash notice Saved.") {
		t.Errorf("lan with web's cookie: %q, want the flash", with.Body)
	}
}

// submitRuntime sends a submission of the runtime of name on path.
func submitRuntime(h http.Handler, path, name, body string, edit func(r *http.Request)) *httptest.ResponseRecorder {
	return send(h, http.MethodPost, path+"?_form="+name, urlencoded, body, either(edit, runtimeRequest))
}

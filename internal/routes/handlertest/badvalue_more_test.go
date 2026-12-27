package handlertest_test

import (
	"bufio"
	"maps"
	"net"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"

	"github.com/yspoof/templstack/internal/routes/testdata/golden/realhandler"
)

// Security: the values TestBadHandlerValueAnswersAsUnknown does not list
// answer as the unknown path under the same directory too: two dots escaped,
// a backslash, bytes that are not UTF-8, an empty last segment of a rest value (a trailing slash) and
// an int that overflows, for GET, HEAD and POST, under no Accept and
// */*, with and without a refusing guard, behind admin's middleware and
// behind none.
func TestMoreBadHandlerValuesAnswerAsUnknown(t *testing.T) {
	h := realhandler.Handler()
	for _, c := range []struct{ unknown, bad string }{
		{"/admin/nothing", "/admin/files/%2E%2E"},
		{"/admin/nothing", "/admin/files/a/%2E%2E"},
		{"/admin/nothing", "/admin/files/a%5Cb"},
		{"/admin/nothing", "/admin/files/%5C"},
		{"/admin/nothing", "/admin/files/%FF"},
		{"/admin/nothing", "/admin/files/a/%C0%AF/b"},
		{"/admin/nothing", "/admin/files/a/"},
		{"/admin/nothing", "/admin/files/a/b/"},
		{"/admin/users/1/nothing", "/admin/users/99999999999999999999"},
		{"/open/nothing", "/open/files/%2E%2E"},
		{"/open/nothing", "/open/files/a/%2E%2E"},
		{"/open/nothing", "/open/files/a%5Cb"},
		{"/open/nothing", "/open/files/%5C"},
		{"/open/nothing", "/open/files/%FF"},
		{"/open/nothing", "/open/files/a/%C0%AF/b"},
		{"/open/nothing", "/open/files/a/"},
		{"/open/nothing", "/open/files/a/b/"},
		{"/open/users/1/nothing", "/open/users/99999999999999999999"},
	} {
		for _, method := range []string{http.MethodGet, http.MethodHead, http.MethodPost} {
			for _, accept := range []string{"-", "*/*"} {
				for _, refuse := range []string{"", "admin"} {
					status, body, header := badValueSend(h, method, c.unknown, accept, "X-Refuse", refuse)
					if status != http.StatusNotFound {
						t.Errorf("%s %s, Accept %q, X-Refuse %q: %d, want 404", method, c.unknown, accept, refuse, status)
					}
					s, b, hd := badValueSend(h, method, c.bad, accept, "X-Refuse", refuse)
					if s != status || b != body || !maps.EqualFunc(hd, header, slices.Equal) {
						t.Errorf("%s %s, Accept %q, X-Refuse %q: %d %q %v\nunknown %s: %d %q %v", method, c.bad, accept, refuse, s, b, hd, c.unknown, status, body, header)
					}
				}
			}
		}
	}
}

// An empty segment inside a rest value (a//b) is not a bad value: the tree
// redirects to the cleaned path, with 307 and no body worth reading, before
// the middleware, a refusing guard included; the cleaned path reaches the
// handler with its two segments.
func TestEmptySegmentInRestValueIsRedirected(t *testing.T) {
	h := realhandler.Handler()
	for _, c := range []struct{ target, to, want string }{
		{"/open/files/a//b", "/open/files/a/b", "files [a|b]"},
		{"/admin/files/a//b", "/admin/files/a/b", "files [a|b]"},
	} {
		for _, refuse := range []string{"", "admin"} {
			s, _, header := badValueSend(h, http.MethodGet, c.target, "*/*", "X-Refuse", refuse)
			if s != http.StatusTemporaryRedirect || header.Get("Location") != c.to {
				t.Errorf("GET %s, X-Refuse %q: %d %v, want 307 to %s", c.target, refuse, s, header, c.to)
			}
		}
		if s, b, _ := badValueSend(h, http.MethodGet, c.to, "*/*"); s != http.StatusOK || b != c.want {
			t.Errorf("GET %s: %d %q, want %q", c.to, s, b, c.want)
		}
	}
}

// A malformed escape (%zz) never reaches the tree: net/http's server
// answers 400 itself, as the tree's, so no handler, guard or error page
// runs, under a rest value and an int alike.
func TestMalformedEscapeIsAnsweredByTheServer(t *testing.T) {
	calls := 0
	inner := realhandler.Handler()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		inner.ServeHTTP(w, r)
	}))
	defer srv.Close()
	for _, target := range []string{"/open/files/%zz", "/open/users/%zz", "/admin/files/a%zzb", "/admin/users/%zz"} {
		conn, err := net.Dial("tcp", srv.Listener.Addr().String())
		if err != nil {
			t.Fatal(err)
		}
		_, err = conn.Write([]byte("GET " + target + " HTTP/1.1\r\nHost: 127.0.0.1\r\nAccept: text/html\r\nConnection: close\r\n\r\n"))
		if err != nil {
			t.Fatal(err)
		}
		resp, err := http.ReadResponse(bufio.NewReader(conn), nil)
		if err != nil {
			t.Fatal(err)
		}
		_ = resp.Body.Close()
		_ = conn.Close()
		if resp.StatusCode != http.StatusBadRequest {
			t.Errorf("GET %s: %d, want 400", target, resp.StatusCode)
		}
	}
	if calls != 0 {
		t.Errorf("the tree's handler ran %d times for malformed escapes, want 0", calls)
	}
}

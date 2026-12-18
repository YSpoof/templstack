package uitest

import (
	"bufio"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/yspoof/templstack/ui/uitest/internal/slashed"
)

// slashRequest returns the request of the raw request line target, read as
// net/http reads it, as the runtime's navigation in place when navigate is
// set; nil when net/http refuses it before any handler.
func slashRequest(target string, navigate bool) *http.Request {
	head := "GET " + target + " HTTP/1.1\r\nHost: site.test\r\n"
	if navigate {
		head += "X-Templstack-Navigate: 1\r\n"
	}
	r, err := http.ReadRequest(bufio.NewReader(strings.NewReader(head + "\r\n")))
	if err != nil {
		return nil
	}
	return r
}

// No address the route handler of a slash tree redirects names another
// host, in either answer: a path that starts like an authority stays a
// path of this host, a hostile query a query; a raw CR or LF never reaches
// the handler.
func TestSlashTreeRedirectStaysOnThisHost(t *testing.T) {
	h := slashed.Handler()
	targets := []string{
		"//evil.example/", "//evil.example", `/\evil.example/`, `/\/evil.example`, "/%2f%2fevil.example/", "/%2F%5Cevil.example", "/.//evil.example/", "/pub/..//evil.example",
		`/pub?q=a\b`, "/pub?q=" + strings.Repeat("x", 5000), "/pub?q=a%0D%0ALocation:%20//evil.example", "/pub?q=//evil.example",
		"/pub?q=a\r\nLocation: //evil.example", "/pub?q=a\rb",
	}
	for _, target := range targets {
		for _, navigate := range []bool{true, false} {
			r := slashRequest(target, navigate)
			if r == nil {
				if !strings.ContainsAny(target, "\r\n") {
					t.Errorf("%.40q: refused by net/http", target)
				}
				continue
			}
			w := httptest.NewRecorder()
			h.ServeHTTP(w, r)
			dest := w.Header().Get("Location") + w.Header().Get("X-Templstack-Redirect")
			if strings.HasPrefix(target, "/pub?") && !strings.HasPrefix(dest, "/pub/?") {
				t.Errorf("%.40q, navigate %v: destination %.40q, want the page's address with the slash", target, navigate, dest)
			}
			if dest == "" {
				continue
			}
			u, err := url.Parse(dest)
			// A browser reads a backslash as a slash in a special URL's path.
			lead := strings.ReplaceAll(strings.SplitN(dest, "?", 2)[0], `\`, "/")
			if err != nil || u.Host != "" || !strings.HasPrefix(lead, "/") || strings.HasPrefix(lead, "//") {
				t.Errorf("%.40q, navigate %v: destination %.40q leaves this host", target, navigate, dest)
			}
		}
	}
}

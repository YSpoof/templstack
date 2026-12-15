package uitest

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/yspoof/templstack/ui"
	"github.com/yspoof/templstack/ui/uitest/internal/fixture"
)

// originForm refuses, as a guard of an application may, a request whose
// request line is not in origin form, which a server never hands over for a
// browser's request.
func originForm(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.RequestURI, "/") {
			http.Error(w, "absolute form", http.StatusBadRequest)
			return
		}
		h.ServeHTTP(w, r)
	})
}

// Every request a client sends reaches the handler as a server hands it
// over: the request line in origin form, a URL of path and query only, the
// client's host in Host, TLS for New only, a remote address.
func TestRequestsInOriginForm(t *testing.T) {
	for _, test := range []struct {
		name, host string
		new        func(t *testing.T, h http.Handler) *Client
	}{
		{"New", "localhost", func(t *testing.T, h http.Handler) *Client { return New(t, h) }},
		{"NewPlain LAN", lanHost, func(t *testing.T, h http.Handler) *Client { return NewPlain(t, h, lanHost) }},
		{"NewPlain loopback", toolHost, func(t *testing.T, h http.Handler) *Client { return NewPlain(t, h, toolHost) }},
	} {
		t.Run(test.name, func(t *testing.T) {
			s := &spy{h: ui.PlainHTTP(fixture.App(), test.host)}
			c := test.new(t, s)
			sendEach(t, c, s)
			c.Do(httptest.NewRequest(http.MethodGet, "http://example.com/theme?x=1", nil))
			if len(s.requests) != 8 {
				t.Fatalf("%d requests, want 8", len(s.requests))
			}
			for _, r := range s.requests {
				if !strings.HasPrefix(r.RequestURI, "/") || r.RequestURI != r.URL.RequestURI() || r.URL.Scheme != "" || r.URL.Host != "" ||
					r.Host != test.host || (r.TLS != nil) != (test.name == "New") || r.RemoteAddr == "" {
					t.Errorf("%s %q: URL %q, Host %q, TLS %t, RemoteAddr %q", r.Method, r.RequestURI, r.URL, r.Host, r.TLS != nil, r.RemoteAddr)
				}
			}
			if got := s.last().RequestURI; got != "/theme?x=1" {
				t.Errorf("Do: %q", got)
			}
		})
	}
}

// A guard that refuses absolute-form request lines lets a whole scenario
// through.
func TestOriginFormGuard(t *testing.T) {
	inModes(t, func(t *testing.T) {
		localTool(t, originForm(ui.PlainHTTP(plainApp(), toolHost)), false)
	})
}

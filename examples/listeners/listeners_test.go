package main

import (
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"github.com/yspoof/templstack/examples/listeners/features/share"
	"github.com/yspoof/templstack/examples/listeners/lan"
	"github.com/yspoof/templstack/examples/listeners/web"
	"github.com/yspoof/templstack/ui"
	"github.com/yspoof/templstack/ui/uitest"
)

// TestTwoListeners serves both trees at once, as main does: each answers by
// its own pages, names and page list, and the LAN listener refuses another
// Host.
func TestTwoListeners(t *testing.T) {
	// A client reaches only the host localhost, so both listeners list it.
	siteHandler := ui.Hosts(web.Handler(), "localhost")
	lanHandler := ui.PlainHTTP(lan.Handler(), "localhost")
	site := uitest.New(t, siteHandler)
	lanClient := uitest.New(t, lanHandler)
	// web.hello is not exported from its package, so the test names its
	// path, as the browser's runtime does.
	hello := func(c *uitest.Client) *uitest.Answer {
		r := httptest.NewRequest(http.MethodPost, "/_templstack/call/web.hello", strings.NewReader("[]"))
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("X-Templstack-Request", "1")
		return c.Do(r)
	}
	for _, c := range []struct {
		what   string
		client *uitest.Client
		send   func(*uitest.Client) *uitest.Answer
		want   int
	}{
		{"site page on the site", site, func(c *uitest.Client) *uitest.Answer { return c.Get("/") }, 200},
		{"LAN page on the site", site, func(c *uitest.Client) *uitest.Answer { return c.Get("/p/demo") }, 404},
		{"LAN page on the LAN listener", lanClient, func(c *uitest.Client) *uitest.Answer { return c.Get("/p/demo") }, 200},
		{"site page on the LAN listener", lanClient, func(c *uitest.Client) *uitest.Answer { return c.Get("/") }, 404},
		{"site procedure on the site", site, hello, 200},
		{"site procedure on the LAN listener", lanClient, hello, 404},
		{"attached procedure on the LAN listener", lanClient, func(c *uitest.Client) *uitest.Answer { return c.Call(share.Open, "demo") }, 200},
		{"attached procedure on the site", site, func(c *uitest.Client) *uitest.Answer { return c.Call(share.Open, "demo") }, 404},
	} {
		if answer := c.send(c.client); answer.Status != c.want {
			t.Errorf("%s: %d %q, want %d", c.what, answer.Status, answer.Body, c.want)
		}
	}
	if body := lanClient.Get("/_templstack/pages.js").Body; body != "export default [\"/p/{}\"];\n" {
		t.Errorf("pages.js of the LAN listener: %q", body)
	}
	// Hosts are listed with their ports, as main does: the listed host and
	// port is served, another name on the same port is refused.
	for _, c := range []struct {
		what, path string
		handler    http.Handler
	}{
		{"site", "/", ui.Hosts(web.Handler(), "127.0.0.1:8080")},
		{"LAN", "/p/demo", ui.PlainHTTP(lan.Handler(), "127.0.0.1:8080")},
	} {
		for host, want := range map[string]int{"127.0.0.1:8080": http.StatusOK, "evil.example:8080": http.StatusForbidden} {
			rec := httptest.NewRecorder()
			r := httptest.NewRequest(http.MethodGet, c.path, nil)
			r.Host = host
			c.handler.ServeHTTP(rec, r)
			if rec.Code != want {
				t.Errorf("%s listener, Host %s: %d, want %d", c.what, host, rec.Code, want)
			}
		}
	}
	// A page of another site under a name that resolves to the listener.
	// The client's host is fixed, so the request goes to the handler.
	rebound := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodGet, "/p/demo", nil)
	r.Host = "evil.example"
	lanHandler.ServeHTTP(rebound, r)
	if rebound.Code != http.StatusForbidden {
		t.Errorf("rebound name: %d, want 403", rebound.Code)
	}
	// The site on 127.0.0.1 too: a foreign name resolving to loopback.
	rebound = httptest.NewRecorder()
	r = httptest.NewRequest(http.MethodGet, "/", nil)
	r.Host = "evil.example"
	siteHandler.ServeHTTP(rebound, r)
	if rebound.Code != http.StatusForbidden {
		t.Errorf("rebound name on the site: %d, want 403", rebound.Code)
	}
}

// sessionHere matches the page's session line: the resource's text between
// the markers the browser binds to.
var sessionHere = regexp.MustCompile(`<p class="session"><!--ts\$[^>]*-->A session is here\.<!--/ts\$[^>]*--></p>`)

// TestLANSession starts a session on the LAN listener as main serves it,
// over plain HTTP to a LAN address: ui.PlainHTTP sends the cookie session
// without Secure, which a browser keeps there, and the page reads it.
func TestLANSession(t *testing.T) {
	_, lanServer := servers("127.0.0.1:8080", "192.168.1.5:8080", "127.0.0.1:8081", "192.168.1.5:8081")
	r := httptest.NewRequest(http.MethodPost, "http://192.168.1.5:8081/_templstack/call/lan.signin", strings.NewReader("[]"))
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("X-Templstack-Request", "1")
	r.Header.Set("Origin", "http://192.168.1.5:8081")
	rec := httptest.NewRecorder()
	lanServer.Handler.ServeHTTP(rec, r)
	cookie := rec.Header().Get("Set-Cookie")
	if rec.Code != http.StatusOK || !strings.HasPrefix(cookie, "session=") || !strings.HasSuffix(cookie, "; Path=/; Max-Age=3600; HttpOnly; SameSite=Lax") {
		t.Fatalf("sign-in: %d, Set-Cookie %q", rec.Code, cookie)
	}
	r = httptest.NewRequest(http.MethodGet, "http://192.168.1.5:8081/p/demo", nil)
	r.Header.Set("Cookie", strings.Split(cookie, ";")[0])
	rec = httptest.NewRecorder()
	lanServer.Handler.ServeHTTP(rec, r)
	if !sessionHere.MatchString(rec.Body.String()) {
		t.Errorf("the page after the sign-in: %d\n%s", rec.Code, rec.Body)
	}
}

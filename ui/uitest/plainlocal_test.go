package uitest

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strings"
	"testing"

	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/ui"
	"github.com/yspoof/templstack/ui/uitest/internal/fixture"
)

// toolHost is the host of a local tool's window: a loopback address, which
// a browser treats as a secure context without TLS.
const toolHost = "127.0.0.1:47600"

// localWant returns what a plain client of the local host sends for kind:
// what the HTTPS client sends, without TLS, on http://host.
func localWant(kind, host string) string {
	want := strings.ReplaceAll(httpsGolden[kind], "host=localhost tls=true", "host="+host+" tls=false")
	return strings.ReplaceAll(want, "https://localhost", "http://"+host)
}

// Requirement "What a plain client's requests carry", scenario "Local
// host's headers": per kind, the HTTPS client's headers but for the scheme,
// Host and Origin.
func TestPlainLocalHeaders(t *testing.T) {
	for _, host := range []string{toolHost, "localhost:8080", "app.localhost:8080", "[::1]:8080"} {
		s := &spy{h: ui.PlainHTTP(fixture.App(), host)}
		for kind, got := range sendEach(t, NewPlain(t, s, host), s) {
			if want := localWant(kind, host); got != want {
				t.Errorf("%s %s:\n%s\nwant:\n%s", host, kind, got, want)
			}
		}
	}
}

// A LAN host keeps the headers of a browser outside the local machine:
// none of Sec-Fetch-*.
func TestPlainLanHeadersUnchanged(t *testing.T) {
	for _, host := range []string{lanHost, "lan.example:8080"} {
		s := &spy{h: ui.PlainHTTP(fixture.App(), host)}
		c := NewPlain(t, s, host)
		c.Call(fixture.Greet, "Ada")
		if got := describe(s.last()); strings.Contains(got, "Sec-Fetch") {
			t.Errorf("%s:\n%s", host, got)
		}
	}
}

// localTool runs one visitor of a local tool through the handler h: a
// cookie set by the handler and planted, replaced by the handler, a
// session, a flash across a redirect, a call, a shard, and the
// cross-origin check, which the Sec-Fetch-Site of the client passes.
// secure: the handler names its cookies in the secure form.
func localTool(t *testing.T, h http.Handler, secure bool) {
	t.Helper()
	s := &spy{h: h}
	c := NewPlain(t, s, toolHost)
	theme := func() string {
		page := c.Get("/theme")
		return regexp.MustCompile(`<p class="theme">([^<]*)</p>`).FindStringSubmatch(page.Clean() + `<p class="theme"></p>`)[1]
	}
	if a := c.Get("/set?theme=dark"); a.Status != http.StatusOK || c.Cookie("theme") != "dark" || theme() != "dark" {
		t.Errorf("ui.SetCookie: %d %v, Cookie %q", a.Status, a.Header["Set-Cookie"], c.Cookie("theme"))
	}
	c.SetCookie("theme", "light")
	if c.Cookie("theme") != "light" || theme() != "light" {
		t.Errorf("planted theme: Cookie %q", c.Cookie("theme"))
	}
	if c.Get("/set?theme=blue"); c.Cookie("theme") != "blue" || theme() != "blue" {
		t.Errorf("the handler's replacement of a planted cookie: Cookie %q", c.Cookie("theme"))
	}
	// The handler's form replaced the planted twin: one cookie is sent.
	want := "theme=blue"
	if secure {
		want = "__Host-theme=blue"
	}
	if got := s.last().Header.Get("Cookie"); got != want {
		t.Errorf("cookies sent: %q, want %q", got, want)
	}
	if !Value[bool](c.Call(fixture.SignIn, "ana", "secret")) || c.Cookie("session") == "" {
		t.Fatal("sign-in: no session")
	}
	if a := c.Get("/members"); a.Status != http.StatusOK || !strings.Contains(a.Clean(), `<p class="who">ana</p>`) {
		t.Errorf("GET /members: %d %v", a.Status, s.last().Header["Cookie"])
	}
	if a := c.Call(fixture.SignOut); a.Redirect() != "/" || c.Cookie("session") != "" {
		t.Errorf("sign-out: %q, session %q", a.Redirect(), c.Cookie("session"))
	}
	a := c.Submit("/signup", fixture.SignUp, url.Values{"Name": {"linus"}, "Age": {"42"}})
	if kind, text := a.Flash(); a.Status != http.StatusSeeOther || kind != "success" || text != "Saved" {
		t.Errorf("flash: %d %q %q", a.Status, kind, text)
	}
	if page := c.Get("/welcome"); !strings.Contains(page.Clean(), `<p class="flash flash-success">Saved</p>`) {
		t.Errorf("the destination's flash:\n%s", page.Body)
	}
	if got := Value[string](c.Call(fixture.Greet, "Ada")); got != "Hello, Ada, from the server." {
		t.Errorf("call: %q", got)
	}
	if a := c.Refresh(c.Get("/").Shard(fixture.Results, 2)); a.Status != http.StatusOK {
		t.Errorf("shard: %d %s", a.Status, a.Body)
	}
	for _, test := range []struct {
		origin, site string
		want         int
	}{
		{"http://" + toolHost, "same-origin", http.StatusOK},
		{"http://evil.example", "", http.StatusForbidden},
		{"http://" + toolHost, "cross-site", http.StatusForbidden},
	} {
		r := httptest.NewRequest(http.MethodPost, "/_templstack/call/fixture.greet", strings.NewReader(`["Ada"]`))
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("X-Templstack-Request", "1")
		r.Header.Set("Origin", test.origin)
		if test.site != "" {
			r.Header.Set("Sec-Fetch-Site", test.site)
		}
		if a := c.Do(r); a.Status != test.want || s.last().Host != toolHost || s.last().TLS != nil {
			t.Errorf("Do from %s (%s): %d, want %d", test.origin, test.site, a.Status, test.want)
		}
	}
}

// Requirement "A client of a local host", scenario "Handler behind Hosts":
// the secure names work over plain HTTP, in both modes (plain names in
// development mode).
func TestPlainLocalOfHosts(t *testing.T) {
	inModes(t, func(t *testing.T) {
		localTool(t, ui.Hosts(plainApp(), toolHost), !render.Dev)
	})
}

// Scenario "Handler behind PlainHTTP": the plain names work.
func TestPlainLocalOfPlainHTTP(t *testing.T) {
	inModes(t, func(t *testing.T) {
		localTool(t, ui.PlainHTTP(plainApp(), toolHost), false)
	})
}

// Scenario "Handler behind HostsFunc": the hosts the rule admits are
// served, another one is refused.
func TestPlainLocalOfHostsFunc(t *testing.T) {
	inModes(t, func(t *testing.T) {
		allow := func(host string) bool { return host == toolHost || host == "localhost:47600" }
		h := ui.HostsFunc(plainApp(), allow)
		for host, want := range map[string]int{toolHost: http.StatusOK, "localhost:47600": http.StatusOK, "[::1]:47600": http.StatusForbidden} {
			if a := NewPlain(t, h, host).Get("/"); a.Status != want {
				t.Errorf("%s: %d, want %d", host, a.Status, want)
			}
		}
		localTool(t, h, !render.Dev)
	})
}

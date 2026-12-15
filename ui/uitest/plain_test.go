package uitest

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strings"
	"testing"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/ui"
	"github.com/yspoof/templstack/ui/uitest/internal/fixture"
)

// lanHost is the host of the plain HTTP page of these tests: an address,
// which development mode serves too.
const lanHost = "192.168.1.5:8080"

// plainApp is the fixture's application with /set, a page that sets the
// cookie theme to the query's theme with ui.SetCookie.
func plainApp() http.Handler {
	mux := http.NewServeMux()
	mux.Handle("/set", ui.Page(func(r *http.Request) templ.Component {
		return templ.ComponentFunc(func(ctx context.Context, _ io.Writer) error {
			ui.SetCookie(ctx, "theme", r.URL.Query().Get("theme"), 0)
			return nil
		})
	}))
	mux.Handle("/", fixture.App())
	return mux
}

// plainWant returns what a plain client of lanHost sends for kind: what the
// HTTPS client sends, without Sec-Fetch-Site, without TLS, on
// http://lanHost.
func plainWant(kind string) string {
	want := regexp.MustCompile("Sec-Fetch-Site: [a-z-]+\n").ReplaceAllString(httpsGolden[kind], "")
	want = strings.ReplaceAll(want, "host=localhost tls=true", "host="+lanHost+" tls=false")
	return strings.ReplaceAll(want, "https://localhost", "http://"+lanHost)
}

// Requirement "What a plain client's requests carry": per kind, no TLS,
// Host, no Sec-Fetch-* header, Origin where the HTTPS client sends it, the
// runtime's headers unchanged.
func TestPlainClientHeaders(t *testing.T) {
	inModes(t, func(t *testing.T) {
		s := &spy{h: ui.PlainHTTP(fixture.App(), lanHost)}
		for kind, got := range sendEach(t, NewPlain(t, s, lanHost), s) {
			if want := plainWant(kind); got != want {
				t.Errorf("%s:\n%s\nwant:\n%s", kind, got, want)
			}
		}
	})
}

// Requirement "Cookies of a plain client", scenario "Handler declared plain
// HTTP", in both modes: ui.SetCookie, a planted cookie, a session and a
// flash across a redirect, under the plain names; a call and a shard pass
// the cross-origin check, which compares Origin with Host.
func TestPlainClientOfPlainHTTP(t *testing.T) {
	inModes(t, func(t *testing.T) {
		s := &spy{h: ui.PlainHTTP(plainApp(), lanHost)}
		c := NewPlain(t, s, lanHost)
		if a := c.Get("/set?theme=dark"); a.Status != http.StatusOK || c.Cookie("theme") != "dark" {
			t.Errorf("ui.SetCookie: %d %v, Cookie %q", a.Status, a.Header["Set-Cookie"], c.Cookie("theme"))
		}
		if a := c.Get("/theme"); !strings.Contains(a.Clean(), `<p class="theme">dark</p>`) || s.last().Header.Get("Cookie") != "theme=dark" {
			t.Errorf("theme read back: %v\n%s", s.last().Header["Cookie"], a.Body)
		}
		c.SetCookie("theme", "light")
		if a := c.Get("/theme"); !strings.Contains(a.Clean(), `<p class="theme">light</p>`) {
			t.Errorf("planted theme:\n%s", a.Body)
		}
		if !Value[bool](c.Call(fixture.SignIn, "ana", "secret")) || c.Cookie("session") == "" {
			t.Fatal("sign-in: no session")
		}
		if a := c.Get("/members"); a.Status != http.StatusOK || !strings.Contains(a.Clean(), `<p class="who">ana</p>`) ||
			!strings.Contains(s.last().Header.Get("Cookie"), "session=") || strings.Contains(s.last().Header.Get("Cookie"), "__Host-") {
			t.Errorf("GET /members: %d %v", a.Status, s.last().Header["Cookie"])
		}
		if a := c.Call(fixture.SignOut); a.Redirect() != "/" || c.Cookie("session") != "" {
			t.Errorf("sign-out: %d %q, session %q", a.Status, a.Redirect(), c.Cookie("session"))
		}
		if a := c.Get("/members"); a.Status != http.StatusSeeOther {
			t.Errorf("after the sign-out: %d", a.Status)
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
		// The check that let them through compares Origin with Host: the
		// same call from another origin is refused. Do sends the request as
		// it is, so the spy also shows the Host, no TLS and no Sec-Fetch-Site
		// of the plain client; the origin of the client's own page repeats
		// the call above.
		for origin, want := range map[string]int{"http://" + lanHost: http.StatusOK, "http://evil.example": http.StatusForbidden} {
			r := httptest.NewRequest(http.MethodPost, "/_templstack/call/fixture.greet", strings.NewReader(`["Ada"]`))
			r.Header.Set("Content-Type", "application/json")
			r.Header.Set("X-Templstack-Request", "1")
			r.Header.Set("Origin", origin)
			if a := c.Do(r); a.Status != want || s.last().Host != lanHost || s.last().TLS != nil || s.last().Header.Values("Sec-Fetch-Site") != nil {
				t.Errorf("Do from %s: %d, want %d; %s %v", origin, a.Status, want, s.last().Host, s.last().Header)
			}
		}
	})
}

// Scenario "Handler of plain HTTP behind Hosts": outside development mode
// the jar keeps none of the framework's cookies, so the session does not
// reach the next page; in development mode they are plain and kept.
func TestPlainClientOfHosts(t *testing.T) {
	inModes(t, func(t *testing.T) {
		c := NewPlain(t, ui.Hosts(plainApp(), lanHost), lanHost)
		dev := render.Dev
		if a := c.Get("/set?theme=dark"); a.Status != http.StatusOK || len(a.Header["Set-Cookie"]) != 1 {
			t.Fatalf("ui.SetCookie: %d %v", a.Status, a.Header)
		}
		if !Value[bool](c.Call(fixture.SignIn, "ana", "secret")) {
			t.Fatal("sign-in refused")
		}
		kept := len(c.jar.Cookies(c.pageURL("/")))
		a := c.Get("/members")
		switch {
		case dev && (kept != 2 || a.Status != http.StatusOK):
			t.Errorf("development: %d cookies kept, GET /members %d", kept, a.Status)
		case !dev && (kept != 0 || a.Status != http.StatusSeeOther || c.Cookie("theme") != ""):
			t.Errorf("production: %d cookies kept, GET /members %d", kept, a.Status)
		}
	})
}

// Requirement "A client of a plain HTTP page": a host outside the
// allowlist is refused, a name outside development mode's rule too, a bad
// host fails the test; With keeps the origin.
func TestPlainClientHosts(t *testing.T) {
	inModes(t, func(t *testing.T) {
		if a := NewPlain(t, ui.PlainHTTP(fixture.App(), lanHost), "192.168.1.6:8080").Get("/"); a.Status != http.StatusForbidden {
			t.Errorf("another host: %d", a.Status)
		}
		want := http.StatusOK
		if render.Dev {
			want = http.StatusForbidden
		}
		s := &spy{h: ui.PlainHTTP(fixture.App(), "lan.example:8080")}
		c := NewPlain(t, s, "LAN.example:8080")
		if a := c.With(t).Get("/"); a.Status != want || s.last().Host != "lan.example:8080" || s.last().TLS != nil {
			t.Errorf("a name: %d, want %d; %s TLS %t", a.Status, want, s.last().Host, s.last().TLS != nil)
		}
	})
	mustFail(t, func(ft testing.TB) { NewPlain(ft, newSpy(), "http://lan.example") }, "uitest.NewPlain", `"http://lan.example"`, "no scheme")
	mustFail(t, func(ft testing.TB) { NewPlain(ft, newSpy(), "lan.example:80") }, "uitest.NewPlain", `"lan.example:80"`, "no port for http's default one", `write "lan.example"`)
	mustFail(t, func(ft testing.TB) { NewPlain(ft, nil, lanHost) }, "uitest.NewPlain", "nil")
}

// The plain jar drops what a browser on a plain HTTP page drops, whatever
// the handler: Secure, __Host- and __Secure- cookies, any case.
func TestPlainJar(t *testing.T) {
	h := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		for _, c := range []string{"a=1; Secure", "__Host-b=2; Path=/", "__secure-c=3", "d=4"} {
			w.Header().Add("Set-Cookie", c)
		}
		w.Write([]byte(r.Header.Get("Cookie")))
	})
	c := NewPlain(t, h, lanHost)
	c.Get("/")
	if got := c.Get("/").Body; got != "d=4" {
		t.Errorf("plain jar: %q", got)
	}
	https := New(t, h)
	https.Get("/")
	if got := https.Get("/").Body; got != "a=1; __Host-b=2; __secure-c=3; d=4" {
		t.Errorf("HTTPS jar: %q", got)
	}
}

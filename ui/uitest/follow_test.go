package uitest

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/yspoof/templstack/ui/uitest/internal/fixture"
	"github.com/yspoof/templstack/ui/uitest/internal/fixture/data"
)

// hop is the answer of a path of redirecting: status with the Location
// location, or, for a 204, the destination redirect, and the cookie cookie
// when it is not "".
type hop struct {
	status                     int
	location, redirect, cookie string
}

// redirecting returns the fixture's application with the paths of table
// answering as they say, whatever the method, and /echo... answering with
// its request target and Cookie header.
func redirecting(table map[string]hop) http.Handler {
	app := fixture.App()
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch h, ok := table[r.URL.Path]; {
		case ok:
			if h.cookie != "" {
				w.Header().Add("Set-Cookie", h.cookie)
			}
			if h.location != "" {
				w.Header().Set("Location", h.location)
			}
			if h.redirect != "" {
				w.Header().Set("X-Templstack-Redirect", h.redirect)
			}
			w.WriteHeader(h.status)
		case strings.HasPrefix(r.URL.Path, "/echo") || strings.HasPrefix(r.URL.Path, "/dir/"):
			fmt.Fprintf(w, "echo %s %s cookie=%s", r.Method, r.RequestURI, r.Header.Get("Cookie"))
		default:
			app.ServeHTTP(w, r)
		}
	})
}

// sent returns what the spy saw of the request send makes.
func sent(s *spy, send func() *Answer) string {
	send()
	return describe(s.last())
}

// Follow sends the one request a browser sends next for a document
// redirect: a GET of Location as a document (Get), also for a 307 or 308
// of a GET. A chain is followed one call a hop, and every request is the
// one Get sends.
func TestFollowDocument(t *testing.T) {
	s := &spy{h: redirecting(map[string]hop{
		"/one":   {status: 301, location: "/two"},
		"/two":   {status: 302, location: "/echo"},
		"/seven": {status: 307, location: "/echo?a=1"},
		"/eight": {status: 308, location: "/echo?a=2"},
	})}
	c := New(t, s)
	a := c.Get("/one")
	if a.Status != 301 {
		t.Fatalf("/one: %d", a.Status)
	}
	if got, want := sent(s, func() *Answer { a = c.Follow(a); return a }), sent(s, func() *Answer { return c.Get("/two") }); got != want || a.Status != 302 || a.Redirect() != "/echo" {
		t.Errorf("first hop: %d %q\n%s\nwant\n%s", a.Status, a.Redirect(), got, want)
	}
	if got, want := sent(s, func() *Answer { a = c.Follow(a); return a }), sent(s, func() *Answer { return c.Get("/echo") }); got != want || a.Status != 200 || !strings.HasPrefix(a.Body, "echo GET /echo ") {
		t.Errorf("second hop: %d %q\n%s\nwant\n%s", a.Status, a.Body, got, want)
	}
	for path, target := range map[string]string{"/seven": "/echo?a=1", "/eight": "/echo?a=2"} {
		got := c.Follow(c.Get(path))
		if r := s.last(); r.Method != http.MethodGet || r.RequestURI != target || !strings.HasPrefix(got.Body, "echo GET "+target) {
			t.Errorf("%s: %s %s, %q", path, r.Method, r.RequestURI, got.Body)
		}
	}
}

// A guard that redirects to a page: the hop of a document load lands on it.
func TestFollowGuard(t *testing.T) {
	c := New(t, fixture.App())
	a := c.Follow(c.Get("/members"))
	if a.Status != http.StatusOK || !strings.Contains(a.Clean(), "<h1>Sign in</h1>") {
		t.Errorf("document: %d\n%s", a.Status, a.Clean())
	}
	a = c.Follow(c.Navigate("/members"))
	if a.Status != http.StatusOK || !strings.Contains(a.Clean(), "<h1>Sign in</h1>") {
		t.Errorf("in place: %d\n%s", a.Status, a.Clean())
	}
}

// A form's success redirect, document or in place, lands on its page: the
// flash cookie the redirecting answer set is sent with the hop, and the
// request is the one of the helper the runtime would use: Get for a
// document submission, Navigate for one in place.
func TestFollowSubmission(t *testing.T) {
	values := url.Values{"Name": {"linus"}, "Age": {"42"}}
	for _, s := range []struct {
		name    string
		options []SubmitOption
		status  int
		mirror  func(*Client) *Answer
	}{
		{"document", nil, http.StatusSeeOther, func(c *Client) *Answer { return c.Get("/welcome") }},
		{"in place", []SubmitOption{InPlace()}, http.StatusNoContent, func(c *Client) *Answer { return c.Navigate("/welcome") }},
	} {
		t.Run(s.name, func(t *testing.T) {
			spied := newSpy()
			c := New(t, spied)
			posted := c.Submit("/signup", fixture.SignUp, values, s.options...)
			if posted.Status != s.status || posted.Redirect() != "/welcome" {
				t.Fatalf("submit: %d %q", posted.Status, posted.Redirect())
			}
			var landed *Answer
			got := sent(spied, func() *Answer { landed = c.Follow(posted); return landed })
			if landed.Status != http.StatusOK || !strings.Contains(landed.Clean(), `<p class="flash flash-success">Saved</p>`) {
				t.Errorf("landing: %d\n%s", landed.Status, landed.Clean())
			}
			other := New(t, spied)
			other.Submit("/signup", fixture.SignUp, values, s.options...)
			if want := sent(spied, func() *Answer { return s.mirror(other) }); got != want {
				t.Errorf("request:\n%s\nwant\n%s", got, want)
			}
		})
	}
}

// A procedure's redirect answer is followed as a navigation in place.
func TestFollowProcedure(t *testing.T) {
	s := newSpy()
	c := New(t, s)
	out := c.Call(fixture.SignOut)
	var landed *Answer
	got := sent(s, func() *Answer { landed = c.Follow(out); return landed })
	if landed.Status != http.StatusOK || landed.Redirect() != "" {
		t.Errorf("landing: %d %v", landed.Status, landed.Header)
	}
	if want := sent(s, func() *Answer { return c.Navigate("/") }); got != want || !strings.HasPrefix(got, "GET / ") {
		t.Errorf("request:\n%s\nwant\n%s", got, want)
	}
}

// What a redirect answer asks is sent as the helper that matches the answer
// sends it, with the client's Header and its cookies: the hop of a client
// of NewPlain too, and of one of From.
func TestFollowSendsWhatTheHelperSends(t *testing.T) {
	table := map[string]hop{
		"/doc":     {status: 303, location: "/echo"},
		"/runtime": {status: 204, redirect: "/echo"},
	}
	for name, c := range map[string]func(*testing.T, http.Handler) *Client{
		"New":      func(t *testing.T, h http.Handler) *Client { return New(t, h) },
		"NewPlain": func(t *testing.T, h http.Handler) *Client { return NewPlain(t, h, "lan.example") },
		"From":     func(t *testing.T, h http.Handler) *Client { return New(t, h).From("https://evil.example") },
	} {
		t.Run(name, func(t *testing.T) {
			s := &spy{h: redirecting(table)}
			c := c(t, s)
			c.Header.Set("Accept", "text/plain")
			c.Header.Set("Accept-Language", "pt-BR")
			for path, mirror := range map[string]func(string) *Answer{"/doc": c.Get, "/runtime": c.Navigate} {
				a := mirror(path)
				got := sent(s, func() *Answer { return c.Follow(a) })
				if want := sent(s, func() *Answer { return mirror("/echo") }); got != want {
					t.Errorf("%s:\n%s\nwant\n%s", path, got, want)
				}
			}
		})
	}
}

// FollowFrom sends what NavigateFrom sends from the page on screen: the
// head digest of that page. Follow names no page, so it sends none. A
// redirect of a view navigation is followed so too.
func TestFollowFrom(t *testing.T) {
	withPageData(t)
	s := newSpy()
	c := New(t, s)
	from := c.Get("/signin")
	digest := headTag.FindStringSubmatch(from.Body)[1]
	away := c.Navigate("/members")
	var landed *Answer
	got := sent(s, func() *Answer { landed = c.FollowFrom(from, away); return landed })
	if want := sent(s, func() *Answer { return c.NavigateFrom(from, "/signin") }); got != want || landed.Status != http.StatusOK {
		t.Errorf("request:\n%s\nwant\n%s", got, want)
	}
	if h := s.last().Header.Values("X-Templstack-Head"); len(h) != 1 || h[0] != digest {
		t.Errorf("X-Templstack-Head %q, want %q", h, digest)
	}
	c.Follow(away)
	if h := s.last().Header.Values("X-Templstack-Head"); h != nil {
		t.Errorf("Follow sent X-Templstack-Head %q", h)
	}
	view := c.ViewNavigate(c.Get("/data"), "/data", Read(data.Posts, -1))
	if view.Redirect() != "/signin" {
		t.Fatalf("view navigation: %d %v", view.Status, view.Header)
	}
	got = sent(s, func() *Answer { return c.FollowFrom(from, view) })
	if want := sent(s, func() *Answer { return c.NavigateFrom(from, "/signin") }); got != want {
		t.Errorf("after a view navigation:\n%s\nwant\n%s", got, want)
	}
}

// The cookies a redirecting answer sets are sent with the hop, for a
// document redirect and for the runtime's.
func TestFollowSendsTheCookiesOfTheRedirect(t *testing.T) {
	h := redirecting(map[string]hop{
		"/login":  {status: 303, location: "/echo", cookie: "visit=ana; Path=/"},
		"/signed": {status: 204, redirect: "/echo", cookie: "again=1; Path=/"},
	})
	c := New(t, h)
	if got := c.Follow(c.Get("/login")).Body; !strings.Contains(got, "visit=ana") {
		t.Errorf("document: %q", got)
	}
	c = New(t, h)
	if got := c.Follow(c.Navigate("/signed")).Body; !strings.Contains(got, "again=1") {
		t.Errorf("in place: %q", got)
	}
}

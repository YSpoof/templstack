package uitest

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"testing"

	"github.com/yspoof/templstack/ui"
	"github.com/yspoof/templstack/ui/uitest/internal/fixture"
	"github.com/yspoof/templstack/ui/uitest/internal/fixture/data"
)

// Every helper of a client From another site, or from an opaque origin,
// is refused with 403, and the function did not run: no event emitted, no
// note recorded, no result in the answer. A page loaded from there still
// answers, and the client it was made of, which shares its cookies, is not
// refused.
func TestFromRefused(t *testing.T) {
	withPageData(t)
	for _, origin := range []string{"https://evil.example", "null", "https://localhost:8443"} {
		t.Run(origin, func(t *testing.T) {
			c := New(t, fixture.App())
			emits := RecordEmits(t)
			page := c.Get("/")
			x := c.From(origin)
			answers := map[string]*Answer{
				"Call":           x.Call(fixture.Save, "forged"),
				"Stream":         x.Stream(fixture.Ticks, 2),
				"Submit":         x.Submit("/signup", fixture.Dialog, url.Values{"Note": {"forged"}}),
				"Submit InPlace": x.Submit("/signup", fixture.Dialog, url.Values{"Note": {"forged"}}, InPlace()),
				"Refresh":        x.Refresh(page.Shard(fixture.Results, 1), "gol", 5),
				"Resource":       x.Resource(fixture.Posts, 1),
				"PageData":       x.PageData("/data", Read(data.Posts, 1)),
				"ViewNavigate":   x.ViewNavigate(c.Get("/data"), "/data", Read(data.Posts, 1)),
				"Showing Call":   x.Showing(page.Shard(fixture.List, 1)).Call(fixture.Add, "forged"),
				"Resources Call": x.ShowingResources(Shown(fixture.Posts, 1)).Call(fixture.Ride, "posts"),
				"With(t) Call":   x.With(t).Call(fixture.Save, "forged"),
			}
			for name, a := range answers {
				if a.Status != http.StatusForbidden || strings.Contains(a.Body, "post ") || strings.Contains(a.Body, "golang") {
					t.Errorf("%s: %d %q", name, a.Status, a.Body)
				}
			}
			mustFail(t, func(ft testing.TB) { x.With(ft).Live(page) }, "uitest.Live", "status 403")
			if got := emits.Taken(); len(got) != 0 || fixture.LastNote() == "forged" || strings.Contains(c.Get("/").Body, "forged") {
				t.Errorf("the functions ran: %v, note %q", got, fixture.LastNote())
			}
			for _, get := range []*Answer{x.Get("/"), x.Navigate("/")} {
				if get.Status != http.StatusOK {
					t.Errorf("a page from %s: %d", origin, get.Status)
				}
			}
			c.SetCookie("theme", "dark")
			if x.Cookie("theme") != "dark" || c.Call(fixture.Save, "own").Status != http.StatusOK {
				t.Errorf("the client it was made of: cookie %q", x.Cookie("theme"))
			}
		})
	}
}

// A client From its own origin is the client itself: its helpers pass.
func TestFromOwnOrigin(t *testing.T) {
	c := New(t, fixture.App()).From("https://localhost")
	if a := c.Call(fixture.Greet, "Ada"); Value[string](a) != "Hello, Ada, from the server." {
		t.Errorf("%d %q", a.Status, a.Body)
	}
}

// The headers a browser sends from a page of another origin: Origin where
// it sends one (not on a document load), Sec-Fetch-Site as it computes it,
// and on a plain HTTP page outside the local machine Origin alone. Do adds
// none.
func TestFromHeaders(t *testing.T) {
	for _, test := range []struct {
		name, origin, site string
		new                func(t *testing.T, h http.Handler) *Client
	}{
		{"cross-site", "https://evil.example", "cross-site", func(t *testing.T, h http.Handler) *Client { return New(t, h) }},
		{"another scheme", "http://localhost", "cross-site", func(t *testing.T, h http.Handler) *Client { return New(t, h) }},
		{"a name under localhost", "https://app.localhost", "cross-site", func(t *testing.T, h http.Handler) *Client { return New(t, h) }},
		{"another port", "https://localhost:8443", "same-site", func(t *testing.T, h http.Handler) *Client { return New(t, h) }},
		{"opaque", "null", "cross-site", func(t *testing.T, h http.Handler) *Client { return New(t, h) }},
		{"own", "https://localhost", "same-origin", func(t *testing.T, h http.Handler) *Client { return New(t, h) }},
		{"plain LAN", "http://evil.example", "", func(t *testing.T, h http.Handler) *Client { return NewPlain(t, h, lanHost) }},
		{"plain LAN opaque", "null", "", func(t *testing.T, h http.Handler) *Client { return NewPlain(t, h, lanHost) }},
		{"plain loopback", "http://127.0.0.1:3000", "same-site", func(t *testing.T, h http.Handler) *Client { return NewPlain(t, h, toolHost) }},
		{"plain loopback, localhost", "http://localhost:47600", "cross-site", func(t *testing.T, h http.Handler) *Client { return NewPlain(t, h, toolHost) }},
	} {
		t.Run(test.name, func(t *testing.T) {
			s := &spy{h: ui.PlainHTTP(fixture.App(), "localhost", lanHost, toolHost)}
			c := test.new(t, s).From(test.origin)
			check := func(what, origin, site string) {
				t.Helper()
				r := s.last()
				if r.Header.Get("Origin") != origin || r.Header.Get("Sec-Fetch-Site") != site || len(r.Header.Values("Origin")) > 1 || len(r.Header.Values("Sec-Fetch-Site")) > 1 {
					t.Errorf("%s: Origin %q, Sec-Fetch-Site %q; want %q, %q", what, r.Header.Values("Origin"), r.Header.Values("Sec-Fetch-Site"), origin, site)
				}
			}
			c.Get("/")
			check("Get", "", test.site)
			navigateOrigin := test.origin
			if test.site == "same-origin" {
				navigateOrigin = ""
			}
			c.Navigate("/")
			check("Navigate", navigateOrigin, test.site)
			a := c.Call(fixture.Greet, "Ada")
			check("Call", test.origin, test.site)
			if refused := a.Status == http.StatusForbidden; refused == (test.site == "same-origin") {
				t.Errorf("Call: %d %q", a.Status, a.Body)
			}
			c.Do(httptest.NewRequest(http.MethodGet, "/", nil))
			check("Do", "", "")
		})
	}
}

// An origin a browser never sends, or one whose site depends on the
// browser's list of public suffixes, fails the test before any request.
func TestFromRefusesOrigins(t *testing.T) {
	s := newSpy()
	c := New(t, s)
	for _, origin := range []string{"", "evil.example", "https://evil.example/", "https://evil.example/x", "https://evil.example?q", "ftp://evil.example", "https://user@evil.example", "https://Evil.example", "https://localhost:443", "https://", "nul"} {
		mustFail(t, func(ft testing.TB) { c.With(ft).From(origin) }, "uitest.From", origin)
	}
	sub := NewPlain(t, s, "app.localhost:3000")
	mustFail(t, func(ft testing.TB) { sub.With(ft).From("http://x.app.localhost:3000") }, "uitest.From", "public suffixes")
	// Two names under one name under .localhost are of one site to a
	// browser that counts localhost as a suffix: no cross-site either.
	sibling := NewPlain(t, s, "a.app.localhost:3000")
	mustFail(t, func(ft testing.TB) { sibling.With(ft).From("http://b.app.localhost:3000") }, "uitest.From", "public suffixes")
	mustFail(t, func(ft testing.TB) { sibling.With(ft).From("http://x.y.app.localhost:3000") }, "uitest.From", "public suffixes")
	// Another scheme is another site, whatever the labels.
	if got := failing(t, func(ft testing.TB) {
		if site := sibling.With(ft).From("https://b.app.localhost").site; site != "cross-site" {
			ft.Fatalf("Sec-Fetch-Site %q", site)
		}
	}); got != "" {
		t.Errorf("a sibling of another scheme: %s, want cross-site", got)
	}
	if n := s.count(); n != 0 {
		t.Errorf("%d requests reached the handler", n)
	}
}

// A client From another site, or of Showing, has a Header of its own: a
// header set on it changes nothing of the client it was made of, nor the
// reverse.
func TestFromCopiesHeader(t *testing.T) {
	c := New(t, http.NotFoundHandler())
	c.Header.Set("X-Own", "1")
	from, shown := c.From("https://evil.example"), c.Showing()
	from.Header.Set("X-From", "1")
	shown.Header.Set("X-Shown", "1")
	c.Header.Set("X-Later", "1")
	for _, h := range []struct {
		name   string
		header http.Header
		want   string
	}{{"the client", c.Header, "X-Later X-Own"}, {"From", from.Header, "X-From X-Own"}, {"Showing", shown.Header, "X-Own X-Shown"}} {
		var keys []string
		for key := range h.header {
			keys = append(keys, key)
		}
		slices.Sort(keys)
		if got := strings.Join(keys, " "); got != h.want {
			t.Errorf("%s: headers %s, want %s", h.name, got, h.want)
		}
	}
}

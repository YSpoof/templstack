package uitest

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/yspoof/templstack/ui/uitest/internal/fixture/data"
)

// The address of the hop is the Location resolved against the request's
// URL as a browser does, the fragment dropped, sent as written: an escaped
// slash and a query with & stay. A same-origin absolute URL is its path and
// query. The runtime's destination is a path or an absolute URL.
func TestFollowAddress(t *testing.T) {
	const from = "/dir/sub/page?page=1"
	for _, s := range []struct{ name, location, want string }{
		{"parent", "../x", "/dir/x"},
		{"sibling", "other", "/dir/sub/other"},
		{"query only", "?page=2", "/dir/sub/page?page=2"},
		{"fragment only", "#top", from},
		{"fragment", "/landing#top", "/landing"},
		{"absolute", "https://localhost/echo?x=1&y=%26#f", "/echo?x=1&y=%26"},
		{"absolute without a path", "https://localhost", "/"},
		{"default port", "https://localhost:443/echo", "/echo"},
		{"scheme relative", "//localhost/echo/a", "/echo/a"},
		{"space", "/echo/a b", "/echo/a%20b"},
		{"escaped slash and &", "/echo/a%2Fb?x=1&y=2", "/echo/a%2Fb?x=1&y=2"},
	} {
		t.Run("document "+s.name, func(t *testing.T) {
			spied := &spy{h: redirecting(map[string]hop{"/dir/sub/page": {status: 303, location: s.location}})}
			c := New(t, spied)
			c.Follow(c.Get(from))
			if got := spied.last().RequestURI; got != s.want || spied.last().Method != http.MethodGet {
				t.Errorf("%s %s, want GET %s", spied.last().Method, got, s.want)
			}
		})
	}
	for _, s := range []struct{ name, destination, want string }{
		{"path", "/echo/a%2Fb?x=1&y=2", "/echo/a%2Fb?x=1&y=2"},
		{"absolute", "https://localhost/echo?x=1&y=2", "/echo?x=1&y=2"},
	} {
		t.Run("runtime "+s.name, func(t *testing.T) {
			spied := &spy{h: redirecting(map[string]hop{"/dir/sub/page": {status: 204, redirect: s.destination}})}
			c := New(t, spied)
			c.Follow(c.Navigate(from))
			if got := spied.last().RequestURI; got != s.want || spied.last().Header.Get("X-Templstack-Navigate") != "1" {
				t.Errorf("%s %v, want %s", got, spied.last().Header, s.want)
			}
		})
	}
	t.Run("plain", func(t *testing.T) {
		spied := &spy{h: redirecting(map[string]hop{"/dir/sub/page": {status: 303, location: "http://lan.example/echo?x=1"}})}
		c := NewPlain(t, spied, "lan.example")
		c.Follow(c.Get(from))
		if got := spied.last().RequestURI; got != "/echo?x=1" {
			t.Errorf("got %s", got)
		}
	})
}

// Each refusal fails the test, naming the helper and the reason, before a
// request is sent.
func TestFollowRefusals(t *testing.T) {
	h := &spy{h: redirecting(map[string]hop{
		"/ok":        {status: 200},
		"/nothing":   {status: 204},
		"/notmod":    {status: 304, location: "/echo"},
		"/multiple":  {status: 300, location: "/echo"},
		"/nolink":    {status: 301},
		"/permanent": {status: 308, location: "/echo"},
		"/temporary": {status: 307, location: "/echo"},
		"/other":     {status: 303, location: "https://evil.example/x"},
		"/otherport": {status: 303, location: "https://localhost:8443/x"},
		"/otherplan": {status: 303, location: "http://localhost/x"},
		"/mail":      {status: 303, location: "mailto:a@b.example"},
		"/rt-other":  {status: 204, redirect: "https://evil.example/x"},
		"/relative":  {status: 204, redirect: "../x"},
		"/slashes":   {status: 204, redirect: "//localhost/x"},
		"/escape":    {status: 303, location: "/echo/%zz"},
	})}
	c := New(t, h)
	do := func(method, path string) *Answer { return c.Do(httptest.NewRequest(method, path, nil)) }
	for _, s := range []struct {
		name string
		send func(*Client) *Answer
		want []string
	}{
		{"nil", func(c *Client) *Answer { return c.Follow(nil) }, []string{"uitest.Follow", "nil"}},
		{"no redirect", func(c *Client) *Answer { return c.Follow(do("GET", "/ok")) }, []string{"uitest.Follow", "no redirect", "200"}},
		{"204 without a destination", func(c *Client) *Answer { return c.Follow(do("GET", "/nothing")) }, []string{"uitest.Follow", "no redirect", "204"}},
		{"304", func(c *Client) *Answer { return c.Follow(do("GET", "/notmod")) }, []string{"uitest.Follow", "304", "no redirect a browser follows"}},
		{"300", func(c *Client) *Answer { return c.Follow(do("GET", "/multiple")) }, []string{"uitest.Follow", "300", "no redirect a browser follows"}},
		{"no Location", func(c *Client) *Answer { return c.Follow(do("GET", "/nolink")) }, []string{"uitest.Follow", "301", "no Location"}},
		{"308 of a POST", func(c *Client) *Answer { return c.Follow(do("POST", "/permanent")) }, []string{"uitest.Follow", "308", "POST", "Do"}},
		{"307 of a POST", func(c *Client) *Answer { return c.Follow(do("POST", "/temporary")) }, []string{"uitest.Follow", "307", "POST", "Do"}},
		{"another host", func(c *Client) *Answer { return c.Follow(do("GET", "/other")) }, []string{"uitest.Follow", "https://evil.example/x", "another origin"}},
		{"another port", func(c *Client) *Answer { return c.Follow(do("GET", "/otherport")) }, []string{"uitest.Follow", "localhost:8443", "another origin"}},
		{"another scheme", func(c *Client) *Answer { return c.Follow(do("GET", "/otherplan")) }, []string{"uitest.Follow", "http://localhost/x", "another origin"}},
		{"another kind of address", func(c *Client) *Answer { return c.Follow(do("GET", "/mail")) }, []string{"uitest.Follow", "mailto:", "another origin"}},
		{"runtime, another host", func(c *Client) *Answer { return c.Follow(do("POST", "/rt-other")) }, []string{"uitest.Follow", "https://evil.example/x", "another origin"}},
		{"runtime, relative", func(c *Client) *Answer { return c.Follow(do("POST", "/relative")) }, []string{"uitest.Follow", `"../x"`, "runtime refuses"}},
		{"runtime, //", func(c *Client) *Answer { return c.Follow(do("POST", "/slashes")) }, []string{"uitest.Follow", `"//localhost/x"`, "runtime refuses"}},
		{"no address", func(c *Client) *Answer { return c.Follow(do("GET", "/escape")) }, []string{"uitest.Follow", `"/echo/%zz"`, "no address"}},
		{"FollowFrom, nil answer", func(c *Client) *Answer { return c.FollowFrom(c.Get("/signin"), nil) }, []string{"uitest.FollowFrom", "answer is nil"}},
		{"FollowFrom, nil page", func(c *Client) *Answer { return c.FollowFrom(nil, do("POST", "/rt-other")) }, []string{"uitest.FollowFrom", "page on screen is nil"}},
		{"FollowFrom, a document redirect", func(c *Client) *Answer { return c.FollowFrom(c.Get("/signin"), c.Get("/members")) }, []string{"uitest.FollowFrom", "303", "new document", "Follow"}},
		{"FollowFrom, another host", func(c *Client) *Answer { return c.FollowFrom(c.Get("/signin"), do("POST", "/rt-other")) }, []string{"uitest.FollowFrom", "another origin"}},
	} {
		t.Run(s.name, func(t *testing.T) {
			mustFail(t, func(ft testing.TB) { s.send(c.With(ft)) }, s.want...)
		})
	}
	// No refused hop was sent: no request went to a destination.
	for _, r := range h.requests {
		if r.RequestURI == "/echo" || r.RequestURI == "/x" {
			t.Errorf("a refused hop was sent: %s %s", r.Method, r.RequestURI)
		}
	}
}

// An item of a page data answer is the answer of no request of its own: a
// 307 it is given fails Follow, which says so, and without a Location as
// any redirect.
func TestFollowDerivedAnswer(t *testing.T) {
	withPageData(t)
	s := newSpy()
	c := New(t, s)
	item := c.PageData("/data", Read(data.Posts, 1)).Item(0)
	item.Status = http.StatusTemporaryRedirect
	sent := s.count()
	follow := func(ft testing.TB) { c.With(ft).Follow(item.with(ft)) }
	for _, test := range []struct{ location, want string }{
		{"", "uitest.Follow: the 307 answer has no Location"},
		{"/echo", "uitest.Follow: the 307 answer is of no request of its own (an item, a render): follow the answer it comes from"},
	} {
		item.Header = http.Header{"Location": {test.location}}
		if got := failing(t, follow); got != test.want {
			t.Errorf("Location %q: failed with %q, want %q", test.location, got, test.want)
		}
	}
	if s.count() != sent {
		t.Errorf("a refused hop was sent: %d requests after %d", s.count(), sent)
	}
}

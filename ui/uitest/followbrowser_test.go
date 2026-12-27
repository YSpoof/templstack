package uitest

import (
	"net/http"
	"testing"
)

// A browser reads a Location as its URL parser reads a reference against
// an http(s) address: a backslash before the query is a slash, any run of
// slashes where the host starts is two, the white space around it and the
// tabs inside it are dropped. So each of these names another host, as
// "//evil.example/x" does, and Follow fails the test as for that one: a
// hop sent to the client's own origin instead would tell a test of an
// open redirect that the visitor stays on the site.
func TestFollowReadsLocationAsABrowser(t *testing.T) {
	for name, location := range map[string]string{
		"a backslash after the slash":  `/\evil.example/x`,
		"two backslashes":              `\\evil.example/x`,
		"a slash after the backslash":  `\/evil.example/x`,
		"three slashes":                "///evil.example/x",
		"a tab between the slashes":    "/\t/evil.example/x",
		"white space before":           " //evil.example/x",
		"backslashes after the scheme": `https:\\evil.example/x`,
	} {
		t.Run(name, func(t *testing.T) {
			h := &spy{h: redirecting(map[string]hop{"/go": {status: http.StatusSeeOther, location: location}})}
			c := New(t, h)
			mustFail(t, func(ft testing.TB) {
				sub := c.With(ft)
				sub.Follow(sub.Get("/go"))
			}, "uitest.Follow", "evil.example", "another origin")
			if got := h.count(); got != 1 {
				t.Errorf("%d requests, want the one of /go: the hop was sent to %s", got, h.last().RequestURI)
			}
		})
	}
	// A Location whose host is empty is no address to a browser, which
	// loads nothing: the hop is not sent to the client's own origin.
	for name, location := range map[string]string{
		"three slashes alone":   "///",
		"a slash, a backslash":  `/\`,
		"a query after //":      "//?x=1",
		"user information only": "//@/x",
	} {
		t.Run(name, func(t *testing.T) {
			h := &spy{h: redirecting(map[string]hop{"/go": {status: http.StatusSeeOther, location: location}})}
			c := New(t, h)
			mustFail(t, func(ft testing.TB) {
				sub := c.With(ft)
				sub.Follow(sub.Get("/go"))
			}, "uitest.Follow", "names no host", "a browser loads nothing")
			if got := h.count(); got != 1 {
				t.Errorf("%d requests, want the one of /go: the hop was sent to %s", got, h.last().RequestURI)
			}
		})
	}
	// A backslash in a path of the client's own origin is a slash.
	h := &spy{h: redirecting(map[string]hop{"/go": {status: http.StatusSeeOther, location: `/echo\a`}})}
	c := New(t, h)
	c.Follow(c.Get("/go"))
	if got := h.last().RequestURI; got != "/echo/a" {
		t.Errorf("the hop went to %s, want /echo/a", got)
	}
}

// The runtime follows the destination of its redirect answer only in the
// form the server writes (browser/navigateRules.js destinationForm,
// render.RedirectForm): printable ASCII without a backslash. Any other is
// refused, so Follow fails the test and sends nothing.
func TestFollowRefusesWhatTheRuntimeRefuses(t *testing.T) {
	for name, destination := range map[string]string{
		"a backslash":       `/\evil.example/x`,
		"a space":           "/echo/a b",
		"a character above": "/echo/é",
	} {
		t.Run(name, func(t *testing.T) {
			h := &spy{h: redirecting(map[string]hop{"/go": {status: http.StatusNoContent, redirect: destination}})}
			c := New(t, h)
			mustFail(t, func(ft testing.TB) {
				sub := c.With(ft)
				sub.Follow(sub.Navigate("/go"))
			}, "uitest.Follow", "runtime refuses")
			if got := h.count(); got != 1 {
				t.Errorf("%d requests, want the one of /go: the hop was sent to %s", got, h.last().RequestURI)
			}
		})
	}
}

// A browser's URL parser percent-encodes, in the query of an http(s)
// address, a space, the quotes, < and > and every character outside
// ASCII, and leaves a % as written: the hop carries the query so, where a
// space as written would be no request line.
func TestFollowEncodesTheQueryAsABrowser(t *testing.T) {
	for location, want := range map[string]string{
		"/echo?q=a b":      "/echo?q=a%20b",
		"/echo?q=a%20b":    "/echo?q=a%20b",
		`/echo?q="é"<'>&r`: "/echo?q=%22%C3%A9%22%3C%27%3E&r",
	} {
		t.Run(location, func(t *testing.T) {
			h := &spy{h: redirecting(map[string]hop{"/go": {status: http.StatusSeeOther, location: location}})}
			c := New(t, h)
			c.Follow(c.Get("/go"))
			if got := h.last().RequestURI; got != want {
				t.Errorf("the hop went to %s, want %s", got, want)
			}
		})
	}
}

// The scheme of the client's own origin without // after it starts no
// absolute address to a browser: what follows is a reference against the
// request's URL. Another scheme names a host.
func TestFollowOwnSchemeWithoutSlashesIsRelative(t *testing.T) {
	for location, want := range map[string]string{
		"https:/echo/x":     "/echo/x",
		"https:echo/x":      "/dir/echo/x",
		"HTTPS:/echo/x?a=1": "/echo/x?a=1",
		`https:\echo\x`:     "/echo/x",
	} {
		t.Run(location, func(t *testing.T) {
			h := &spy{h: redirecting(map[string]hop{"/dir/go": {status: http.StatusSeeOther, location: location}})}
			c := New(t, h)
			c.Follow(c.Get("/dir/go"))
			if got := h.last().RequestURI; got != want {
				t.Errorf("the hop went to %s, want %s", got, want)
			}
		})
	}
	h := &spy{h: redirecting(map[string]hop{"/dir/go": {status: http.StatusSeeOther, location: "http:/echo/x"}})}
	c := New(t, h)
	mustFail(t, func(ft testing.TB) {
		sub := c.With(ft)
		sub.Follow(sub.Get("/dir/go"))
	}, "uitest.Follow", "another origin")
}

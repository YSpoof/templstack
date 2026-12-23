package uitest

import (
	"net/http"
	"net/url"
	"strings"
)

// Follow sends the one request a browser, or the runtime, sends next for
// the redirecting answer a, with the client's cookies, those a set
// included, and returns its answer, which may redirect again: call Follow
// again. There is no hop limit.
//
//   - A document redirect (a 301, 302 or 303 with Location, from Get or a
//     document Submit) is loaded as a document with GET, as c.Get does; so
//     is a 307 or 308 of a GET. A relative Location is resolved against the
//     request's URL, the fragment is dropped, the rest is sent as written.
//   - The runtime's redirect answer (204 with the destination, which
//     Answer.Redirect reads: from Navigate, Submit with InPlace, Call,
//     ViewNavigate and the like) is a navigation in place to its address,
//     as c.Navigate sends it.
//
// It fails the test for a nil answer, one that is no redirect, a Location
// or destination of another origin (the client reaches only its own), a
// destination the runtime refuses (not a path that starts with one /, or an
// absolute URL), and a 307 or 308 of a request that was not a GET: the
// browser repeats that request with its body, which the client does not
// keep: send it with Do.
func (c *Client) Follow(a *Answer) *Answer {
	c.t.Helper()
	to, inPlace := c.hop("uitest.Follow", a)
	if inPlace {
		return c.Navigate(to)
	}
	return c.Get(to)
}

// FollowFrom is Follow for the runtime's redirect answer as the runtime
// sends the request from the page from on screen, as c.NavigateFrom does:
// with the head digest of from. A document redirect fails the test: the
// browser loads its address as a new document, so no page stays on screen
// across it; use Follow. A nil from fails the test.
func (c *Client) FollowFrom(from, a *Answer) *Answer {
	c.t.Helper()
	if from == nil {
		c.t.Fatalf("uitest.FollowFrom: the page on screen is nil")
	}
	to, inPlace := c.hop("uitest.FollowFrom", a)
	if !inPlace {
		c.t.Fatalf("uitest.FollowFrom: the %d answer is a document redirect: the browser loads %q as a new document, so no page stays on screen: use Follow", a.Status, a.Redirect())
	}
	return c.NavigateFrom(from, to)
}

// hop returns the path and query of the request that follows a, and
// whether the runtime sends it in place; it fails the test, naming helper,
// when a is no redirect the client can follow.
func (c *Client) hop(helper string, a *Answer) (to string, inPlace bool) {
	c.t.Helper()
	if a == nil {
		c.t.Fatalf("%s: the answer is nil", helper)
	}
	switch status := a.Status; {
	case status == http.StatusNoContent && a.Header.Get("X-Templstack-Redirect") != "":
		inPlace = true
	case status == http.StatusNoContent || status < http.StatusMultipleChoices || status >= http.StatusBadRequest:
		c.t.Fatalf("%s: the answer is no redirect: status %d", helper, status)
	case status != http.StatusMovedPermanently && status != http.StatusFound && status != http.StatusSeeOther &&
		status != http.StatusTemporaryRedirect && status != http.StatusPermanentRedirect:
		c.t.Fatalf("%s: status %d is no redirect a browser follows (301, 302, 303, 307, 308)", helper, status)
	case a.Header.Get("Location") == "":
		c.t.Fatalf("%s: the %d answer has no Location", helper, status)
	case (status == http.StatusTemporaryRedirect || status == http.StatusPermanentRedirect) && a.method == "":
		c.t.Fatalf("%s: the %d answer is of no request of its own (an item, a render): follow the answer it comes from", helper, status)
	case (status == http.StatusTemporaryRedirect || status == http.StatusPermanentRedirect) && a.method != http.MethodGet:
		c.t.Fatalf("%s: the %d answer to a %s request: the browser repeats the request with its method and body, which the client does not keep: send it with Do", helper, status, a.method)
	}
	destination := a.Redirect()
	ref, err := url.Parse(destination)
	if err != nil {
		c.t.Fatalf("%s: %q is no address: %v", helper, destination, err)
	}
	if inPlace && (strings.HasPrefix(destination, "//") || !strings.HasPrefix(destination, "/") && !ref.IsAbs()) {
		c.t.Fatalf("%s: the runtime refuses the destination %q: it navigates to a path that starts with one / or an absolute http(s) URL", helper, destination)
	}
	base, _ := url.Parse(a.target)
	if base == nil {
		base = &url.URL{Path: "/"}
	}
	if ref.Host != "" && ref.Scheme == "" {
		ref.Scheme = c.origin.Scheme
	}
	next := base.ResolveReference(ref)
	if next.IsAbs() && !c.ownOrigin(next) {
		c.t.Fatalf("%s: %q is of another origin than %s: a browser loads it as a document of another site, and the client reaches only its own origin", helper, destination, c.origin.String())
	}
	to = (&url.URL{Path: next.Path, RawPath: next.RawPath, RawQuery: next.RawQuery, ForceQuery: next.ForceQuery}).RequestURI()
	if !isPath(to) {
		c.t.Fatalf("%s: %q is no address a browser sends as a request: %q", helper, destination, to)
	}
	return to, inPlace
}

// ownOrigin reports whether u is of the client's origin, a default port
// written or not.
func (c *Client) ownOrigin(u *url.URL) bool {
	return u.Scheme == c.origin.Scheme && withoutDefaultPort(u.Scheme, strings.ToLower(u.Host)) == withoutDefaultPort(c.origin.Scheme, c.origin.Host)
}

// withoutDefaultPort returns host without the port scheme's default one.
func withoutDefaultPort(scheme, host string) string {
	if scheme == "https" {
		return strings.TrimSuffix(host, ":443")
	}
	return strings.TrimSuffix(host, ":80")
}

package uitest

import (
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strings"

	"github.com/yspoof/templstack/internal/render"
)

// Follow sends the one request a browser, or the runtime, sends next for
// the redirecting answer a, with the client's cookies, those a set
// included, and returns its answer, which may redirect again: call Follow
// again. There is no hop limit.
//
//   - A document redirect (a 301, 302 or 303 with Location, from Get or a
//     document Submit) is loaded as a document with GET, as c.Get does; so
//     is a 307 or 308 of a GET. A relative Location is resolved against the
//     request's URL, the fragment is dropped, the rest is sent as written,
//     the query percent-encoded where a browser encodes it (a space, the
//     quotes, < and >, a character outside ASCII).
//     The Location is read as a browser reads it: a backslash before the
//     query is a slash, so /\host names another host, as //host does.
//   - The runtime's redirect answer (204 with the destination, which
//     Answer.Redirect reads: from Navigate, Submit with InPlace, Call,
//     ViewNavigate and the like) is a navigation in place to its address,
//     as c.Navigate sends it.
//
// It fails the test for a nil answer, one that is no redirect, a Location
// or destination of another origin (the client reaches only its own), a
// Location whose host is empty (///, //?x), which a browser does not load, a
// destination the runtime refuses (not a path that starts with one /, or an
// absolute URL, in printable ASCII without a backslash), and a 307 or 308
// of a request that was not a GET: the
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
	if form, _ := render.RedirectForm(destination); inPlace && form == render.Refused {
		c.t.Fatalf("%s: the runtime refuses the destination %q: it navigates to a path that starts with one / or an absolute http(s) URL, in printable ASCII without a backslash", helper, destination)
	}
	reference := destination
	if !inPlace {
		reference = browserReference(destination, c.origin.Scheme)
	}
	ref, err := url.Parse(reference)
	if err != nil {
		c.t.Fatalf("%s: %q is no address: %v", helper, destination, err)
	}
	if strings.HasPrefix(reference[len(schemeForm.FindString(reference)):], "//") && ref.Hostname() == "" {
		c.t.Fatalf("%s: the Location %q names no host: a browser loads nothing", helper, destination)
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
	to = (&url.URL{Path: next.Path, RawPath: next.RawPath, RawQuery: browserQuery(next.RawQuery), ForceQuery: next.ForceQuery}).RequestURI()
	if !isPath(to) {
		c.t.Fatalf("%s: %q is no address a browser sends as a request: %q", helper, destination, to)
	}
	return to, inPlace
}

// schemeForm matches the scheme of an http(s) address, in any case.
var schemeForm = regexp.MustCompile(`^(?i:https?):`)

// browserReference returns location, the Location of a document redirect,
// as a browser's URL parser reads a reference against an http(s) address
// before it resolves it: without the white space and control characters
// around it and the tabs and line breaks inside it, each backslash before
// the query a slash, and a run of slashes where the host starts two. So
// /\host, \\host and ///host name another host, as //host does. The scheme
// own, that of the address it is resolved against, without // after it
// starts no absolute address: what follows it is the reference.
func browserReference(location, own string) string {
	location = strings.TrimFunc(location, func(r rune) bool { return r <= ' ' })
	location = strings.NewReplacer("\t", "", "\n", "", "\r", "").Replace(location)
	end := strings.IndexAny(location, "?#")
	if end < 0 {
		end = len(location)
	}
	location = strings.ReplaceAll(location[:end], `\`, "/") + location[end:]
	scheme := schemeForm.FindString(location)
	switch rest := location[len(scheme):]; {
	case strings.HasPrefix(rest, "//"):
		return scheme + "//" + strings.TrimLeft(rest, "/")
	case strings.EqualFold(scheme, own+":"):
		return rest
	}
	return location
}

// browserQuery returns query as a browser's URL parser writes the query of
// an http(s) address: a space, the quotes, < and > and every byte outside
// ASCII percent-encoded, a % as written.
func browserQuery(query string) string {
	var b strings.Builder
	for i := range len(query) {
		if c := query[i]; c <= ' ' || c >= 0x7f || strings.IndexByte(`"'<>`, c) >= 0 {
			fmt.Fprintf(&b, "%%%02X", c)
		} else {
			b.WriteByte(c)
		}
	}
	return b.String()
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

package uitest

import (
	"net"
	"net/http"
	"net/url"
	"strings"

	"github.com/yspoof/templstack/ui/internal/link"
)

// From returns a client whose helpers send their requests as a page of
// origin would make them in a browser, to forge a request from another
// site: origin is the scheme and host a browser sends in Origin, such as
// "https://evil.example", or "null" for an opaque origin (a sandboxed
// frame, a data: URL). Each request carries Origin: origin where a browser
// sends Origin (a POST, a fetch of a page from another origin; not a
// document load) and the Sec-Fetch-Site a browser computes for origin and
// the client's: same-origin for the client's own origin, same-site for its
// host on another port, cross-site for any other host or scheme, and for
// null. A client of NewPlain on a host outside the local machine sends no
// Sec-Fetch-Site, as a browser on a plain HTTP page, so Origin alone tells.
// Every other header is the one a request from the client's own page
// carries. Do is not changed.
//
// The client shares the cookie jar with c: a forged request carries the
// visitor's cookies, which is the attack. Its Header and the lists of
// Showing and ShowingResources are copies of c's. A
// browser does less: it sends no SameSite=Lax or Strict cookie with a
// cross-site POST, which the jar does not model, and sends the runtime's
// X-Templstack-Request to another origin only after a CORS preflight, which
// the framework never grants. So a refusal a test sees here comes from the
// endpoint's check of Origin and Sec-Fetch-Site alone, not from a missing
// cookie or header; Submit without InPlace sends what a browser sends for a
// form of another site posted to the endpoint, but for those cookies.
//
// An origin a browser never sends (with a path, a default port, upper
// case) fails the test, and so does a host under .localhost of which the
// client's is a subdomain, the reverse, or a sibling under one name:
// whether it is the same site depends on the browser's list of public
// suffixes.
func (c *Client) From(origin string) *Client {
	c.t.Helper()
	site := "cross-site"
	if origin != "null" {
		u, err := url.Parse(origin)
		if err != nil || u.Scheme != "http" && u.Scheme != "https" || u.Host == "" || origin != u.Scheme+"://"+u.Host || origin != strings.ToLower(origin) {
			c.t.Fatalf("uitest.From: %q is no origin a browser sends: scheme http or https and a host, in lower case, nothing after", origin)
		}
		if port := u.Port(); u.Scheme == "https" && port == "443" || u.Scheme == "http" && port == "80" {
			c.t.Fatalf("uitest.From: %q: a browser sends no port for the scheme's default one", origin)
		}
		site = c.siteOf(u)
	}
	from := c.copied()
	from.from, from.site = origin, site
	return from
}

// siteOf returns the Sec-Fetch-Site a browser sends from a page of u to the
// client's origin, and fails the test when it depends on the browser's
// list of public suffixes: the client's hosts that send it (localhost, a
// name under .localhost, a loopback address) are in no such list, so a
// host is its own site, but two names under one name under .localhost, a
// subdomain of the other or its sibling, may be counted as the same site.
// Another scheme is another site, whatever the names.
func (c *Client) siteOf(u *url.URL) string {
	c.t.Helper()
	own, other := c.origin.Hostname(), u.Hostname()
	switch {
	case u.Scheme == c.origin.Scheme && u.Host == c.origin.Host:
		return "same-origin"
	case u.Scheme == c.origin.Scheme && other == own:
		return "same-site"
	case u.Scheme == c.origin.Scheme && !c.plain() && net.ParseIP(own) == nil && lastTwo(own) != "" && lastTwo(own) == lastTwo(other):
		c.t.Fatalf("uitest.From: whether %s is of the site of %s depends on the browser's list of public suffixes: give another host", other, own)
	}
	return "cross-site"
}

// lastTwo returns the last two labels of the host name host, "" for a name
// of one label.
func lastTwo(host string) string {
	labels := strings.Split(host, ".")
	if len(labels) < 2 {
		return ""
	}
	return strings.Join(labels[len(labels)-2:], ".")
}

// requestHeaders returns the headers a browser adds to a request of kind
// from the client's page, or from the page of From: its Origin where a
// browser sends one, its Sec-Fetch-Site where the client sends one.
func (c *Client) requestHeaders(kind link.RequestKind) http.Header {
	h := link.RequestHeaders(kind, c.origin.String())
	if c.from == "" {
		return h
	}
	if h.Get("Sec-Fetch-Site") != "" {
		h.Set("Sec-Fetch-Site", c.site)
	}
	// A fetch of a page from another origin is a CORS request: it sends
	// Origin, as a POST does.
	if h.Get("Origin") != "" || kind == link.Navigation && c.site != "same-origin" {
		h.Set("Origin", c.from)
	}
	return h
}

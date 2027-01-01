package uitest

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"runtime/debug"
	"slices"
	"strings"
	"testing"

	"github.com/yspoof/templstack/ui/internal/link"
)

// Client is one visitor of one handler: it serves each request to the
// handler in the test's process, as an HTTPS request to localhost, which
// development mode serves too, in the shape a server hands it over: the
// request line in origin form, the host in Host. It does not follow
// redirects. It keeps the
// cookies its answers set, the Secure and __Host- ones included, and sends
// them with its later requests; two clients share no cookie. Its requests
// carry TLS, so a handler behind ui.PlainHTTP gives it the cookies of the
// secure form outside development mode, as one behind ui.Hosts does. A
// client of NewPlain is a browser on a plain HTTP page instead.
//
// A client reaches only what its handler serves: with the generated
// Handler of one route tree, a name of another tree is answered as that
// handler answers it. A test of two trees makes two clients.
//
// A client starts no goroutine of its own, so it works inside a
// testing/synctest bubble: goroutines the handler starts, such as a
// stream's function, run in the bubble.
//
// A client and the clients With makes of it share one cookie jar, which is
// safe for concurrent use, so parallel subtests may send requests at once.
// Header must not be changed once subtests that run in parallel were
// started: set it before, or change the Header of a subtest's own client.
type Client struct {
	// Header is sent with every request, under the helpers' own headers:
	// a header a helper sets, or one of the request given to Do, replaces
	// the client's.
	Header http.Header

	t   testing.TB
	h   http.Handler
	jar *cookiejar.Jar
	// origin is where the requests go and come from: https://localhost,
	// or http://host for NewPlain.
	origin url.URL
	// showing are the placements of Showing.
	showing []Placement
	// showingResources are the sets of ShowingResources.
	showingResources []ResourceSet
	// from is the origin of the page of From the requests come from, ""
	// for the client's own; site the Sec-Fetch-Site they carry then.
	from, site string
	// stand is the stand-in for the tree's middleware chains of
	// PastGuards, nil for the real ones; use what the clients of that
	// call share.
	stand func(http.Handler) http.Handler
	use   *standUse
}

// New returns a client of h that reports to t.
func New(t testing.TB, h http.Handler) *Client {
	t.Helper()
	return newClient(t, "uitest.New", h, url.URL{Scheme: "https", Host: "localhost"})
}

// NewPlain returns a client of h that reports to t, as New does, but on the
// plain HTTP page http://host, as a browser: host is what the address bar
// holds after http://, a host name or an address with an optional port,
// written as an entry of ui.Hosts, but without :80, which a browser does
// not send.
//
// Its requests carry no TLS, Host: host, and Origin: http://host where New's
// carry Origin. On a host outside the local machine, a browser on a plain
// page sends no Sec-Fetch-* header, so the framework's cross-origin check
// compares Origin with Host; the jar keeps no cookie with Secure or a
// __Host- or __Secure- name, so behind ui.PlainHTTP it keeps the
// framework's cookies, behind ui.Hosts, outside development mode, none, and
// a sign-in does not last; Cookie, SetCookie and Answer.Flash use the plain
// names.
//
// A browser treats localhost, a name under .localhost and a loopback address
// as a secure context although there is no TLS, so for such a host, as
// "127.0.0.1:47600" of a local tool, the client sends the Sec-Fetch-*
// headers of New's requests and its jar keeps the secure cookies, and
// Cookie, SetCookie and Answer.Flash work behind both ui.Hosts and
// ui.PlainHTTP: Cookie reads whichever form the jar holds, and SetCookie
// plants both forms.
//
// Development mode serves only an IP address, localhost, a name ending in
// .localhost or one of TEMPLSTACK_DEV_HOSTS: another name is answered 403.
func NewPlain(t testing.TB, h http.Handler, host string) *Client {
	t.Helper()
	if reason := link.BadHost(host); reason != "" {
		t.Fatalf("uitest.NewPlain: host %q: %s", host, reason)
	}
	if strings.HasSuffix(host, ":80") {
		t.Fatalf("uitest.NewPlain: host %q: a browser sends no port for http's default one: write %q", host, strings.TrimSuffix(host, ":80"))
	}
	return newClient(t, "uitest.NewPlain", h, url.URL{Scheme: "http", Host: strings.ToLower(host)})
}

// newClient returns a client of h on origin that reports to t; caller
// names the function in a failure.
func newClient(t testing.TB, caller string, h http.Handler, origin url.URL) *Client {
	t.Helper()
	if h == nil {
		t.Fatalf("%s: the handler is nil", caller)
	}
	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatalf("%s: %v", caller, err)
	}
	return &Client{Header: http.Header{}, t: t, h: h, jar: jar, origin: origin}
}

// With returns a client that reports to t, for a subtest or a parallel
// test: it is c but for t. It shares the handler, the origin, the page of
// From, the stand-in of PastGuards and the cookies of c, and starts with
// copies of its Header and of its lists of Showing and ShowingResources,
// which only read c's, so subtests may call With at once. Its answers
// report to t too, so a subtest never fails its parent from its own
// goroutine.
func (c *Client) With(t testing.TB) *Client {
	t.Helper()
	with := c.copied()
	with.t = t
	return with
}

// copied returns a copy of c whose Header and lists of Showing and
// ShowingResources are its own: a change of one client's changes nothing
// of the other's.
func (c *Client) copied() *Client {
	d := *c
	if d.Header = c.Header.Clone(); d.Header == nil {
		d.Header = http.Header{}
	}
	d.showing, d.showingResources = slices.Clone(c.showing), slices.Clone(c.showingResources)
	return &d
}

// Get loads the page at path, a path with an optional query, as a browser
// loads a document: a page that redirects answers with a 3xx and Location.
// It sends Accept: text/html, which a browser names, unless the client's
// Header holds an Accept: a path that names nothing gets the error page.
// Pass a typed link as string(link).
func (c *Client) Get(path string) *Answer {
	c.t.Helper()
	c.checkPath("uitest.Get", path)
	return c.send(http.MethodGet, path, link.DocumentLoad, "", nil)
}

// Navigate requests the page at path as the runtime's navigation in place
// fetches it: a page that redirects answers 204 with the destination,
// which Answer.Redirect reads. It names no page on screen, so the page
// always comes back whole; NavigateFrom is the runtime's request from a
// page on screen, which may answer that the address loads as a document.
func (c *Client) Navigate(path string) *Answer {
	c.t.Helper()
	c.checkPath("uitest.Navigate", path)
	return c.send(http.MethodGet, path, link.Navigation, "", nil)
}

// NavigateFrom is Navigate as the runtime sends it from the page from on
// screen: the same request plus the head digest of from in
// X-Templstack-Head, read from its body as the runtime reads it (none when
// from carries none, a csr=false page). A page of another head answers the
// short answer, which Answer.LoadsDocument reads: the runtime then loads
// the address as a document, as c.Get(path) does. A nil from fails the
// test.
func (c *Client) NavigateFrom(from *Answer, path string) *Answer {
	c.t.Helper()
	c.checkPath("uitest.NavigateFrom", path)
	if from == nil {
		c.t.Fatalf("uitest.NavigateFrom: the page on screen is nil")
	}
	r := c.request(http.MethodGet, path, link.Navigation, "", nil)
	setHead(r, shownOf(from.Body))
	return c.serve(r)
}

// Do sends r with its method, path, query, headers and body, made a
// request to the client's origin (an HTTPS request to localhost for New),
// for what no other helper sends: a refused or a forged request, a header
// of the framework, such as the visitor's tag of a page, X-Templstack-Visitor,
// which no helper sends but ViewNavigate (docs/visitorcheck.md). The client's Header goes under r's headers; the
// cookies of the client are added unless r has a Cookie header, and the
// cookies of the answer are kept. No other header is added, no Accept
// either: a request without one gets the plain error answer, as a
// program's does. As the host is
// replaced, the refusal of another host in development mode cannot be
// reached through Do of a client of New.
func (c *Client) Do(r *http.Request) *Answer {
	c.t.Helper()
	if r == nil || r.URL == nil {
		c.t.Fatalf("uitest.Do: the request is nil")
	}
	method := r.Method
	if method == "" {
		method = http.MethodGet
	}
	out := c.newRequest(r.Context(), method, r.URL.RequestURI(), r.Body)
	if r.Body != nil {
		out.ContentLength = r.ContentLength
	}
	addHeader(out.Header, c.Header)
	addHeader(out.Header, r.Header)
	if r.Header.Values("Cookie") == nil {
		c.addCookies(out)
	}
	return c.serve(out)
}

// Cookie returns the value of the client's cookie name as ui.Cookie reads
// it, "" when there is none, in the form of the client's requests: the
// secure one outside development mode for New, the plain one for NewPlain
// on a host that is not local. A NewPlain client of a local host reads
// whichever form it holds. name has no prefix in any mode; the session's and
// the flash's may be read too.
func (c *Client) Cookie(name string) string {
	c.t.Helper()
	for _, plain := range c.forms() {
		wire, err := link.CookieName(name, plain)
		if err != nil {
			c.t.Fatalf("uitest.Cookie: %v", err)
		}
		for _, cookie := range c.jar.Cookies(c.pageURL("/")) {
			if cookie.Name == wire {
				value, _ := link.DecodeCookie(cookie.Name, cookie.Value)
				return value
			}
		}
	}
	return ""
}

// SetCookie stores the cookie name with value in the client until its end,
// as ui.SetCookie writes it in the form Cookie reads. name has no prefix in
// any mode; the session's may be planted too. A NewPlain client of a local
// host plants both forms, so the handler finds the one it reads, behind
// ui.Hosts or ui.PlainHTTP; the form the handler sets next replaces the
// other.
func (c *Client) SetCookie(name, value string) {
	c.t.Helper()
	for _, plain := range c.forms() {
		cookie, err := link.TestCookie(name, value, plain)
		if err != nil {
			c.t.Fatalf("uitest.SetCookie: %v", err)
		}
		c.jar.SetCookies(c.pageURL("/"), []*http.Cookie{cookie})
	}
}

// plain reports whether the client is on a plain HTTP page outside the
// local machine (NewPlain, a host that is not local): its names are plain.
func (c *Client) plain() bool { return c.origin.Scheme == "http" && !c.local() }

// local reports whether the client is on a plain HTTP page on the local
// machine, which a browser treats as a secure context: the framework gives
// its requests the names of either form, by the handler.
func (c *Client) local() bool {
	return c.origin.Scheme == "http" && link.LocalHost(c.origin.Host)
}

// forms returns the forms of a cookie name the client reads and plants, as
// the plain argument of link.CookieName and link.TestCookie, in the order
// they are read.
func (c *Client) forms() []bool {
	if c.local() {
		return []bool{false, true}
	}
	return []bool{c.plain()}
}

// checkPath fails the test, naming helper, when path is no path of the
// client's host.
func (c *Client) checkPath(helper, path string) {
	c.t.Helper()
	if !isPath(path) {
		c.t.Fatalf("%s: %q is not a path that starts with one /, percent-encoded as a browser sends it", helper, path)
	}
}

// isPath reports whether path is a path of the client's host, with an
// optional query, as a browser sends it: a request can be made of it.
func isPath(path string) bool {
	u, err := url.ParseRequestURI(path)
	return err == nil && strings.HasPrefix(path, "/") && !strings.HasPrefix(path, "//") && u.RequestURI() == path
}

// send serves a request of kind for target with body, of contentType when
// it is not "".
func (c *Client) send(method, target string, kind link.RequestKind, contentType string, body []byte) *Answer {
	c.t.Helper()
	return c.serve(c.request(method, target, kind, contentType, body))
}

// request returns the request send serves.
func (c *Client) request(method, target string, kind link.RequestKind, contentType string, body []byte) *http.Request {
	var reader io.Reader
	if body != nil {
		reader = bytes.NewReader(body)
	}
	r := c.newRequest(context.Background(), method, target, reader)
	addHeader(r.Header, c.Header)
	own := c.requestHeaders(kind)
	if kind == link.DocumentLoad && c.Header.Values("Accept") != nil {
		own.Del("Accept") // the test's own, as a browser's of its choice
	}
	addHeader(r.Header, own)
	if contentType != "" {
		r.Header.Set("Content-Type", contentType)
	}
	c.addCookies(r)
	return r
}

// newRequest returns a request for target, a path with an optional query,
// as a server hands it to its handler: target in origin form as the
// request line and the URL, the client's host in Host, TLS for New; past
// the guards, with the stand-in in its context.
func (c *Client) newRequest(ctx context.Context, method, target string, body io.Reader) *http.Request {
	if c.stand != nil {
		ctx = c.withStand(ctx)
	}
	r := httptest.NewRequestWithContext(ctx, method, c.origin.String()+target, body)
	r.RequestURI, r.URL.Scheme, r.URL.Host = target, "", ""
	return r
}

// addHeader sets every header of from in to, replacing its values.
func addHeader(to, from http.Header) {
	for key, values := range from {
		to[key] = append([]string(nil), values...)
	}
}

// addCookies adds the client's cookies for the URL of r to r.
func (c *Client) addCookies(r *http.Request) {
	for _, cookie := range c.jar.Cookies(c.pageURL(r.URL.Path)) {
		r.AddCookie(cookie)
	}
}

// pageURL returns the URL of path on the client's origin, which the jar
// matches cookies against: https for a local host, whose page a browser
// sends Secure cookies to.
func (c *Client) pageURL(path string) *url.URL {
	u := c.origin
	if c.local() {
		u.Scheme = "https"
	}
	u.Path = path
	return &u
}

// kept returns the cookies of an answer the jar stores: every one, but for
// a client on a plain HTTP page outside the local machine none with Secure or a __Host- or __Secure-
// name, which a browser takes from a secure page only.
func (c *Client) kept(cookies []*http.Cookie) []*http.Cookie {
	if !c.plain() {
		return cookies
	}
	return slices.DeleteFunc(cookies, func(k *http.Cookie) bool {
		name := strings.ToLower(k.Name)
		return k.Secure || strings.HasPrefix(name, "__host-") || strings.HasPrefix(name, "__secure-")
	})
}

// serve serves r to the handler, keeps the cookies of the answer and
// returns it. A panic of the handler fails the test with its value and the
// stack; http.ErrAbortHandler, which net/http lets pass, is raised again.
func (c *Client) serve(r *http.Request) *Answer {
	c.t.Helper()
	rec := httptest.NewRecorder()
	return c.serveTo(rec, rec, r)
}

// serveTo is serve through rw, which writes to rec.
func (c *Client) serveTo(rec *httptest.ResponseRecorder, rw http.ResponseWriter, r *http.Request) *Answer {
	c.t.Helper()
	target := r.URL.RequestURI() // the handler may change r
	func() {
		defer func() {
			v := recover()
			if v == nil {
				return
			}
			if v == http.ErrAbortHandler {
				panic(v)
			}
			c.t.Helper()
			c.t.Fatalf("uitest: the handler panicked on %s %s: %v\n%s", r.Method, r.URL.RequestURI(), v, debug.Stack())
		}()
		c.h.ServeHTTP(rw, r)
	}()
	result := rec.Result()
	kept := c.kept(result.Cookies())
	if c.local() {
		kept = append(kept, otherForms(kept)...)
	}
	c.jar.SetCookies(c.pageURL(r.URL.Path), kept)
	c.noteAnswer(r, result.StatusCode)
	return &Answer{Status: result.StatusCode, Header: result.Header, Body: rec.Body.String(), t: c.t, method: r.Method, target: target, plain: c.plain(), local: c.local()}
}

// otherForms returns, for each cookie, the deletion of the same cookie in
// the other form, __Host- or not: the handler writes one form, so the one
// SetCookie planted in the other is stale.
func otherForms(cookies []*http.Cookie) []*http.Cookie {
	var gone []*http.Cookie
	for _, k := range cookies {
		name, secure := strings.CutPrefix(k.Name, "__Host-")
		if !secure {
			name = "__Host-" + k.Name
		}
		gone = append(gone, &http.Cookie{Name: name, Path: "/", MaxAge: -1})
	}
	return gone
}

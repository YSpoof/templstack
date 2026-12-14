package uitest

import (
	"bytes"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"runtime/debug"
	"strings"
	"testing"

	"github.com/yspoof/templstack/ui/internal/link"
)

// origin is where a client's requests go and come from.
const origin = "https://localhost"

// home is the URL of origin's root, where Cookie and SetCookie read and
// write.
var home = &url.URL{Scheme: "https", Host: "localhost", Path: "/"}

// Client is one visitor of one handler: it serves each request to the
// handler in the test's process, as an HTTPS request to localhost, which
// development mode serves too, and does not follow redirects. It keeps the
// cookies its answers set, the Secure and __Host- ones included, and sends
// them with its later requests; two clients share no cookie.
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
}

// New returns a client of h that reports to t.
func New(t testing.TB, h http.Handler) *Client {
	t.Helper()
	if h == nil {
		t.Fatalf("uitest.New: the handler is nil")
	}
	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatalf("uitest.New: %v", err)
	}
	return &Client{Header: http.Header{}, t: t, h: h, jar: jar}
}

// With returns a client that reports to t, for a subtest or a parallel
// test: it shares the handler and the cookies of c and starts with a copy
// of its Header, which only reads c's, so subtests may call With at once.
// Its answers report to t too, so a subtest never fails its parent from
// its own goroutine.
func (c *Client) With(t testing.TB) *Client {
	t.Helper()
	header := c.Header.Clone()
	if header == nil {
		header = http.Header{}
	}
	return &Client{Header: header, t: t, h: c.h, jar: c.jar}
}

// Get loads the page at path, a path with an optional query, as a browser
// loads a document: a page that redirects answers with a 3xx and Location.
// Pass a typed link as string(link).
func (c *Client) Get(path string) *Answer {
	c.t.Helper()
	c.checkPath("uitest.Get", path)
	return c.send(http.MethodGet, path, link.DocumentLoad, "", nil)
}

// Navigate requests the page at path as the runtime's navigation in place
// fetches it: a page that redirects answers 204 with the destination,
// which Answer.Redirect reads.
func (c *Client) Navigate(path string) *Answer {
	c.t.Helper()
	c.checkPath("uitest.Navigate", path)
	return c.send(http.MethodGet, path, link.Navigation, "", nil)
}

// Do sends r with its method, path, query, headers and body, made an HTTPS
// request to localhost, for what no other helper sends: a refused or a
// forged request, a header of the framework. The client's Header goes
// under r's headers; the cookies of the client are added unless r has a
// Cookie header, and the cookies of the answer are kept. No other header
// is added. As the host is replaced, the refusal of another host in
// development mode cannot be reached through Do.
func (c *Client) Do(r *http.Request) *Answer {
	c.t.Helper()
	if r == nil || r.URL == nil {
		c.t.Fatalf("uitest.Do: the request is nil")
	}
	method := r.Method
	if method == "" {
		method = http.MethodGet
	}
	out := httptest.NewRequestWithContext(r.Context(), method, origin+r.URL.RequestURI(), r.Body)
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
// it, "" when there is none. name has no prefix in either mode; the
// session's and the flash's may be read too.
func (c *Client) Cookie(name string) string {
	c.t.Helper()
	wire, err := link.CookieName(name)
	if err != nil {
		c.t.Fatalf("uitest.Cookie: %v", err)
	}
	for _, cookie := range c.jar.Cookies(home) {
		if cookie.Name == wire {
			value, _ := link.DecodeCookie(cookie.Value)
			return value
		}
	}
	return ""
}

// SetCookie stores the cookie name with value in the client as ui.SetCookie
// writes it, for the mode the test runs in, until the client's end. name
// has no prefix in either mode; the session's may be planted too.
func (c *Client) SetCookie(name, value string) {
	c.t.Helper()
	cookie, err := link.TestCookie(name, value)
	if err != nil {
		c.t.Fatalf("uitest.SetCookie: %v", err)
	}
	c.jar.SetCookies(home, []*http.Cookie{cookie})
}

// checkPath fails the test, naming helper, when path is no path of the
// client's host.
func (c *Client) checkPath(helper, path string) {
	c.t.Helper()
	u, err := url.ParseRequestURI(path)
	if err != nil || !strings.HasPrefix(path, "/") || strings.HasPrefix(path, "//") || u.RequestURI() != path {
		c.t.Fatalf("%s: %q is not a path that starts with one /, percent-encoded as a browser sends it", helper, path)
	}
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
	r := httptest.NewRequest(method, origin+target, reader)
	addHeader(r.Header, c.Header)
	addHeader(r.Header, link.RequestHeaders(kind, origin))
	if contentType != "" {
		r.Header.Set("Content-Type", contentType)
	}
	c.addCookies(r)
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
	for _, cookie := range c.jar.Cookies(cookieURL(r)) {
		r.AddCookie(cookie)
	}
}

// cookieURL returns the URL of r on origin, which the jar matches cookies'
// paths against.
func cookieURL(r *http.Request) *url.URL {
	return &url.URL{Scheme: home.Scheme, Host: home.Host, Path: r.URL.Path}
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
	c.jar.SetCookies(cookieURL(r), result.Cookies())
	return &Answer{Status: result.StatusCode, Header: result.Header, Body: rec.Body.String(), t: c.t}
}

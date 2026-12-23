package ui

import (
	"bufio"
	"maps"
	"net/http"
	"net/http/httptest"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/ui/internal/link"
)

// acceptLines are Accept headers, as the lines a request carries (none for
// a request without the header), and whether each asks for an HTML page:
// none does without the header, as Go's http.Client and other programs
// send it.
var acceptLines = []struct {
	lines []string
	page  bool
}{
	{nil, false},
	{[]string{"text/html"}, true},
	{[]string{"TEXT/HTML"}, true},
	{[]string{" text/html "}, true},
	{[]string{"application/xhtml+xml"}, true},
	{[]string{"text/html, */*;q=0.8"}, true},
	{[]string{"text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8"}, true},
	{[]string{"text/html;level=1;q=0.5"}, true},
	{[]string{"text/html;q=0.001"}, true},
	{[]string{"text/html;q=1.000"}, true},
	{[]string{"text/html;q=1."}, true},
	{[]string{"application/json", "text/html"}, true},
	{[]string{"text/html;q=0, application/xhtml+xml"}, true},
	{[]string{"text/html;q=0"}, false},
	// The comma split does not read quoted strings: the range ends inside
	// the quotes, before q=0, and names text/html. One function decides
	// every answer, so a guarded name and an unknown one still answer alike.
	{[]string{`text/html;foo="a,b";q=0`}, true},
	{[]string{"text/html ; Q=0.000"}, false},
	{[]string{"text/html;q=abc"}, false},
	{[]string{"text/html;q=2"}, false},
	{[]string{"text/html;q=1.001"}, false},
	{[]string{"text/html;q=0.0001"}, false},
	{[]string{"text/html;q=-1"}, false},
	{[]string{"text/htmlx"}, false},
	{[]string{"text/html/x"}, false},
	{[]string{"*/*"}, false},
	{[]string{"text/*"}, false},
	{[]string{"application/json"}, false},
	{[]string{"image/avif,image/webp,*/*"}, false},
	{[]string{""}, false},
	{[]string{",;,=,"}, false},
	{[]string{"application/json", "*/*"}, false},
}

// acceptsHTML reads the Accept lines as acceptLines gives them.
func TestAcceptsHTML(t *testing.T) {
	for _, c := range acceptLines {
		h := http.Header{}
		for _, l := range c.lines {
			h.Add("Accept", l)
		}
		if got := acceptsHTML(h); got != c.page {
			t.Errorf("Accept %q: %v, want %v", c.lines, got, c.page)
		}
	}
	long := http.Header{"Accept": {strings.Repeat("application/json;a=b;c=d, ", 10000) + "text/html"}}
	if !acceptsHTML(long) {
		t.Error("text/html after 10000 ranges: no page")
	}
}

// acceptTree serves the directory admin below the root of errorPageTree:
// behind admin's chain (errGuard), the page /admin/x, whose render fails
// with X-Fail's status or ends in NoPage (X-Fail: nopage), the handler
// /admin/h, the handler /admin/v/{id}, whose value that is no int answers
// as a path that names nothing, as generated code does, and every other
// path below /admin, which names no page.
func acceptTree(t *testing.T) http.Handler {
	withRouteView(t, viewIndex)
	withPageData(t)
	pages := errPages("admin", "root")
	admin := &link.Middleware{Package: "example.com/errpage/admin", Own: []func(http.Handler) http.Handler{errGuard("admin")}, ErrorPages: pages}
	page := func(r *http.Request) templ.Component {
		c := text("<p>page</p>")
		if r.Header.Get("X-Fail") == "nopage" {
			return noPage // as generated code returns it, unwrapped
		}
		if s := r.Header.Get("X-Fail"); s != "" {
			status, _ := strconv.Atoi(s)
			c = Fail(status)
		}
		return Wrap(errRootLayout, Wrap(errLayout("admin"), c))
	}
	mux := http.NewServeMux()
	mux.Handle("GET /admin/x", behind(admin, servePage(page, pages)))
	mux.Handle("/admin/h", behind(admin, http.HandlerFunc(func(rw http.ResponseWriter, _ *http.Request) {
		_, _ = rw.Write([]byte("handler"))
	})))
	mux.Handle("/admin/v/{id}", behind(admin, http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		if _, err := strconv.Atoi(r.PathValue("id")); err != nil {
			routeNotFound(pages).ServeHTTP(rw, r)
			return
		}
		_, _ = rw.Write([]byte("value"))
	})))
	mux.Handle("/admin/", behind(admin, routeNotFound(pages)))
	return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		rw, r = install(rw, r)
		if r.Header.Get("X-Vary") != "" {
			rw.Header().Add("Vary", "Cookie") // as a session middleware around the tree
		}
		mux.ServeHTTP(rw, r)
	})
}

// acceptSend sends method to target in h with the Accept lines and the
// headers of pairs, and returns what a client sees of the answer: its
// status, body, the token of a render read TOKEN, and every header but
// Date.
func acceptSend(h http.Handler, method, target string, lines []string, pairs ...string) (int, string, http.Header) {
	r := httptest.NewRequest(method, target, nil)
	for _, l := range lines {
		r.Header.Add("Accept", l)
	}
	errHeaders(pairs...)(r)
	rw := httptest.NewRecorder()
	h.ServeHTTP(rw, r)
	header := rw.Result().Header.Clone()
	header.Del("Date")
	return rw.Code, renderToken.ReplaceAllString(rw.Body.String(), "TOKEN"), header
}

// Security: the error answer of a GET or HEAD that is no page data request
// follows Accept, alike for a name a guard hides and one nothing declares:
// for each Accept of acceptLines, a page, a handler and a page whose render
// fails with 404, each refused by its guard's ErrorPage(404), answer as a
// path that names no page: status, body and every header but Date. The
// answer is the error page where Accept asks for HTML, the plain no-store
// 404 elsewhere, both with Vary: Accept: a request without Accept gets the
// plain answer, as a program sends it. A handler's value
// that does not decode and a page that ends in NoPage answer as the path
// too. A page that fails with 500 follows Accept too. The runtime's
// navigation in place has no exception: it gets the page because it sends
// Accept: text/html.
func TestErrorAnswerFollowsAccept(t *testing.T) {
	h := acceptTree(t)
	for _, k := range []struct {
		name, method string
		nav          []string
	}{
		{"GET", http.MethodGet, nil},
		{"HEAD", http.MethodHead, nil},
		{"navigation in place", http.MethodGet, []string{navigateHeader, "1"}},
	} {
		method := k.method
		for _, c := range acceptLines {
			what := k.name + " Accept " + strconv.Quote(strings.Join(c.lines, "\n"))
			status, body, header := acceptSend(h, method, "/admin/nothing", c.lines, k.nav...)
			if status != http.StatusNotFound || !slices.Contains(header.Values("Vary"), "Accept") {
				t.Errorf("%s, a path that names no page: %d %v", what, status, header)
			}
			isPage := header.Get("Content-Type") == "text/html; charset=utf-8"
			if method == http.MethodGet && isPage != strings.Contains(body, "admin error 404") {
				t.Errorf("%s: %v %q", what, header, body)
			}
			if isPage != c.page || !isPage && header.Get("Cache-Control") != "no-store" {
				t.Errorf("%s: page %v, want %v: %v", what, isPage, c.page, header)
			}
			for kind, ask := range map[string][]string{
				"a page its guard refuses":    {"/admin/x", "X-Refuse", "admin"},
				"a handler its guard refuses": {"/admin/h", "X-Refuse", "admin"},
				"a page that fails with 404":  {"/admin/x", "X-Fail", "404"},
			} {
				s, b, hd := acceptSend(h, method, ask[0], c.lines, append(slices.Clone(k.nav), ask[1:]...)...)
				if s != status || b != body || !maps.EqualFunc(hd, header, slices.Equal) {
					t.Errorf("%s, %s: %d %q %v\na path that names no page: %d %q %v", what, kind, s, b, hd, status, body, header)
				}
			}
			s, b, hd := acceptSend(h, method, "/admin/x", c.lines, append(slices.Clone(k.nav), "X-Fail", "500")...)
			if s != http.StatusInternalServerError || (hd.Get("Content-Type") == "text/html; charset=utf-8") != c.page || !c.page && hd.Get("Cache-Control") != "no-store" || !slices.Contains(hd.Values("Vary"), "Accept") {
				t.Errorf("%s, a page that fails with 500: %d %q %v", what, s, b, hd)
			}
		}
	}
	// An empty Accept line, as net/http reads "Accept:" from the wire, is
	// one line with no range: the plain answer, as without the header.
	r, err := http.ReadRequest(bufio.NewReader(strings.NewReader("GET /admin/nothing HTTP/1.1\r\nHost: example.com\r\nAccept:\r\n\r\n")))
	if err != nil || !slices.Equal(r.Header.Values("Accept"), []string{""}) {
		t.Fatalf("Accept: read as %q, %v", r.Header.Values("Accept"), err)
	}
	empty := httptest.NewRecorder()
	h.ServeHTTP(empty, r)
	if _, _, none := acceptSend(h, http.MethodGet, "/admin/nothing", nil); empty.Code != http.StatusNotFound || empty.Body.String() != "404 page not found\n" || empty.Header().Get("Cache-Control") != "no-store" || !slices.Equal(empty.Header().Values("Vary"), none.Values("Vary")) {
		t.Errorf("empty Accept: %d %q %v", empty.Code, empty.Body, empty.Header())
	}
	// A page that renders answers whatever Accept says.
	if s, b, hd := acceptSend(h, http.MethodGet, "/admin/x", []string{"application/json"}); s != http.StatusOK || !strings.Contains(b, "<p>page</p>") || slices.Contains(hd.Values("Vary"), "Accept") {
		t.Errorf("a page that renders, Accept application/json: %d %q %v", s, b, hd)
	}
}

// Only a GET or HEAD whose Accept names HTML, and a request shaped as a
// view navigation, get the error page (answersPage): any other request at
// a path that names no page gets the plain no-store 404 whatever its
// Accept names, the same answer as without the header.
func TestOtherMethodsGetThePlainAnswer(t *testing.T) {
	h := acceptTree(t)
	for _, method := range []string{http.MethodPost, http.MethodPut, http.MethodDelete, http.MethodPatch, http.MethodOptions, "PROPFIND"} {
		status, body, header := acceptSend(h, method, "/admin/nothing", []string{"text/html"}, "Sec-Fetch-Site", "same-origin")
		s, b, hd := acceptSend(h, method, "/admin/nothing", nil, "Sec-Fetch-Site", "same-origin")
		// Accept decides nothing for them, so the plain answer names no Vary.
		if status != http.StatusNotFound || body != "404 page not found\n" || header.Get("Cache-Control") != "no-store" || header.Values("Vary") != nil || s != status || b != body || !maps.EqualFunc(hd, header, slices.Equal) {
			t.Errorf("%s Accept text/html: %d %q %v\nwithout Accept: %d %q %v", method, status, body, header, s, b, hd)
		}
	}
	// A POST shaped as a view navigation is the exception: it gets the
	// error page, at a path that names no page too, whatever its Accept.
	for _, accept := range [][]string{nil, {"*/*"}, {"text/html"}} {
		s, b, _ := acceptSend(h, http.MethodPost, "/admin/nothing", accept, viewNavigationHeaders...)
		if s != http.StatusNotFound || !strings.Contains(b, "admin error 404") {
			t.Errorf("a view navigation, Accept %q: %d %q", accept, s, b)
		}
	}
}

// viewNavigationHeaders are the headers of a view navigation, as
// acceptSend takes them.
var viewNavigationHeaders = []string{"Content-Type", "application/json", "Sec-Fetch-Site", "same-origin", requestHeader, "1", dataHeader, "1", navigateHeader, "1", frameHeader, "frame"}

// A GET that carries the headers of a view navigation is none (it is no
// page data request) but a navigation in place, by its navigation header:
// its error answer follows Accept as any GET's, the error page for HTML,
// kept as a navigation's answer is (private, no-cache, Vary naming the
// header too), the plain no-store 404 without Accept, with Vary: Accept.
func TestGetWithViewNavigationHeadersFollowsAccept(t *testing.T) {
	h := acceptTree(t)
	s, b, hd := acceptSend(h, http.MethodGet, "/admin/nothing", []string{"text/html"}, viewNavigationHeaders...)
	if s != http.StatusNotFound || !strings.Contains(b, "admin error 404") || !strings.Contains(b, "<nav>root layout</nav>") ||
		hd.Get("Cache-Control") != "private, no-cache" || !slices.Equal(hd.Values("Vary"), []string{"Accept", navigateHeader}) {
		t.Errorf("Accept text/html: %d %q %v", s, b, hd)
	}
	s, b, hd = acceptSend(h, http.MethodGet, "/admin/nothing", nil, viewNavigationHeaders...)
	if s != http.StatusNotFound || b != "404 page not found\n" || hd.Get("Cache-Control") != "no-store" || !slices.Equal(hd.Values("Vary"), []string{"Accept"}) {
		t.Errorf("without Accept: %d %q %v", s, b, hd)
	}
}

// Security: a code module its guard refuses with ErrorPage(404) and a code
// name no module has answer alike under every Accept, with the plain 404.
func TestCodeModuleAnswersAlikeUnderAccept(t *testing.T) {
	for _, method := range []string{http.MethodGet, http.MethodHead} {
		for _, c := range acceptLines {
			a := alikeCodeAnswers(t, method, func(r *http.Request) {
				for _, l := range c.lines {
					r.Header.Add("Accept", l)
				}
			})
			s, b, hd := alikeAnswer(a.page)
			us, ub, uhd := alikeAnswer(a.unknown)
			if s != http.StatusNotFound || s != us || b != ub || !maps.EqualFunc(hd, uhd, slices.Equal) {
				t.Errorf("%s Accept %q: refused %d %q %v\nunknown %d %q %v", method, c.lines, s, b, hd, us, ub, uhd)
			}
		}
	}
}

// Vary: Accept is appended to a Vary set before, never replacing it, on
// every error answer that Accept decides: the page and the plain answer of
// a path that names no page, a guard's refusal and a page's 500, for GET
// and HEAD, and the plain answer where no error page renders.
func TestVaryAcceptAppended(t *testing.T) {
	h := acceptTree(t)
	for _, method := range []string{http.MethodGet, http.MethodHead} {
		for _, accept := range []string{"text/html", "*/*"} {
			for what, ask := range map[string][]string{
				"a path that names no page": {"/admin/nothing", "X-Vary", "1"},
				"a guard's refusal":         {"/admin/x", "X-Vary", "1", "X-Refuse", "admin"},
				"a page's 500":              {"/admin/x", "X-Vary", "1", "X-Fail", "500"},
			} {
				_, _, hd := acceptSend(h, method, ask[0], []string{accept}, ask[1:]...)
				if vary := hd.Values("Vary"); len(vary) < 2 || vary[0] != "Cookie" || vary[1] != "Accept" || slices.Index(vary[2:], "Accept") >= 0 {
					t.Errorf("%s %s, Accept %s: Vary %q", method, what, accept, vary)
				}
			}
		}
	}
	tree := alikeTree(t) // no error page
	for _, method := range []string{http.MethodGet, http.MethodHead} {
		_, _, hd := acceptSend(tree, method, "/nothing", []string{"text/html"})
		if !slices.Equal(hd.Values("Vary"), []string{"Accept"}) {
			t.Errorf("%s, no error page: Vary %q", method, hd.Values("Vary"))
		}
	}
}

package uitest

import (
	"net/http"
	"regexp"
	"strings"
	"testing"

	"github.com/yspoof/templstack/ui/uitest/internal/fixture"
	"github.com/yspoof/templstack/ui/uitest/internal/fixture/data"
)

// headTag matches the head digest a page's runtime script element announces.
var headTag = regexp.MustCompile(`data-templstack-head="([^"]+)"`)

// otherHead is a head digest no page of the fixture has.
const otherHead = "0123456789abcdef01234567"

// onScreen returns a copy of page whose head digest is digest, "" for a
// page that carries none.
func onScreen(page *Answer, digest string) *Answer {
	shown := *page
	attr := ""
	if digest != "" {
		attr = `data-templstack-head="` + digest + `"`
	}
	shown.Body = headTag.ReplaceAllString(page.Body, attr)
	return &shown
}

// From a page of the same head (the head digest follows the document's
// shell, not a page's title) the navigation gets the page whole, and the
// request names the head on screen as the runtime's does.
func TestNavigateFromSameHead(t *testing.T) {
	s := newSpy()
	c := New(t, s)
	from := c.Get("/signin")
	digest := headTag.FindStringSubmatch(from.Body)[1]
	a := c.NavigateFrom(from, "/welcome")
	if a.Status != http.StatusOK || a.LoadsDocument() || a.Viewed() || a.Redirect() != "" || !strings.Contains(a.Clean(), "<p ") {
		t.Fatalf("%d %v\n%s", a.Status, a.Header, a.Body)
	}
	r := s.last()
	if got := r.Header.Values("X-Templstack-Head"); len(got) != 1 || got[0] != digest {
		t.Errorf("X-Templstack-Head %q, want %q", got, digest)
	}
	if r.Method != http.MethodGet || r.Header.Get("X-Templstack-Navigate") != "1" {
		t.Errorf("%s %v", r.Method, r.Header)
	}
}

// From a page of another head the answer is the short one: the runtime
// loads the address as a document. It consumes nothing: the flash waits
// for that load.
func TestNavigateFromOtherHead(t *testing.T) {
	c := New(t, fixture.App())
	c.SetCookie("flash", "success:Saved")
	a := c.NavigateFrom(c.Get("/signin"), "/data")
	if a.Status != http.StatusNoContent || !a.LoadsDocument() || a.Redirect() != "" || a.Viewed() || a.Body != "" {
		t.Fatalf("%d %v\n%s", a.Status, a.Header, a.Body)
	}
	if a.Header.Get("X-Templstack-Page") == "" || a.Header.Get("Cache-Control") != "no-store" {
		t.Errorf("%v", a.Header)
	}
	if c.Cookie("flash") != "success:Saved" {
		t.Errorf("the flash was consumed: %q", c.Cookie("flash"))
	}
	if page := c.Get("/data"); page.Status != http.StatusOK || !strings.Contains(page.Body, "<main>") {
		t.Errorf("the document load: %d\n%s", page.Status, page.Body)
	}
}

// A redirecting destination answers its redirect, as without the header;
// Navigate names no page on screen: the page comes back whole and the
// request carries no head.
func TestNavigateFromRedirectAndNavigate(t *testing.T) {
	withPageData(t)
	s := newSpy()
	c := New(t, s)
	r := c.ViewNavigate(onScreen(c.Get("/data"), otherHead), "/data", Read(data.Posts, -1))
	if r.Status != http.StatusNoContent || r.Redirect() != "/signin" || r.LoadsDocument() || r.Viewed() {
		t.Errorf("redirect: %d %v", r.Status, r.Header)
	}
	c.SetCookie("flash", "success:Saved")
	a := c.Navigate("/welcome")
	if got := s.last().Header.Values("X-Templstack-Head"); a.Status != http.StatusOK || a.LoadsDocument() || len(got) != 0 {
		t.Errorf("Navigate: %d %v, head %q\n%s", a.Status, a.Header, got, a.Body)
	}
}

// A page on screen that announces no head sends none, as the runtime does
// (readHead is null), so the page comes back whole.
func TestNavigateFromNoHead(t *testing.T) {
	s := newSpy()
	c := New(t, s)
	from := onScreen(c.Get("/signin"), "")
	if strings.Contains(from.Body, "data-templstack-head") {
		t.Fatal("the page on screen still names a head")
	}
	a := c.NavigateFrom(from, "/data")
	if a.Status != http.StatusOK || a.LoadsDocument() || len(s.last().Header.Values("X-Templstack-Head")) != 0 {
		t.Errorf("%d %v %v", a.Status, a.Header, s.last().Header)
	}
	mustFail(t, func(ft testing.TB) { c.With(ft).NavigateFrom(nil, "/welcome") }, "uitest.NavigateFrom", "nil")
	mustFail(t, func(ft testing.TB) { c.With(ft).NavigateFrom(from, "welcome") }, "uitest.NavigateFrom", "not a path")
}

// ViewNavigate names the head on screen. The server answers the frame
// document of the same frame whatever head is named (the runtime compares
// the document's head with the one on screen); the page's answer, which is
// the short answer for another head, when the frame differs. With no head
// on screen none is sent.
func TestViewNavigateHead(t *testing.T) {
	withPageData(t)
	s := newSpy()
	c := New(t, s)
	from := c.Get("/data")
	digest := headTag.FindStringSubmatch(from.Body)[1]
	if a := c.ViewNavigate(from, "/data", Read(data.Posts, 1)); !a.Viewed() || a.LoadsDocument() {
		t.Fatalf("same head: %d %v", a.Status, a.Header)
	}
	if got := s.last().Header.Values("X-Templstack-Head"); len(got) != 1 || got[0] != digest {
		t.Errorf("X-Templstack-Head %q, want %q", got, digest)
	}
	if a := c.ViewNavigate(onScreen(from, otherHead), "/data", Read(data.Posts, 1)); !a.Viewed() || a.LoadsDocument() {
		t.Errorf("same frame, another head: %d %v", a.Status, a.Header)
	}
	a := c.ViewNavigate(c.Get("/signin"), "/data", Read(data.Posts, 1))
	if a.Status != http.StatusNoContent || !a.LoadsDocument() || a.Viewed() || a.Redirect() != "" || a.Body != "" {
		t.Errorf("another frame and head: %d %v\n%s", a.Status, a.Header, a.Body)
	}
	if a := c.ViewNavigate(onScreen(from, ""), "/data", Read(data.Posts, 1)); !a.Viewed() || len(s.last().Header.Values("X-Templstack-Head")) != 0 {
		t.Errorf("no head: %d %v %v", a.Status, a.Header, s.last().Header)
	}
}

// LoadsDocument is true for a 204 that carries the page's build and no
// redirect only: not the redirect answer, not the frame document, not a
// 204 of no page (the prefetch's "not fetched ahead", NotFetchedAhead),
// not one that carries a body.
func TestLoadsDocument(t *testing.T) {
	answer := func(status int, header http.Header) *Answer { return &Answer{Status: status, Header: header, t: t} }
	for name, tc := range map[string]struct {
		a    *Answer
		want bool
	}{
		"short answer":   {answer(204, http.Header{"X-Templstack-Page": {"b"}}), true},
		"redirect":       {answer(204, http.Header{"X-Templstack-Page": {"b"}, "X-Templstack-Redirect": {"/x"}}), false},
		"no page":        {answer(204, http.Header{}), false},
		"page whole":     {answer(200, http.Header{"X-Templstack-Page": {"b"}}), false},
		"body":           {&Answer{Status: 204, Header: http.Header{"X-Templstack-Page": {"b"}}, Body: "x", t: t}, false},
		"frame document": {answer(200, http.Header{"X-Templstack-Page": {"b"}, "X-Templstack-View": {"1"}}), false},
	} {
		if got := tc.a.LoadsDocument(); got != tc.want {
			t.Errorf("%s: %v, want %v", name, got, tc.want)
		}
	}
}

// Requirement "What each request carries": NavigateFrom sends
// Accept: text/html as Navigate does, with the navigate header, the
// same-origin site and the head on screen; Get sends it too, as a
// browser's document load.
func TestNavigateFromSendsAcceptHTML(t *testing.T) {
	s := newSpy()
	c := New(t, s)
	from := c.Get("/signin")
	if got := s.last().Header.Values("Accept"); len(got) != 1 || got[0] != "text/html" {
		t.Errorf("Get: Accept %v", got)
	}
	c.NavigateFrom(from, "/welcome")
	h := s.last().Header
	if h.Get("Accept") != "text/html" || h.Get("X-Templstack-Navigate") != "1" || h.Get("Sec-Fetch-Site") != "same-origin" {
		t.Errorf("NavigateFrom: %v", h)
	}
}

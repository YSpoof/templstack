package uitest

import (
	"net/http"
	"reflect"
	"regexp"
	"strings"
	"testing"

	"github.com/yspoof/templstack/ui/uitest/internal/fixture"
	"github.com/yspoof/templstack/ui/uitest/internal/fixture/data"
	"github.com/yspoof/templstack/ui/uitest/internal/fixture/data/guarded"
)

// buildTag and frameTag match the build and the frame digest a page's
// runtime script element announces.
var (
	buildTag = regexp.MustCompile(`data-templstack-build="([^"]+)"`)
	frameTag = regexp.MustCompile(`data-templstack-frame="([^"]+)"`)
)

// A view navigation from a page of the same frame is answered with the
// frame document: Viewed, the build of the page on screen, the reads'
// results as the endpoint gives them, none of the region's markup.
func TestViewNavigate(t *testing.T) {
	withPageData(t)
	c := New(t, fixture.App())
	from := c.Get("/data/guarded/login")
	a := c.ViewNavigate(from, "/data", Read(data.Posts, 1))
	if a.Status != http.StatusOK || !a.Viewed() || a.Header.Get("X-Templstack-Page") != buildTag.FindStringSubmatch(from.Body)[1] {
		t.Fatalf("%d %v\n%s", a.Status, a.Header, a.Body)
	}
	if got, want := Value[[]data.Row](a.Item(0)), Value[[]data.Row](c.Resource(data.Posts, 1)); !reflect.DeepEqual(got, want) {
		t.Errorf("item 0 %v, the endpoint's %v", got, want)
	}
	if strings.Contains(a.Clean(), "<li>") {
		t.Errorf("the frame document holds the region:\n%s", a.Clean())
	}
	mustFail(t, func(ft testing.TB) { c.With(ft).ViewNavigate(from, "/data", Read(data.Posts, 1)).Item(1) }, "uitest.Item", "holds 1 items")
}

// From a page of another frame the answer is the page's answer to its
// navigation in place, which holds no item: whole when it names no head
// (the page on screen has none), the short answer when its head differs
// from the one on screen, as for NavigateFrom.
func TestViewNavigateOtherFrame(t *testing.T) {
	withPageData(t)
	c := New(t, fixture.App())
	a := c.ViewNavigate(c.Get("/signin"), "/data", Read(data.Posts, 1))
	if a.Status != http.StatusNoContent || !a.LoadsDocument() || a.Viewed() {
		t.Fatalf("%d %v\n%s", a.Status, a.Header, a.Clean())
	}
	whole := c.ViewNavigate(onScreen(c.Get("/signin"), ""), "/data", Read(data.Posts, 1))
	if whole.Status != http.StatusOK || whole.Viewed() || whole.Clean() != c.Navigate("/data").Clean() {
		t.Fatalf("%d %v\n%s", whole.Status, whole.Header, whole.Clean())
	}
	mustFail(t, func(ft testing.TB) { c.With(ft).ViewNavigate(c.Get("/signin"), "/data", Read(data.Posts, 1)).Item(0) }, "uitest.Item", "holds 0 items")
}

// A guarded page refuses the view navigation as it refuses its navigation
// in place, and gives a member the frame document; a read that redirects
// answers with the redirect answer.
func TestViewNavigateGuarded(t *testing.T) {
	withPageData(t)
	c := New(t, fixture.App())
	from := c.Get("/data")
	a, get := c.ViewNavigate(from, "/data/guarded", Read(guarded.Secret)), c.Navigate("/data/guarded")
	if a.Status != http.StatusForbidden || a.Status != get.Status || a.Body != get.Body || a.Viewed() || strings.Contains(a.Body, "secret") {
		t.Errorf("anonymous: %d %q, its navigation %d %q", a.Status, a.Body, get.Status, get.Body)
	}
	c.SetCookie("member", "1")
	member := c.ViewNavigate(from, "/data/guarded", Read(guarded.Secret))
	if !member.Viewed() || Value[string](member.Item(0)) != "the members' secret" {
		t.Errorf("member: %d %v\n%s", member.Status, member.Header, member.Body)
	}
	if r := c.ViewNavigate(from, "/data", Read(data.Posts, -1)); r.Status != http.StatusNoContent || r.Redirect() != "/signin" || r.Viewed() {
		t.Errorf("redirect: %d %v", r.Status, r.Header)
	}
}

// A page on screen of another build is refused with 412 and the server's
// build, on which the runtime reloads the page; one of another visitor
// gets the whole page; one that announces no build fails the test.
func TestViewNavigateStale(t *testing.T) {
	withPageData(t)
	c := New(t, fixture.App())
	from := c.Get("/data")
	build := buildTag.FindStringSubmatch(from.Body)[1]
	old := *from
	old.Body = strings.Replace(from.Body, `data-templstack-build="`+build+`"`, `data-templstack-build="0"`, 1)
	if a := c.ViewNavigate(&old, "/data", Read(data.Posts, 1)); a.Status != http.StatusPreconditionFailed || a.Header.Get("X-Templstack-Page") != build {
		t.Errorf("another build: %d %v %q", a.Status, a.Header, a.Body)
	}
	other := *from
	other.Body = strings.Replace(from.Body, ` data-templstack-build=`, ` data-templstack-visitor="0123456789abcdef" data-templstack-build=`, 1)
	if a := c.ViewNavigate(&other, "/data", Read(data.Posts, 1)); a.Status != http.StatusOK || a.Viewed() || a.Clean() != c.Navigate("/data").Clean() {
		t.Errorf("another visitor: %d %v\n%s", a.Status, a.Header, a.Clean())
	}
	none := *from
	none.Body = strings.ReplaceAll(from.Body, "data-templstack-build=", "data-other=")
	mustFail(t, func(ft testing.TB) { c.With(ft).ViewNavigate(&none, "/data") }, "uitest.ViewNavigate", "no build")
	mustFail(t, func(ft testing.TB) { c.With(ft).ViewNavigate(nil, "/data") }, "uitest.ViewNavigate", "nil")
	mustFail(t, func(ft testing.TB) { c.With(ft).ViewNavigate(from, "data") }, "uitest.ViewNavigate", "not a path")
}

// While navigations are the server's (ui.ServerNavigation's default), the
// page answers the request as a POST without X-Templstack-Data: 405 for a
// page without a form.
func TestViewNavigateServerNavigation(t *testing.T) {
	c := New(t, fixture.App())
	a := c.ViewNavigate(c.Get("/data/guarded/login"), "/data", Read(data.Posts, 1))
	if a.Status != http.StatusMethodNotAllowed || a.Header.Get("Allow") != "GET, HEAD" || a.Viewed() || c.RendersInBrowser("/data") {
		t.Errorf("%d %v %q", a.Status, a.Header, a.Body)
	}
}

// The request carries what the runtime's carries (browser/navigateView.js
// post): the page data request's headers and body, the navigation's
// header, and the frame digest, visitor's tag and build of the runtime's
// own script element of the page on screen, not of another element.
func TestViewNavigateRequest(t *testing.T) {
	withPageData(t)
	s := newSpy()
	c := New(t, s)
	from := c.Get("/data")
	frame := frameTag.FindStringSubmatch(from.Body)[1]
	from.Body = strings.Replace(from.Body, "<head>", `<head><script src="/x.js" data-templstack-frame="forged" data-templstack-visitor="forged"></script>`, 1)
	c.ViewNavigate(from, "/data", Read(data.Posts, 1))
	r := s.last()
	want := map[string]string{
		"Content-Type": "application/json", "X-Templstack-Request": "1", "X-Templstack-Data": "1", "X-Templstack-Navigate": "1",
		"X-Templstack-Frame": frame, "X-Templstack-Visitor": "", "X-Templstack-Page": buildTag.FindStringSubmatch(from.Body)[1],
		"Origin": "https://localhost", "Sec-Fetch-Site": "same-origin",
	}
	for name, value := range want {
		if got := r.Header.Values(name); len(got) != 1 || got[0] != value {
			t.Errorf("%s: %q, want %q", name, got, value)
		}
	}
	if r.Method != http.MethodPost || r.URL.Path != "/data" {
		t.Errorf("%s %s", r.Method, r.URL)
	}
}

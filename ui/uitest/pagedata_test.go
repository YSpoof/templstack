package uitest

import (
	"net/http"
	"reflect"
	"testing"

	"github.com/yspoof/templstack/ui"
	"github.com/yspoof/templstack/ui/gen"
	"github.com/yspoof/templstack/ui/uitest/internal/fixture"
	"github.com/yspoof/templstack/ui/uitest/internal/fixture/data"
	"github.com/yspoof/templstack/ui/uitest/internal/fixture/data/guarded"
	"github.com/yspoof/templstack/ui/uitest/internal/fixture/data/shares/share"
)

// withPageData turns the page data request on (ui.ServerNavigation(false))
// for the rest of the test.
func withPageData(t *testing.T) {
	ui.ServerNavigation(false)
	t.Cleanup(func() { ui.ServerNavigation(true) })
}

// Off by default: the page answers the request as a POST without the
// header, 405 for a page without a form, and runs no resource.
func TestPageDataOffByDefault(t *testing.T) {
	c := New(t, fixture.App())
	if a := c.PageData("/data", Read(data.Posts, 1)); a.Status != http.StatusMethodNotAllowed || a.Header.Get("Allow") != "GET, HEAD" {
		t.Errorf("%d %v %q", a.Status, a.Header, a.Body)
	}
}

// The page data request's items equal the endpoint's results and what the
// page's first load embeds; a status reads as the item's Status, a
// redirect as the answer's Redirect.
func TestPageData(t *testing.T) {
	withPageData(t)
	c := New(t, fixture.App())
	a := c.PageData("/data", Read(data.Posts, 2), Read(data.Posts, 0), Read(data.Posts, 1))
	if a.Status != http.StatusOK {
		t.Fatalf("%d %q", a.Status, a.Body)
	}
	embedded, ok := Embedded[[]data.Row](c.Get("/data"), data.Posts, 1)
	if got := Value[[]data.Row](a.Item(2)); !ok || !reflect.DeepEqual(got, embedded) {
		t.Errorf("item 2 %v, embedded %v %v", got, embedded, ok)
	}
	if got := Value[[]data.Row](a.Item(0)); !reflect.DeepEqual(got, Value[[]data.Row](c.Resource(data.Posts, 2))) {
		t.Errorf("item 0 %v", got)
	}
	if s := a.Item(1).Status; s != http.StatusNotFound {
		t.Errorf("item 1: %d", s)
	}
	if r := c.PageData("/data", Read(data.Posts, 1), Read(data.Posts, -1)); r.Redirect() != "/signin" {
		t.Errorf("redirect: %d %v", r.Status, r.Header)
	}
	if r := c.PageData("/data", Read(data.Posts, 1), Read(data.Posts, 1)); r.Status != http.StatusBadRequest {
		t.Errorf("a read twice: %d %q", r.Status, r.Body)
	}
}

// Only a route tree's page with a view answers a data request: a page
// mounted by hand and a tree's page without a view answer 404, and no
// page function runs.
func TestPageDataOnlyForViews(t *testing.T) {
	withPageData(t)
	c := New(t, fixture.App())
	for _, path := range []string{"/posts/both", "/posts", "/"} {
		if a := c.PageData(path, Read(data.Posts, 1)); a.Status != http.StatusNotFound || a.Header.Get("Cache-Control") != "no-store" {
			t.Errorf("%s: %d %v", path, a.Status, a.Header)
		}
	}
	if a := c.PageData("/data", Read(data.Posts, 1)); a.Status != http.StatusOK {
		t.Errorf("/data: %d %q", a.Status, a.Body)
	}
}

// Wrong arguments, a value that is no resource, or an item the answer
// does not hold fail the test.
func TestPageDataRefused(t *testing.T) {
	withPageData(t)
	s := newSpy()
	c := New(t, s)
	mustFail(t, func(ft testing.TB) { c.With(ft).PageData("/", Read(fixture.Posts)) }, "uitest.PageData", "read 1: resource fixture.posts takes 1 argument, got 0")
	mustFail(t, func(ft testing.TB) { c.With(ft).PageData("/", Read(fixture.Posts, 1), Read(fixture.List)) }, "uitest.PageData", "read 2:")
	mustFail(t, func(ft testing.TB) { c.With(ft).PageData("posts") }, "uitest.PageData", "is not a path")
	if s.count() != 0 {
		t.Errorf("%d requests sent", s.count())
	}
	a := New(t, fixture.App()).PageData("/data", Read(data.Posts, 1))
	mustFail(t, func(ft testing.TB) { a.with(ft).Item(1) }, "uitest.Item", "holds 1 items, not item 1")
}

// A page data request never gives a visitor more than the resource
// endpoint gives the same visitor: each read passes its endpoint's chain,
// run against the endpoint's request, and is refused as the endpoint
// answers. A chain that checks a path value refuses the endpoint, so the
// page's token does not open another share; a guard that exempts a page by
// path does not open its resources through that page.
func TestPageDataNeverMoreThanTheEndpoint(t *testing.T) {
	withPageData(t)
	neverMoreThanTheEndpoint(t, New(t, fixture.App()))
}

// neverMoreThanTheEndpoint checks that the page data requests of c, a
// visitor without a cookie, get no more than the endpoints give: not
// another share through a valid token, not the secret through the page the
// guard exempts, and the secret once c is a member.
func neverMoreThanTheEndpoint(t *testing.T, c *Client) {
	t.Helper()
	if s := c.Resource(share.Files, "b").Status; s != http.StatusForbidden {
		t.Fatalf("the share endpoint: %d", s)
	}
	if a := c.PageData("/data/shares/a", Read(share.Files, "b")); a.Status != http.StatusForbidden {
		t.Errorf("another share through a valid token: %d %q", a.Status, a.Body)
	}
	if s := c.Resource(guarded.Secret).Status; s != http.StatusForbidden {
		t.Fatalf("the guarded endpoint: %d", s)
	}
	if a := c.PageData("/data/guarded/login", Read(guarded.Secret)); a.Status != http.StatusForbidden {
		t.Errorf("the secret through the exempt page: %d %q", a.Status, a.Body)
	}
	c.SetCookie("member", "1")
	if a := c.PageData("/data/guarded/login", Read(guarded.Secret)); a.Status != http.StatusOK || Value[string](a.Item(0)) != "the members' secret" {
		t.Errorf("a member: %d %q", a.Status, a.Body)
	}
}

// An ssr=false route's page data request is answered with the default
// ServerNavigation(true), and is never more than the endpoint either: the
// same checks, the same refusals. A page of the same tree that is not
// marked is still asked in vain.
func TestPageDataOfAMarkedRouteNeverMoreThanTheEndpoint(t *testing.T) {
	c := New(t, fixture.App())
	fixture.Mark(t, "/data/shares/{token}", gen.SSROff)
	fixture.Mark(t, "/data/guarded/login", gen.SSROff)
	if a := c.PageData("/data", Read(data.Posts, 1)); a.Status != http.StatusMethodNotAllowed {
		t.Errorf("a page not marked: %d %q", a.Status, a.Body)
	}
	neverMoreThanTheEndpoint(t, c)
}

// A resource read by a page data request sees the endpoint's request, as
// for every read after the first render: its path, no path values.
func TestPageDataSeesTheEndpointsRequest(t *testing.T) {
	withPageData(t)
	c := New(t, fixture.App())
	a := c.PageData("/data/shares/a", Read(data.Where))
	if got := Value[string](a.Item(0)); got != "/_templstack/resource/data.where " {
		t.Errorf("%d %q", a.Status, got)
	}
}

// An answer of status 200 that is not of type application/json is no page
// data answer, whatever its body: the status an item states is never read
// as 200.
func TestPageDataAnswerNotJSON(t *testing.T) {
	c := New(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(`[["s","a"],[404]]`))
	}))
	mustFail(t, func(ft testing.TB) { c.With(ft).PageData("/data", Read(data.Posts, 1), Read(data.Posts, 0)) }, "uitest.PageData", "application/json")
}

package uitest

import (
	"net/http"
	"reflect"
	"strings"
	"testing"

	"github.com/yspoof/templstack/ui/uitest/internal/fixture"
)

// Scenario "Embedded equals the endpoint": the result a page carries is
// the one its endpoint gives for the same visitor and arguments.
func TestResourceEmbeddedAndRead(t *testing.T) {
	c := New(t, fixture.App())
	page := c.Get("/posts?page=2")
	embedded, ok := Embedded[[]fixture.PostRow](page, fixture.Posts, 2)
	want := []fixture.PostRow{{ID: 3, Title: "post 3"}, {ID: 4, Title: "post 4"}}
	if !ok || !reflect.DeepEqual(embedded, want) {
		t.Fatalf("embedded %v %v; page %s", embedded, ok, page.Body)
	}
	if got := Value[[]fixture.PostRow](c.Resource(fixture.Posts, 2)); !reflect.DeepEqual(got, embedded) {
		t.Errorf("read %v, embedded %v", got, embedded)
	}
	if _, ok := Embedded[[]fixture.PostRow](page, fixture.Posts, 1); ok {
		t.Error("page 1 is carried by the page of 2")
	}
}

// One resource read twice with different arguments: the read the server
// alone makes carries nothing, not even its value in the page; the
// followed read carries its set.
func TestResourceStaticAndFollowed(t *testing.T) {
	page := New(t, fixture.App()).Get("/posts/both")
	if page.Status != http.StatusOK {
		t.Fatalf("status %d: %s", page.Status, page.Body)
	}
	if _, ok := Embedded[[]fixture.PostRow](page, fixture.Posts, 1); ok {
		t.Error("the static read of page 1 is carried")
	}
	if rows, ok := Embedded[[]fixture.PostRow](page, fixture.Posts, 2); !ok || len(rows) != 2 || rows[0].Title != "post 3" {
		t.Errorf("the followed read of page 2: %v, %v", rows, ok)
	}
	if strings.Contains(page.Body, "post 1") || strings.Contains(page.Body, "post 2") {
		t.Errorf("a value of the static read is in the page:\n%s", page.Body)
	}
	if !strings.Contains(page.Clean(), `<p id="first">2</p>`) {
		t.Errorf("the static read's count is not shown:\n%s", page.Clean())
	}
}

// Scenario "Nothing embedded": a read the browser does not follow carries
// nothing.
func TestResourceNotEmbedded(t *testing.T) {
	c := New(t, fixture.App())
	page := c.Get("/posts?page=2&server=1")
	if _, ok := Embedded[[]fixture.PostRow](page, fixture.Posts, 2); ok || strings.Contains(page.Body, "post 3") {
		t.Errorf("carried: %s", page.Body)
	}
}

// A set's status is the answer's Status, a redirect reads as Redirect, and
// Refreshes reads a refreshed resource.
func TestResourceAnswers(t *testing.T) {
	c := New(t, fixture.App())
	if a := c.Resource(fixture.Posts, 0); a.Status != http.StatusNotFound {
		t.Errorf("page 0: %d %q", a.Status, a.Body)
	}
	if a := c.Resource(fixture.Posts, -1); a.Redirect() != "/signin" {
		t.Errorf("page -1: %d %v", a.Status, a.Header)
	}
	a := c.Call(fixture.RefreshPosts)
	if !a.Refreshes(fixture.Posts) || a.Refreshes(fixture.List) {
		t.Errorf("refreshes: %v", a.Header)
	}
}

// Wrong arguments, a wrong type or another value fail the test before any
// request.
func TestResourceRefused(t *testing.T) {
	s := newSpy()
	c := New(t, s)
	page := New(t, fixture.App()).Get("/posts?page=1")
	mustFail(t, func(ft testing.TB) { c.With(ft).Resource(fixture.Posts) }, "uitest.Resource", "takes 1 argument, got 0")
	mustFail(t, func(ft testing.TB) { c.With(ft).Resource(fixture.Posts, "1") }, "uitest.Resource", "argument 1")
	mustFail(t, func(ft testing.TB) { c.With(ft).Resource(fixture.List) }, "uitest.Resource", "is no resource")
	mustFail(t, func(ft testing.TB) {
		p := *page
		p.t = ft
		Embedded[[]string](&p, fixture.Posts, 1)
	}, "uitest.Embedded", "not []string")
	mustFail(t, func(ft testing.TB) {
		p := *page
		p.t = ft
		Embedded[[]fixture.PostRow](&p, fixture.Posts, 1, 2)
	}, "uitest.Embedded", "takes 1 argument")
	if s.count() != 0 {
		t.Errorf("%d requests sent", s.count())
	}
}

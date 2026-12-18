package uitest

import (
	"net/http"
	"net/url"
	"reflect"
	"strconv"
	"testing"

	"github.com/yspoof/templstack/ui/uitest/internal/fixture"
)

// postsOf are the rows Posts gives for page.
func postsOf(page int) []fixture.PostRow {
	n := 2*page - 1
	return []fixture.PostRow{{ID: n, Title: "post " + strconv.Itoa(n)}, {ID: n + 1, Title: "post " + strconv.Itoa(n+1)}}
}

// Scenario "The answer carries the refreshed resource": each shown set of a
// resource the procedure refreshed rides in the answer, decoded into the
// caller's type; the result and the refresh stay readable.
func TestCarriedCall(t *testing.T) {
	c := New(t, fixture.App())
	a := c.ShowingResources(Shown(fixture.Posts, 2), Shown(fixture.Posts, 1)).Call(fixture.Ride, "posts")
	if got := Value[string](a); got != "posts" || !a.Refreshes(fixture.Posts) {
		t.Fatalf("value %q, refreshes %v: %s", got, a.Refreshes(fixture.Posts), a.Body)
	}
	for _, page := range []int{1, 2} {
		carried := a.Carried(fixture.Posts, page)
		if carried == nil || carried.Status != http.StatusOK {
			t.Fatalf("page %d: %+v", page, carried)
		}
		if got := Value[[]fixture.PostRow](carried); !reflect.DeepEqual(got, postsOf(page)) {
			t.Errorf("page %d: %v", page, got)
		}
	}
	// The carried item is what the resource's endpoint answers.
	if got, read := Value[[]fixture.PostRow](a.Carried(fixture.Posts, 2)), Value[[]fixture.PostRow](c.Resource(fixture.Posts, 2)); !reflect.DeepEqual(got, read) {
		t.Errorf("carried %v, read %v", got, read)
	}
	// A type other than the result's fails the test.
	mustFail(t, func(ft testing.TB) { Value[[]string](a.Carried(fixture.Posts, 1).with(ft)) }, "uitest.Value")
}

// A resource the function did not refresh carries nothing, null in the
// answer; Showing's placements and ShowingResources's sets travel together,
// and a client without ShowingResources sends none.
func TestCarriedNotRefreshed(t *testing.T) {
	c := New(t, fixture.App())
	list := c.Get("/").Shard(fixture.List, 1)
	a := c.Showing(list).ShowingResources(Shown(fixture.Posts, 1), Shown(fixture.Visits)).Call(fixture.Ride, "visits")
	if a.Carried(fixture.Posts, 1) != nil {
		t.Errorf("posts were not refreshed: %s", a.Body)
	}
	if got, read := Value[int](a.Carried(fixture.Visits)), Value[int](c.Resource(fixture.Visits)); got != read {
		t.Errorf("visits %d, read %d", got, read)
	}
	if a.Rendered(list) != nil {
		t.Errorf("the list was not refreshed: %s", a.Body)
	}
	if plain := c.Call(fixture.Ride, "posts"); Value[string](plain) != "posts" || len(plain.sent) != 0 {
		t.Errorf("without ShowingResources: %s", plain.Body)
	}
	// Nothing refreshed at all: a plain answer.
	if a := c.ShowingResources(Shown(fixture.Posts, 1)).Call(fixture.Ride, "none"); a.Carried(fixture.Posts, 1) != nil || Value[string](a) != "none" {
		t.Errorf("none: %s", a.Body)
	}
}

// A resource's own status rides as its item: Carried's Status, and Value
// fails the test for it.
func TestCarriedItemStatus(t *testing.T) {
	c := New(t, fixture.App())
	a := c.ShowingResources(Shown(fixture.Posts, 0), Shown(fixture.Posts, 1)).Call(fixture.Ride, "posts")
	missing := a.Carried(fixture.Posts, 0)
	if missing == nil || missing.Status != http.StatusNotFound {
		t.Fatalf("page 0: %+v; %s", missing, a.Body)
	}
	mustFail(t, func(ft testing.TB) { Value[[]fixture.PostRow](missing.with(ft)) }, "uitest.Value", "404")
	if a.Carried(fixture.Posts, 1) == nil {
		t.Errorf("page 1 rides beside it: %s", a.Body)
	}
}

// Nothing rides on failure, a redirect or a page refresh: the answer is
// the mutation's alone.
func TestCarriedNothingRides(t *testing.T) {
	c := New(t, fixture.App()).ShowingResources(Shown(fixture.Posts, 1))
	for _, mode := range []string{"fail", "redirect", "page"} {
		a := c.Call(fixture.Ride, mode)
		if a.Carried(fixture.Posts, 1) != nil {
			t.Errorf("%s: %d %s", mode, a.Status, a.Body)
		}
	}
	if a := c.Call(fixture.Ride, "fail"); a.Status != http.StatusConflict {
		t.Errorf("fail: %d", a.Status)
	}
	if a := c.Call(fixture.Ride, "redirect"); a.Redirect() != "/signin" {
		t.Errorf("redirect: %q", a.Redirect())
	}
	if a := c.Call(fixture.Ride, "page"); !a.RefreshesPage() {
		t.Errorf("page: %s", a.Body)
	}
}

// Scenario "A form in place": the pair _resources carries the sets; the
// stay carries the items.
func TestCarriedSubmit(t *testing.T) {
	c := New(t, fixture.App())
	a := c.ShowingResources(Shown(fixture.Posts, 3)).Submit("/", fixture.RideNote, url.Values{"Note": {"x"}}, InPlace())
	if stayed, _ := a.Stayed(); !stayed {
		t.Fatalf("%d %v %q", a.Status, a.Header, a.Body)
	}
	if got := Value[[]fixture.PostRow](a.Carried(fixture.Posts, 3)); !reflect.DeepEqual(got, postsOf(3)) {
		t.Errorf("carried %v", got)
	}
	// A refused submission carries nothing.
	if a := c.ShowingResources(Shown(fixture.Posts, 3)).Submit("/", fixture.RideNote, url.Values{"Note": {"x"}}, InPlace()); a.Carried(fixture.Posts, 3) == nil {
		t.Errorf("second submission: %s", a.Body)
	}
}

// Refused before any request: a set of a resource the procedure or form
// does not declare, a set that does not fit, a set twice, more than 32
// sets, an empty set, a submission outside InPlace, and Carried for a set
// the request did not carry.
func TestShowingResourcesRefused(t *testing.T) {
	s := newSpy()
	c := New(t, s)
	sent := s.count()
	mustFail(t, func(ft testing.TB) { c.With(ft).ShowingResources(Shown(fixture.Posts, 1)).Call(fixture.Add, "x") }, "uitest.Call", "fixture.posts", "ui.Refreshes")
	mustFail(t, func(ft testing.TB) { c.With(ft).ShowingResources(Shown(fixture.Posts, 1)).Call(fixture.Greet, "x") }, "uitest.Call", "fixture.posts")
	mustFail(t, func(ft testing.TB) {
		c.With(ft).ShowingResources(Shown(fixture.Posts, "one")).Call(fixture.Ride, "posts")
	}, "uitest.Call", "argument 1")
	mustFail(t, func(ft testing.TB) { c.With(ft).ShowingResources(Shown(fixture.Posts)).Call(fixture.Ride, "posts") }, "uitest.Call", "argument")
	mustFail(t, func(ft testing.TB) {
		c.With(ft).ShowingResources(Shown(fixture.Posts, 1), Shown(fixture.Posts, 1)).Call(fixture.Ride, "posts")
	}, "uitest.Call", "twice")
	mustFail(t, func(ft testing.TB) { c.With(ft).ShowingResources(Shown(fixture.List)).Call(fixture.Ride, "posts") }, "uitest.Call", "no resource")
	many := make([]ResourceSet, 33)
	for i := range many {
		many[i] = Shown(fixture.Posts, i+1)
	}
	mustFail(t, func(ft testing.TB) { c.With(ft).ShowingResources(many...).Call(fixture.Ride, "posts") }, "33", "32")
	mustFail(t, func(ft testing.TB) {
		c.With(ft).ShowingResources(Shown(fixture.Posts, 1)).Submit("/", fixture.RideNote, url.Values{"Note": {"x"}})
	}, "uitest.Submit", "InPlace")
	mustFail(t, func(ft testing.TB) {
		c.With(ft).ShowingResources(Shown(fixture.Posts, 1)).Submit("/", fixture.Note, url.Values{"Note": {"x"}}, InPlace())
	}, "uitest.Submit", "fixture.posts")
	mustFail(t, func(ft testing.TB) { c.With(ft).ShowingResources(ResourceSet{}) }, "uitest.ShowingResources", "empty")
	if s.count() != sent {
		t.Errorf("%d requests sent for refused calls", s.count()-sent)
	}
	a := New(t, fixture.App()).ShowingResources(Shown(fixture.Posts, 1)).Call(fixture.Ride, "posts")
	mustFail(t, func(ft testing.TB) { a.with(ft).Carried(fixture.Posts, 2) }, "uitest.Carried", "fixture.posts", "ShowingResources")
	mustFail(t, func(ft testing.TB) { a.with(ft).Carried(fixture.Posts) }, "uitest.Carried", "argument")
	mustFail(t, func(ft testing.TB) { a.with(ft).Carried(fixture.List, 1) }, "uitest.Carried", "no resource")
}

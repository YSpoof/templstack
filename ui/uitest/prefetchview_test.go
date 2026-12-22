package uitest

import (
	"net/http"
	"reflect"
	"testing"

	"github.com/yspoof/templstack/ui/uitest/internal/fixture/data"
)

// A prefetch of a page with a view is the view navigation marked
// X-Templstack-Prefetch: 1 (browser/navigateFetch.js navigateHeaders), and
// answers what ViewNavigate answers: the frame document with the same
// reads' results.
func TestPrefetchView(t *testing.T) {
	withPageData(t)
	s := newSpy()
	c := New(t, s)
	from := c.Get("/data")
	a := c.PrefetchView(from, "/data", Read(data.Posts, 1))
	prefetch := s.last()
	want := c.ViewNavigate(from, "/data", Read(data.Posts, 1))
	if !a.Viewed() || a.Status != want.Status || a.Clean() != want.Clean() {
		t.Fatalf("%d %v\n%s\nViewNavigate: %d\n%s", a.Status, a.Header, a.Clean(), want.Status, want.Clean())
	}
	if got, w := Value[[]data.Row](a.Item(0)), Value[[]data.Row](want.Item(0)); !reflect.DeepEqual(got, w) {
		t.Errorf("item 0 %v, ViewNavigate's %v", got, w)
	}
	navigation := s.last()
	if got := prefetch.Header.Values("X-Templstack-Prefetch"); len(got) != 1 || got[0] != "1" {
		t.Errorf("X-Templstack-Prefetch %q", got)
	}
	if navigation.Header.Get("X-Templstack-Prefetch") != "" {
		t.Errorf("ViewNavigate sends X-Templstack-Prefetch")
	}
	for name := range navigation.Header {
		if name != "X-Templstack-Prefetch" && !reflect.DeepEqual(prefetch.Header.Values(name), navigation.Header.Values(name)) {
			t.Errorf("%s: prefetch %q, navigation %q", name, prefetch.Header.Values(name), navigation.Header.Values(name))
		}
	}
	if prefetch.Method != http.MethodPost || prefetch.URL.Path != "/data" {
		t.Errorf("%s %s", prefetch.Method, prefetch.URL)
	}
	mustFail(t, func(ft testing.TB) { c.With(ft).PrefetchView(nil, "/data") }, "uitest.PrefetchView", "nil")
	mustFail(t, func(ft testing.TB) { c.With(ft).PrefetchView(from, "data") }, "uitest.PrefetchView", "not a path")
}

// A page that would show a flash is not fetched ahead: 204 without the
// build, no redirect and no body, Cache-Control: no-store, which is no
// "load as a document" answer. The prefetch consumes nothing: the flash
// cookie is still there, and the click's own request (ViewNavigate) gets
// the page with it.
func TestPrefetchViewNotFetchedAhead(t *testing.T) {
	withPageData(t)
	c := New(t, newSpy())
	from := c.Get("/data")
	c.SetCookie("flash", "success:Saved")
	a := c.PrefetchView(from, "/data", Read(data.Posts, 1))
	if a.Status != http.StatusNoContent || !a.NotFetchedAhead() || a.LoadsDocument() || a.Redirect() != "" || a.Viewed() || a.Body != "" {
		t.Fatalf("%d %v\n%s", a.Status, a.Header, a.Body)
	}
	if a.Header.Get("Cache-Control") != "no-store" || a.Header.Get("X-Templstack-Page") != "" {
		t.Errorf("%v", a.Header)
	}
	if c.Cookie("flash") != "success:Saved" {
		t.Errorf("the prefetch consumed the flash: %q", c.Cookie("flash"))
	}
	if next := c.ViewNavigate(from, "/data", Read(data.Posts, 1)); next.Status != http.StatusOK || next.Viewed() || next.NotFetchedAhead() {
		t.Errorf("the click: %d %v", next.Status, next.Header)
	}
}

// NotFetchedAhead is the 204 of no build and no redirect only: not the
// short answer of another head, not the redirect answer, not a page.
func TestNotFetchedAhead(t *testing.T) {
	answer := func(status int, header http.Header) *Answer { return &Answer{Status: status, Header: header, t: t} }
	for name, tc := range map[string]struct {
		a    *Answer
		want bool
	}{
		"declined":       {answer(204, http.Header{}), true},
		"load document":  {answer(204, http.Header{"X-Templstack-Page": {"b"}}), false},
		"redirect":       {answer(204, http.Header{"X-Templstack-Redirect": {"/x"}}), false},
		"page":           {answer(200, http.Header{}), false},
		"declined, body": {&Answer{Status: 204, Header: http.Header{}, Body: "x", t: t}, false},
	} {
		if got := tc.a.NotFetchedAhead(); got != tc.want {
			t.Errorf("%s: %v, want %v", name, got, tc.want)
		}
	}
}

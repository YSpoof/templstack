package uitest

import (
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/yspoof/templstack/ui/uitest/internal/fixture"
)

// Scenario "Call through Showing": the call carries the list's request,
// its answer the list's render, which Rendered reads as the list's own
// answer; Value, Refreshes and Emitted read the envelope.
func TestShowingCall(t *testing.T) {
	c := New(t, fixture.App())
	list := c.Get("/").Shard(fixture.List, 1)
	a := c.Showing(list).Call(fixture.Add, "flight milk")
	r := a.Rendered(list)
	if r == nil || r.Status != http.StatusOK || !strings.Contains(r.Clean(), "<li>flight milk</li>") {
		t.Fatalf("rendered: %+v", r)
	}
	if !Value[bool](a) || !a.Refreshes(fixture.List) || len(a.Emitted()) != 1 {
		t.Errorf("value %v, refreshes %v, emitted %v", Value[bool](a), a.Refreshes(fixture.List), a.Emitted())
	}
	// The render is a shard's answer: Shard finds what it places.
	if r.Header.Get("X-Templstack-Digest") == "" {
		t.Errorf("headers %v", r.Header)
	}
	// Nothing refreshed, nothing rendered; the client of Showing is the
	// same visitor; a client without Showing sends the plain call.
	if a := c.Showing(list).Call(fixture.Add, ""); a.Rendered(list) != nil || Value[bool](a) {
		t.Errorf("not refreshed: %q", a.Body)
	}
	if a := c.Call(fixture.Add, "plain"); a.Rendered(list) != nil || !a.Refreshes(fixture.List) {
		t.Errorf("without Showing: %q", a.Body)
	}
}

// Showing with a submission in place: a 200 stay that Stayed reads, with
// the render.
func TestShowingSubmit(t *testing.T) {
	c := New(t, fixture.App())
	list := c.Get("/").Shard(fixture.List, 1)
	a := c.Showing(list).Submit("/", fixture.Note, url.Values{"Note": {"flight note"}}, InPlace())
	if stayed, _ := a.Stayed(); !stayed || a.Status != http.StatusOK {
		t.Fatalf("%d %v %q", a.Status, a.Header, a.Body)
	}
	if r := a.Rendered(list); r == nil || !strings.Contains(r.Clean(), "<li>flight note</li>") {
		t.Errorf("rendered: %+v", r)
	}
}

// Scenario "Undeclared placement", more than 16 placements, and Showing
// with a document submission fail the test before any request.
func TestShowingRefused(t *testing.T) {
	s := newSpy()
	c := New(t, s)
	page := New(t, fixture.App()).Get("/")
	list, results := page.Shard(fixture.List, 1), page.Shard(fixture.Results, 1)
	sent := s.count()
	mustFail(t, func(ft testing.TB) { c.With(ft).Showing(results).Call(fixture.Add, "x") }, "uitest.Call", "fixture.results", "ui.Refreshes")
	mustFail(t, func(ft testing.TB) { c.With(ft).Showing(list).Call(fixture.Greet, "x") }, "uitest.Call", "fixture.list")
	many := make([]Placement, 17)
	for i := range many {
		many[i] = list
	}
	mustFail(t, func(ft testing.TB) { c.With(ft).Showing(many...).Call(fixture.Add, "x") }, "17", "16")
	mustFail(t, func(ft testing.TB) { c.With(ft).Showing(list).Submit("/", fixture.Note, url.Values{"Note": {"x"}}) }, "uitest.Submit", "InPlace")
	mustFail(t, func(ft testing.TB) {
		c.With(ft).Showing(list).Submit("/", fixture.Dialog, url.Values{"Note": {"x"}}, InPlace())
	}, "uitest.Submit", "fixture.list")
	mustFail(t, func(ft testing.TB) { c.With(ft).Showing(Placement{}) }, "uitest.Showing", "empty")
	if s.count() != sent {
		t.Errorf("%d requests sent for refused calls", s.count()-sent)
	}
}

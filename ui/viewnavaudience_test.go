package ui

import (
	"context"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
)

// viewNavAudienceRuns counts the runs of the audience function of
// viewNavMine, which panics while viewNavAudiencePanics is set.
var (
	viewNavAudienceRuns   atomic.Int64
	viewNavAudiencePanics atomic.Bool
)

// viewNavMine is a live resource whose audience function counts its runs.
var viewNavMine = NewResource0("uiViewNavAudience.mine", func(cx *Cx) (int, error) { return 3, nil },
	Live(Audience(func(ctx context.Context) string {
		viewNavAudienceRuns.Add(1)
		if viewNavAudiencePanics.Load() {
			panic("audience")
		}
		return "a"
	})))

// endpointOnlyMembers is middleware that hands on a page's request, and
// its resource's endpoint request only with the cookie member: a guard
// that exempts its page by path.
func endpointOnlyMembers(next http.Handler) http.Handler {
	return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		if _, err := r.Cookie("member"); err != nil && strings.HasPrefix(r.URL.Path, resourcePath) {
			http.Error(rw, "403 forbidden", http.StatusForbidden)
			return
		}
		next.ServeHTTP(rw, r)
	})
}

// A view navigation asks a live resource's audience only once the
// resource's own chain handed its endpoint request on, as the live
// connection does (handsOn): a visitor that chain refuses gets its
// refusal, and no code of the resource's package ran for them. One it
// admits gets the frame document with the generation.
func TestViewNavigationAudienceBehindTheResourcesChain(t *testing.T) {
	m := withResourceChain(t, "uiViewNavAudience.mine", endpointOnlyMembers)
	vh := viewNavHandler(t, m)
	_, frame := navigation(vh, "/posts/3", nil)
	reads := `[["uiViewNavAudience.mine",[]]]`
	before := viewNavAudienceRuns.Load()
	rw := postView(vh, "/posts/3", reads, frame, "", nil)
	if rw.Code != http.StatusForbidden || rw.Body.String() != "403 forbidden\n" {
		t.Errorf("refused by the resource's chain: %d %q", rw.Code, rw.Body)
	}
	if n := viewNavAudienceRuns.Load() - before; n != 0 {
		t.Errorf("the audience function ran %d times for a visitor its chain refuses", n)
	}
	member := func(r *http.Request) { r.AddCookie(&http.Cookie{Name: "member", Value: "1"}) }
	before = viewNavAudienceRuns.Load()
	rw = postView(vh, "/posts/3", reads, frame, "", member)
	if rw.Code != http.StatusOK || rw.Header().Get(viewHeader) != "1" {
		t.Errorf("a member: %d %v\n%s", rw.Code, rw.Header(), rw.Body)
	}
	if n := viewNavAudienceRuns.Load() - before; n != 1 {
		t.Errorf("the audience function ran %d times for a member, want 1", n)
	}
}

// An audience function that panics in a view navigation fails the
// navigation's reads as it fails the page's render: the answer is the
// page's GET navigation answer, and the panic does not leave the handler.
func TestViewNavigationAudiencePanics(t *testing.T) {
	vh := viewNavHandler(t, nil)
	want, frame := navigation(vh, "/posts/3", nil)
	viewNavAudiencePanics.Store(true)
	t.Cleanup(func() { viewNavAudiencePanics.Store(false) })
	defer func() {
		if p := recover(); p != nil {
			t.Errorf("the panic left the handler: %v", p)
		}
	}()
	runs := resourceRuns.Load()
	got := postView(vh, "/posts/3", `[["uiViewNavAudience.mine",[]],["uiResourceTest.how",["sent"]]]`, frame, "", nil)
	if !samePage(got, want) {
		t.Errorf("%d %v\n%s\nthe GET navigation:\n%s", got.Code, got.Header(), got.Body, want.Body)
	}
	if n := resourceRuns.Load() - runs; n != 1 {
		t.Errorf("%d runs, want 1 (the page's own): no read after the audience failed", n)
	}
}

package ui

import (
	"sync"
	"testing"
	"time"
)

// audienceHub returns a hub on a fake clock with three connections that
// kept x.pay: of audience a1, of a2, and without one.
func audienceHub(t *testing.T) (h *liveHub, clock *fakeClock, a1, a2, none *liveConn) {
	t.Helper()
	h, clock = fakeHub()
	gen := h.generation("x.pay")
	a1 = h.register(liveKept{shards: map[string]uint64{"x.pay": gen}, audiences: map[string]string{"x.pay": "a1"}})
	a2 = h.register(liveKept{shards: map[string]uint64{"x.pay": gen}, audiences: map[string]string{"x.pay": "a2"}})
	none = h.register(liveKept{shards: map[string]uint64{"x.pay": gen}})
	for _, c := range []*liveConn{a1, a2, none} {
		if frames := drain(h, c); frames != nil {
			t.Fatalf("frames at registration: %v", frames)
		}
	}
	return h, clock, a1, a2, none
}

// Scenario "Webhook for one account": only the connection of that audience
// is marked, with the audience's generation; the others get nothing.
func TestLiveAudienceInvalidateFor(t *testing.T) {
	h, _, a1, a2, none := audienceHub(t)
	shared := h.generation("x.pay")
	h.invalidateFor("x.pay", "a1")
	frames := drain(h, a1)
	if len(frames) != 1 || frames[0].name != "x.pay" || frames[0].gen != h.generationFor("x.pay", "a1") {
		t.Errorf("a1's frames %v", frames)
	}
	if g := h.generationFor("x.pay", "a1"); g == shared || g == 0 || g > liveGenMax {
		t.Errorf("a1's generation %d, shared %d", g, shared)
	}
	if drain(h, a2) != nil || drain(h, none) != nil {
		t.Error("another audience, or a page without one, was marked")
	}
	if h.generation("x.pay") != shared || h.generationFor("x.pay", "a2") != shared {
		t.Error("the shared generation moved")
	}
}

// Scenario "Every audience": Invalidate marks every connection and clears
// the generations per audience; entries without listeners go.
func TestLiveAudienceInvalidateAll(t *testing.T) {
	h, _, a1, a2, none := audienceHub(t)
	h.invalidateFor("x.pay", "a1")
	h.invalidateFor("x.pay", "gone") // no listener
	drain(h, a1)
	h.invalidate("x.pay")
	shared := h.generation("x.pay")
	for _, c := range []*liveConn{a1, a2, none} {
		if frames := drain(h, c); len(frames) != 1 || frames[0].gen != shared {
			t.Errorf("frames %v, want the shared generation %d", frames, shared)
		}
	}
	if h.generationFor("x.pay", "a1") != shared || h.generationFor("x.pay", "gone") != shared {
		t.Error("a generation per audience survived a frame for everyone")
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if n := h.names["x.pay"]; len(n.audiences) != 2 || n.owned != 0 {
		t.Errorf("%d entries, %d generations per audience after the frame", len(n.audiences), n.owned)
	}
}

// Scenario "Busy audience": a1 within its interval does not delay a2, and
// a1's trailing frame comes at the end of its interval.
func TestLiveAudienceRate(t *testing.T) {
	h, clock, a1, a2, _ := audienceHub(t)
	h.invalidateFor("x.pay", "a1")
	first := drain(h, a1)
	clock.advance(10 * time.Millisecond)
	h.invalidateFor("x.pay", "a1")
	if drain(h, a1) != nil {
		t.Fatal("a second frame within the interval")
	}
	h.invalidateFor("x.pay", "a2")
	if drain(h, a2) == nil {
		t.Fatal("a2 waited for a1's interval")
	}
	clock.advance(89 * time.Millisecond)
	if drain(h, a1) != nil {
		t.Fatal("a1's trailing frame before the interval's end")
	}
	clock.advance(time.Millisecond)
	trailing := drain(h, a1)
	if len(first) != 1 || len(trailing) != 1 || trailing[0].gen == first[0].gen {
		t.Errorf("a1's frames %v then %v", first, trailing)
	}
	clock.advance(time.Second)
	if drain(h, a1) != nil || drain(h, a2) != nil {
		t.Error("a frame after the trailing one")
	}
}

// A frame for everyone starts an audience's interval: an InvalidateFor
// right after it waits for the interval's end.
func TestLiveAudienceRateAfterAll(t *testing.T) {
	h, clock, a1, _, _ := audienceHub(t)
	h.invalidate("x.pay")
	drain(h, a1)
	clock.advance(10 * time.Millisecond)
	h.invalidateFor("x.pay", "a1")
	if frames := drain(h, a1); frames != nil {
		t.Fatalf("a second frame within 100 ms: %v", frames)
	}
	clock.advance(90 * time.Millisecond)
	if drain(h, a1) == nil {
		t.Error("no trailing frame at the interval's end")
	}
}

// A frame for everyone within an audience's interval stands in for its
// trailing frame.
func TestLiveAudienceTrailingAfterAll(t *testing.T) {
	h, clock, a1, _, _ := audienceHub(t)
	h.invalidateFor("x.pay", "a1")
	clock.advance(10 * time.Millisecond)
	h.invalidateFor("x.pay", "a1")
	drain(h, a1)
	h.invalidate("x.pay")
	drain(h, a1)
	clock.advance(time.Second)
	if frames := drain(h, a1); frames != nil {
		t.Errorf("a trailing frame after a frame for everyone: %v", frames)
	}
}

// Scenario "Bound reached": the name drops its generations per audience and
// draws a new one of its own without a frame; the invalidated audience's
// listeners still get theirs, and every page that connects with what it
// saw renders once.
func TestLiveAudienceBound(t *testing.T) {
	withMaxAudiences(t, 3)
	h, _, a1, a2, none := audienceHub(t)
	for _, a := range []string{"a1", "b", "c"} {
		h.invalidateFor("x.pay", a)
	}
	drain(h, a1)
	seenA1, seenShared := h.generationFor("x.pay", "a1"), h.generation("x.pay")
	h.invalidateFor("x.pay", "a2")
	frames := drain(h, a2)
	if len(frames) != 1 || frames[0].gen != h.generationFor("x.pay", "a2") {
		t.Errorf("a2's frames %v", frames)
	}
	if drain(h, a1) != nil || drain(h, none) != nil {
		t.Error("a frame to another audience")
	}
	h.mu.Lock()
	owned, entries := h.names["x.pay"].owned, len(h.names["x.pay"].audiences)
	h.mu.Unlock()
	if owned != 0 || entries != 2 || h.generation("x.pay") == seenShared {
		t.Errorf("%d generations per audience, %d entries kept, shared %d→%d", owned, entries, seenShared, h.generation("x.pay"))
	}
	for _, tc := range []struct {
		audience string
		seen     uint64
	}{{"a1", seenA1}, {"", seenShared}, {"b", seenShared}} {
		c := h.register(liveKept{shards: map[string]uint64{"x.pay": tc.seen}, audiences: map[string]string{"x.pay": tc.audience}})
		if drain(h, c) == nil {
			t.Errorf("a page of %q that connects later is not told", tc.audience)
		}
	}
}

// withMaxAudiences sets liveMaxAudiences for the rest of the test.
func withMaxAudiences(t *testing.T, n int) {
	old := liveMaxAudiences
	liveMaxAudiences = n
	t.Cleanup(func() { liveMaxAudiences = old })
}

// The bound counts per name: a name kept full makes no other name move,
// and two hits of the bound give unrelated generations, so a page that
// reads the shared generation cannot count the others' invalidations.
func TestLiveAudienceBoundUncountable(t *testing.T) {
	withMaxAudiences(t, 2)
	h, _ := fakeHub()
	h.invalidateFor("x.full", "1")
	h.invalidateFor("x.full", "2")
	shared := h.generation("x.n")
	for i := range 10 {
		h.invalidateFor("x.full", "top"+string(rune('a'+i)))
		h.invalidateFor("x.n", "v")
	}
	if h.generation("x.n") != shared {
		t.Error("a name moved for the bound of another name")
	}
	var hits []uint64
	for i := range 6 { // the bound is hit at the 3rd and the 6th
		h.invalidateFor("x.m", "w"+string(rune('a'+i)))
		hits = append(hits, h.generation("x.m"))
	}
	if d := int64(hits[5] - hits[2]); d >= -1000 && d <= 1000 {
		t.Errorf("two hits of the bound gave %d and %d", hits[2], hits[5])
	}
}

// The count of generations per audience of a name, on every path: made,
// cleared by a frame for everyone, dropped at the bound, kept by release.
func TestLiveAudienceOwned(t *testing.T) {
	withMaxAudiences(t, 2)
	h, _ := fakeHub()
	owned := func() int {
		h.mu.Lock()
		defer h.mu.Unlock()
		return h.name("x.pay").owned
	}
	if !h.acquire() {
		t.Fatal("acquire refused")
	}
	c := h.register(liveKept{shards: map[string]uint64{"x.pay": 0}, audiences: map[string]string{"x.pay": "a"}})
	h.invalidateFor("x.pay", "a")
	h.invalidateFor("x.pay", "b")
	if owned() != 2 {
		t.Errorf("made: %d", owned())
	}
	h.release(c)
	if owned() != 2 {
		t.Errorf("released: %d", owned())
	}
	h.invalidate("x.pay")
	if owned() != 0 {
		t.Errorf("cleared: %d", owned())
	}
	for _, a := range []string{"a", "b", "c"} {
		h.invalidateFor("x.pay", a)
	}
	if owned() != 0 {
		t.Errorf("dropped at the bound: %d", owned())
	}
}

// release empties the entries: no growth after many connections.
func TestLiveAudienceRelease(t *testing.T) {
	h, _ := fakeHub()
	for i := range 1000 {
		if !h.acquire() {
			t.Fatal("acquire refused")
		}
		c := h.register(liveKept{shards: map[string]uint64{"x.pay": 0, "x.b": 0}, audiences: map[string]string{"x.pay": string(rune('a' + i%26))}})
		drain(h, c)
		h.release(c)
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if n := len(h.names["x.pay"].audiences); n != 0 {
		t.Errorf("%d entries after every connection ended", n)
	}
	if n := len(h.names["x.pay"].conns) + len(h.names["x.b"].conns); n != 0 {
		t.Errorf("%d listeners after every connection ended", n)
	}
}

// Drawn generations reveal no order: two audiences invalidated one after the
// other get generations that are not neighbors.
func TestLiveAudienceRandom(t *testing.T) {
	h, _ := fakeHub()
	near := 0
	for i := range 100 {
		a, b := string(rune('a'+i%26))+"x", string(rune('a'+i%26))+"y"
		h.invalidateFor("x.pay", a)
		h.invalidateFor("x.pay", b)
		ga, gb := h.generationFor("x.pay", a), h.generationFor("x.pay", b)
		if d := int64(gb - ga); d >= -1000 && d <= 1000 {
			near++
		}
		h.invalidate("x.pay")
	}
	if near > 1 {
		t.Errorf("%d of 100 pairs of generations are within 1000 of each other", near)
	}
}

// InvalidateFor and Invalidate from many goroutines, with connections of
// audiences coming and going: run under the race detector.
func TestLiveAudienceConcurrent(t *testing.T) {
	h := newLiveHub(time.Now, func(d time.Duration, f func()) { time.AfterFunc(d, f) })
	var wg sync.WaitGroup
	for g := range 8 {
		audience := []string{"a1", "a2"}[g%2]
		wg.Go(func() {
			for i := range 200 {
				if i%10 == 0 {
					h.invalidate("x.pay")
				} else {
					h.invalidateFor("x.pay", audience)
				}
			}
		})
		wg.Go(func() {
			for range 50 {
				if h.acquire() {
					c := h.register(liveKept{shards: map[string]uint64{"x.pay": 0}, audiences: map[string]string{"x.pay": audience}})
					drain(h, c)
					h.release(c)
				}
			}
		})
	}
	wg.Wait()
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.conns != 0 {
		t.Errorf("%d connections counted after all ended", h.conns)
	}
}

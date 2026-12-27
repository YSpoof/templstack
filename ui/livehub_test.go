package ui

import (
	"encoding/json/v2"
	"os"
	"slices"
	"sync"
	"testing"
	"time"
)

// fakeClock is a hub's clock in tests: timers run when advance passes
// their time.
type fakeClock struct {
	mu     sync.Mutex
	now    time.Time
	timers []fakeTimer
}

type fakeTimer struct {
	at time.Time
	f  func()
}

func (c *fakeClock) time() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

func (c *fakeClock) afterFunc(d time.Duration, f func()) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.timers = append(c.timers, fakeTimer{c.now.Add(d), f})
}

// advance moves the clock by d, running each timer that comes due, in
// order of time.
func (c *fakeClock) advance(d time.Duration) {
	c.mu.Lock()
	end := c.now.Add(d)
	c.mu.Unlock()
	for {
		c.mu.Lock()
		next := -1
		for i, tm := range c.timers {
			if !tm.at.After(end) && (next < 0 || tm.at.Before(c.timers[next].at)) {
				next = i
			}
		}
		if next < 0 {
			c.now = end
			c.mu.Unlock()
			return
		}
		tm := c.timers[next]
		c.timers = append(c.timers[:next], c.timers[next+1:]...)
		c.now = tm.at
		c.mu.Unlock()
		tm.f()
	}
}

// fakeHub returns a hub on a fake clock.
func fakeHub() (*liveHub, *fakeClock) {
	clock := &fakeClock{now: time.Unix(1_000_000, 0)}
	return newLiveHub(clock.time, clock.afterFunc), clock
}

// generation returns the generation of the key name of h now, for pages
// without an audience.
func (h *liveHub) generation(name string) uint64 { return h.generationFor(name, "") }

// drain reads every frame marked for c, counting a wake as one write.
func drain(h *liveHub, c *liveConn) []liveRefresh {
	select {
	case <-c.wake:
		return h.take(c).refreshes
	default:
		return nil
	}
}

// Scenario "Burst": 10000 calls in one second write at most 11 frames, one
// after the last call; each frame is a generation the connection sees.
func TestLiveHubBurst(t *testing.T) {
	h, clock := fakeHub()
	c := h.register(liveKept{names: map[string]uint64{"tool.cards": h.generation("tool.cards")}})
	written := func() uint64 {
		h.mu.Lock()
		defer h.mu.Unlock()
		return h.names["tool.cards"].frames
	}
	start := written()
	var frames []liveRefresh
	var lastCall time.Time
	for range 10000 {
		lastCall = clock.time()
		h.invalidate("tool.cards")
		clock.advance(100 * time.Microsecond)
		frames = append(frames, drain(h, c)...)
	}
	clock.advance(time.Second)
	frames = append(frames, drain(h, c)...)
	if n := written() - start; n > 11 || n < 10 {
		t.Errorf("%d frames in one second", n)
	}
	if h.mu.Lock(); h.names["tool.cards"].last.Before(lastCall) {
		t.Error("no frame after the last call")
	}
	h.mu.Unlock()
	if len(frames) == 0 || frames[len(frames)-1].gen != h.generation("tool.cards") {
		t.Errorf("the connection's last frame %v is not the last generation %d", frames, h.generation("tool.cards"))
	}
	clock.advance(time.Second)
	if drain(h, c) != nil {
		t.Error("a frame after the trailing one")
	}
}

// The first call after a quiet interval writes at once.
func TestLiveHubFirstAtOnce(t *testing.T) {
	h, clock := fakeHub()
	before := h.generation("x.a")
	h.invalidate("x.a")
	if h.generation("x.a") == before {
		t.Fatal("the first call wrote no frame at once")
	}
	clock.advance(50 * time.Millisecond)
	h.invalidate("x.a")
	second := h.generation("x.a")
	clock.advance(49 * time.Millisecond)
	if h.generation("x.a") != second {
		t.Fatal("a frame before the interval's end")
	}
	clock.advance(time.Millisecond)
	if h.generation("x.a") == second {
		t.Fatal("no trailing frame at the interval's end")
	}
	clock.advance(time.Second)
	third := h.generation("x.a")
	h.invalidate("x.a")
	if h.generation("x.a") == third {
		t.Error("a call after a quiet interval waited")
	}
}

// A timer that has not run, maybe of another clock, holds no frame back: a
// call after the interval's end writes at once and the late timer then
// nothing; a last frame in the caller's future counts as long ago.
func TestLiveHubOtherClock(t *testing.T) {
	h, clock := fakeHub()
	h.invalidate("x.a")
	clock.advance(50 * time.Millisecond)
	h.invalidate("x.a") // a trailing frame at 100 ms
	clock.mu.Lock()
	late := clock.timers
	clock.timers, clock.now = nil, clock.now.Add(time.Second)
	clock.mu.Unlock()
	before := h.generation("x.a")
	h.invalidate("x.a")
	after := h.generation("x.a")
	if after == before {
		t.Fatal("a call after the interval waited for a timer that has not run")
	}
	late[0].f()
	if h.generation("x.a") != after {
		t.Error("a replaced timer wrote a frame")
	}
	clock.mu.Lock()
	clock.now = clock.now.Add(-time.Hour)
	clock.mu.Unlock()
	h.invalidate("x.a")
	if h.generation("x.a") == after {
		t.Error("a last frame in the caller's future held the call back")
	}
}

// Scenario "Frame moves the generation", also with no connection; a frame
// of one name leaves the others.
func TestLiveHubGeneration(t *testing.T) {
	h, _ := fakeHub()
	a, b := h.generation("x.a"), h.generation("x.b")
	h.invalidate("x.a")
	if h.generation("x.a") == a || h.generation("x.b") != b {
		t.Errorf("generations %d→%d, %d→%d", a, h.generation("x.a"), b, h.generation("x.b"))
	}
	if g := h.generation("x.a"); g > liveGenMax {
		t.Errorf("generation %d beyond 2^53-1", g)
	}
}

// Scenario "Restart": two processes start with other generations, random
// like every generation, never 0.
func TestLiveHubRestart(t *testing.T) {
	one, _ := fakeHub()
	two, _ := fakeHub()
	if g := one.generation("tool.cards"); g == two.generation("tool.cards") || g == 0 || g > liveGenMax {
		t.Errorf("two processes give %d and %d", g, two.generation("tool.cards"))
	}
}

// Scenario "Slow client": a connection that never takes its frames does
// not hold Invalidate or the other connections.
func TestLiveHubSlowClient(t *testing.T) {
	h, clock := fakeHub()
	slow := h.register(liveKept{names: map[string]uint64{"x.a": 0}})
	fast := h.register(liveKept{names: map[string]uint64{"x.a": 0}})
	drain(h, slow)
	drain(h, fast)
	got := 0
	done := make(chan struct{})
	go func() {
		defer close(done)
		for range 100 {
			h.invalidate("x.a")
			clock.advance(time.Second)
			if drain(h, fast) != nil {
				got++
			}
		}
	}()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("Invalidate waited for a connection")
	}
	if got != 100 {
		t.Errorf("the other connection got %d frames, want 100", got)
	}
	if len(slow.pending) != 1 {
		t.Errorf("the slow connection holds %d names", len(slow.pending))
	}
}

// Registration marks the names whose generation moved since the page saw
// it, and only those; a released connection gets nothing more.
func TestLiveHubRegister(t *testing.T) {
	h, _ := fakeHub()
	seen := h.generation("x.a")
	h.invalidate("x.a")
	c := h.register(liveKept{names: map[string]uint64{"x.a": seen, "x.b": h.generation("x.b")}})
	frames := drain(h, c)
	if len(frames) != 1 || frames[0].name != "x.a" || frames[0].gen != h.generation("x.a") {
		t.Errorf("frames at registration: %v", frames)
	}
	if !h.acquire() {
		t.Fatal("acquire refused")
	}
	h.release(c)
	h.invalidate("x.b")
	if drain(h, c) != nil {
		t.Error("a released connection was marked")
	}
}

// The total count: liveMaxConns connections, then none until one ends.
func TestLiveHubCount(t *testing.T) {
	h, _ := fakeHub()
	for range liveMaxConns {
		if !h.acquire() {
			t.Fatal("refused below the limit")
		}
	}
	if h.acquire() {
		t.Fatal("accepted beyond the limit")
	}
	h.release(nil)
	if !h.acquire() {
		t.Error("refused after a release")
	}
}

// Invalidate from many goroutines at once, with connections coming and
// going: run under the race detector.
func TestLiveHubConcurrent(t *testing.T) {
	h := newLiveHub(time.Now, func(d time.Duration, f func()) { time.AfterFunc(d, f) })
	var wg sync.WaitGroup
	for g := range 8 {
		wg.Go(func() {
			for i := range 200 {
				h.invalidate([]string{"x.a", "x.b"}[(g+i)%2])
			}
		})
		wg.Go(func() {
			for range 50 {
				if h.acquire() {
					c := h.register(liveKept{names: map[string]uint64{"x.a": 0, "x.b": 0}})
					drain(h, c)
					h.release(c)
				}
			}
		})
	}
	wg.Wait()
	if h.conns != 0 {
		t.Errorf("%d connections counted after all ended", h.conns)
	}
}

// The frames of a live connection are those of browser/testdata/shards.json,
// ping and shutdown spelled as a stream's (procedures.json).
func TestLiveFrames(t *testing.T) {
	var table struct {
		LiveFrames []string `json:"liveFrames"`
		Limits     struct {
			LiveQueued  int `json:"liveQueued"`
			LiveStreams int `json:"liveStreams"`
		} `json:"limits"`
	}
	data, err := os.ReadFile("../browser/testdata/shards.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &table); err != nil {
		t.Fatal(err)
	}
	if want := []string{liveFrameOpen, liveFrameRefresh, liveFrameEvent, liveFrameNames, liveFrameResource, frameAttach, frameValue, frameEnd, frameFail, framePing, liveFrameReconnect, frameShutdown}; !slices.Equal(table.LiveFrames, want) {
		t.Errorf("live frames: the table %v, the server %v", table.LiveFrames, want)
	}
	if table.Limits.LiveQueued != liveMaxQueued || table.Limits.LiveStreams != liveMaxStreams {
		t.Errorf("queued events, attached streams: the table %+v, the server %d, %d", table.Limits, liveMaxQueued, liveMaxStreams)
	}
	streams := readProcedures(t).StreamFrames
	for _, kind := range []string{framePing, frameShutdown} {
		if !slices.Contains(streams, kind) {
			t.Errorf("%s is not a stream frame of the shared table %v", kind, streams)
		}
	}
}

// register makes a connection that kept k, as serveLive does: begun before
// its checks, opened after them.
func (h *liveHub) register(k liveKept) *liveConn {
	c := h.begin(k.session)
	h.open(c, k)
	return c
}

package ui

import (
	"slices"
	"testing"
	"time"

	"github.com/a-h/templ"
	"github.com/yspoof/templstack/internal/render"
)

// A live resource and a live shard of the same name, a live resource with
// an Audience and a Reconnect bound, and one that is not live.
var (
	liveResSame     = NewResource0("uiLiveResTest.same", func(cx *Cx) (int, error) { return 1, nil }, Live())
	liveShardSame   = NewShard0("uiLiveResTest.same", func() templ.Component { return text("<p>same</p>") }, Live())
	liveResAudience = NewResource1("uiLiveResTest.mine", func(cx *Cx, n int) (int, error) { return n, nil },
		Debounce(300*time.Millisecond), Live(Audience(testAccountOf), Reconnect(2*time.Second)))
	liveResPlain = NewResource0("uiLiveResTest.plain", func(cx *Cx) (int, error) { return 0, nil })
)

// The words of a live resource's capture: live after debounce.
func TestLiveResourceWords(t *testing.T) {
	for _, c := range []struct {
		it   any
		want []string
	}{{liveResSame, []string{"live"}}, {liveResAudience, []string{"debounce=300", "live"}}, {liveResPlain, nil}} {
		if _, words, _ := render.ResourceOf(c.it); !slices.Equal(words, c.want) {
			t.Errorf("words %v, want %v", words, c.want)
		}
	}
	if _, ok := lookupLiveResource("uiLiveResTest.plain"); ok {
		t.Error("a resource without Live is live")
	}
}

// listening registers a connection of the program's hub that kept key for
// audience, "" for none, released when the test ends.
func listening(t *testing.T, key, audience string) *liveConn {
	t.Helper()
	k := liveKept{names: map[string]uint64{key: hub.generationFor(key, audience)}, audiences: map[string]string{}}
	if audience != "" {
		k.audiences[key] = audience
	}
	hub.acquire()
	c := hub.register(k)
	t.Cleanup(func() { hub.release(c) })
	return c
}

// A resource and a shard of the same name are invalidated apart: each call
// marks the listeners of its own kind only, under its own key.
func TestLiveResourceInvalidateApart(t *testing.T) {
	res := listening(t, liveResourceKey("uiLiveResTest.same"), "")
	shard := listening(t, "uiLiveResTest.same", "")
	Invalidate(liveResSame)
	if got := drain(hub, res); len(got) != 1 || got[0].name != "@uiLiveResTest.same" || got[0].gen != hub.generation(liveResourceKey("uiLiveResTest.same")) {
		t.Errorf("the resource's listener got %v", got)
	}
	if got := drain(hub, shard); got != nil {
		t.Errorf("the shard's listener got %v for the resource", got)
	}
	Invalidate(liveShardSame)
	if got := drain(hub, shard); len(got) != 1 || got[0].name != "uiLiveResTest.same" {
		t.Errorf("the shard's listener got %v", got)
	}
	if got := drain(hub, res); got != nil {
		t.Errorf("the resource's listener got %v for the shard", got)
	}
}

// InvalidateFor reaches only the pages of its audience.
func TestLiveResourceInvalidateFor(t *testing.T) {
	key := liveResourceKey("uiLiveResTest.mine")
	a1, a2, none := listening(t, key, "a1"), listening(t, key, "a2"), listening(t, key, "")
	InvalidateFor(liveResAudience, "a1")
	if got := drain(hub, a1); len(got) != 1 || got[0].gen != hub.generationFor(key, "a1") {
		t.Errorf("a1 got %v", got)
	}
	if drain(hub, a2) != nil || drain(hub, none) != nil {
		t.Error("another audience, or a page without one, was marked")
	}
}

// The rate rule holds per key: a shard and a resource of one name each
// frame at once in the same instant, and a burst of one is held to one
// trailing frame.
func TestLiveResourceRatePerKey(t *testing.T) {
	h, clock := fakeHub()
	res := h.register(liveKept{names: map[string]uint64{liveResourceKey("x.a"): h.generation(liveResourceKey("x.a"))}})
	shard := h.register(liveKept{names: map[string]uint64{"x.a": h.generation("x.a")}})
	h.invalidate(liveResourceKey("x.a"))
	h.invalidate("x.a")
	if len(drain(h, res)) != 1 || len(drain(h, shard)) != 1 {
		t.Fatal("a key's first frame waited for the other's")
	}
	h.invalidate(liveResourceKey("x.a"))
	h.invalidate(liveResourceKey("x.a"))
	if got := drain(h, res); got != nil {
		t.Errorf("a frame within 100 ms: %v", got)
	}
	clock.advance(liveFrameEvery)
	if got := drain(h, res); len(got) != 1 || got[0].gen != h.generation(liveResourceKey("x.a")) {
		t.Errorf("the trailing frame %v", got)
	}
	if got := drain(h, shard); got != nil {
		t.Errorf("the shard got %v", got)
	}
}

// A resource's Reconnect bound is the open frame's for its key only.
func TestLiveResourceReconnectBound(t *testing.T) {
	if got := reconnectBound([]string{liveResourceKey("uiLiveResTest.mine")}, nil); got != 2000 {
		t.Errorf("the resource's bound %d", got)
	}
	if got := reconnectBound([]string{"uiLiveResTest.mine"}, nil); got != reconnectMax.Milliseconds() {
		t.Errorf("a shard's key took the resource's bound: %d", got)
	}
}

// Invalidate of a resource that is not live, and InvalidateFor of one
// without an Audience, are mistakes reported as for a shard.
func TestLiveResourceMisuse(t *testing.T) {
	setDev(t, true)
	mustPanic(t, "not live", func() { Invalidate(liveResPlain) }, `resource "uiLiveResTest.plain" is not live`, "ui.Live")
	mustPanic(t, "not live, for", func() { InvalidateFor(liveResPlain, "a1") }, `resource "uiLiveResTest.plain" is not live`)
	mustPanic(t, "no audience", func() { InvalidateFor(liveResSame, "a1") }, `resource "uiLiveResTest.same" has no audience`)
	mustPanic(t, "empty audience", func() { InvalidateFor(liveResAudience, "") }, `the audience for resource "uiLiveResTest.mine" is empty`)
}

// splitKeys parts keys by kind, in order, and never returns nil.
func TestLiveResourceSplitKeys(t *testing.T) {
	shards, resources := splitKeys([]string{"a", "@b", "c", "@d"})
	if !slices.Equal(shards, []string{"a", "c"}) || !slices.Equal(resources, []string{"b", "d"}) {
		t.Errorf("%v %v", shards, resources)
	}
	if shards, resources := splitKeys(nil); shards == nil || resources == nil {
		t.Error("nil lists")
	}
}

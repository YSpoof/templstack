package ui

import (
	"crypto/rand"
	"encoding/binary"
	"maps"
	"slices"
	"sync"
	"time"
)

// The registry of live shards and their connections (design decisions 4, 7
// and 8 of add-live-shards, 1, 2, 4 and 5 of add-live-audience): per name
// the generation, the rate state and the audiences; per
// connection the names it kept, the audience of each, and the names marked
// since it last wrote. Nothing here writes to a connection or waits for one:
// Invalidate marks names and wakes the connection's own goroutine.

const (
	// liveFrameEvery is the least time between two frames of one shard, or
	// of one audience of a shard.
	liveFrameEvery = 100 * time.Millisecond
	// liveMaxConns is how many live connections a program holds at most.
	liveMaxConns = 1000
)

// liveMaxAudiences is how many generations of its audiences a live shard
// keeps at most; a variable for tests.
var liveMaxAudiences = 100_000

// liveHub is the program's registry. now and afterFunc are the clock, a
// fake one in tests.
type liveHub struct {
	mu        sync.Mutex
	names     map[string]*liveName
	conns     int // open connections, counted before their checks
	now       func() time.Time
	afterFunc func(d time.Duration, f func())
}

// liveAudience is a set of listeners of a live shard: those of one
// audience, or the shard's own, without an audience. gen is its
// generation, 0 for an audience without one of its own, whose pages have
// the shard's; last and frames are the time of its last frame and the
// count of its frames, for the rate rule.
type liveAudience struct {
	gen    uint64
	last   time.Time
	frames uint64
	conns  map[*liveConn]struct{}
}

// liveName is the state of one live shard: its own listeners and
// generation, and its audiences, of which owned have a generation of their
// own. An audience exists while it has listeners or a generation; release
// and the frames for everyone delete it.
type liveName struct {
	liveAudience
	audiences map[string]*liveAudience
	owned     int
}

// liveConn is a connection's side of the registry: the names marked since
// it last wrote, and a one-slot channel that wakes its goroutine.
type liveConn struct {
	names     []string          // the names it kept
	audiences map[string]string // the audience of each kept name, "" for none
	pending   map[string]bool
	wake      chan struct{}
}

// hub is the program's registry.
var hub = newLiveHub(time.Now, func(d time.Duration, f func()) { time.AfterFunc(d, f) })

func newLiveHub(now func() time.Time, afterFunc func(time.Duration, func())) *liveHub {
	return &liveHub{names: map[string]*liveName{}, now: now, afterFunc: afterFunc}
}

// newGeneration returns a random generation from 1 to 2^53 - 1, which JSON
// and JavaScript hold exactly, other than those of avoid. Every generation
// is random, a shard's own and an audience's alike: no order or gap between
// two tells anything, about a restart or about the other audiences.
func newGeneration(avoid ...uint64) uint64 {
	for {
		var b [8]byte
		_, _ = rand.Read(b[:]) // never fails
		if g := binary.LittleEndian.Uint64(b[:]) & liveGenMax; g != 0 && !slices.Contains(avoid, g) {
			return g
		}
	}
}

// name returns the state of name, made on first use. The caller holds mu.
func (h *liveHub) name(name string) *liveName {
	n := h.names[name]
	if n == nil {
		n = &liveName{liveAudience: liveAudience{gen: newGeneration(), conns: map[*liveConn]struct{}{}}, audiences: map[string]*liveAudience{}}
		h.names[name] = n
	}
	return n
}

// audience returns the state of audience of n, made on first use.
func (n *liveName) audience(audience string) *liveAudience {
	a := n.audiences[audience]
	if a == nil {
		a = &liveAudience{conns: map[*liveConn]struct{}{}}
		n.audiences[audience] = a
	}
	return a
}

// generation returns the generation of live shard name now.
func (h *liveHub) generation(name string) uint64 { return h.generationFor(name, "") }

// generationFor returns the generation of live shard name for the pages of
// audience now: the audience's own, else the name's.
func (h *liveHub) generationFor(name, audience string) uint64 {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.name(name).generationFor(audience)
}

func (n *liveName) generationFor(audience string) uint64 {
	if a := n.audiences[audience]; a != nil && a.gen != 0 {
		return a.gen
	}
	return n.gen
}

// rate applies the rate rule to the listeners of a: frame at once when
// their last frame is older than liveFrameEvery, else one trailing frame at
// the end of the interval, which a later call within it joins. The caller
// holds mu.
//
// The rule holds for each clock alone: a testing/synctest bubble has its
// own, which starts in 2000 and whose timers never run once the bubble
// ended. So a last frame in the caller's future counts as long ago, and
// each call within the interval arms its own timer, and only the first to
// run writes the frame: a timer of another clock, maybe never to run, holds
// no frame back.
func (h *liveHub) rate(a *liveAudience, frame func()) {
	since := h.now().Sub(a.last)
	if a.last.IsZero() || since < 0 || since >= liveFrameEvery {
		frame()
		return
	}
	frames := a.frames
	h.afterFunc(liveFrameEvery-since, func() {
		h.mu.Lock()
		defer h.mu.Unlock()
		if a.frames == frames { // no frame reached them since this call
			frame()
		}
	})
}

// invalidate frames name for everyone, by the rate rule.
func (h *liveHub) invalidate(name string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	n := h.name(name)
	h.rate(&n.liveAudience, func() { h.frame(n, name) })
}

// invalidateFor frames name for the listeners of audience, by the rate
// rule of that audience. A trailing frame for an audience deleted
// meanwhile, its listeners gone, makes it again with a generation, so a
// page of it that connects later renders.
func (h *liveHub) invalidateFor(name, audience string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	n := h.name(name)
	h.rate(n.audience(audience), func() { h.frameFor(n, name, audience) })
}

// frame gives name, n, a new generation and marks it on every connection
// that kept it, whatever its audience; the generations of the audiences
// are dropped. The caller holds mu.
func (h *liveHub) frame(n *liveName, name string) {
	n.gen = newGeneration(n.gen)
	h.mark(&n.liveAudience, name)
	for _, a := range n.audiences {
		h.mark(a, name)
	}
	n.drop()
}

// frameFor gives audience of name, n, a new generation and marks it on the
// connections of that audience. At liveMaxAudiences, n drops the
// generations of its audiences and draws a new one of its own without
// marking anyone: every page of n then renders once at its next connect,
// and the listeners of audience are marked with the name's new generation.
// The caller holds mu.
func (h *liveHub) frameFor(n *liveName, name, audience string) {
	a := n.audience(audience)
	switch {
	case a.gen != 0:
		a.gen = newGeneration(a.gen, n.gen)
	case n.owned < liveMaxAudiences:
		n.owned++
		a.gen = newGeneration(n.gen)
	default:
		n.drop()
		n.gen = newGeneration(n.gen)
		a = n.audiences[audience] // nil when dropped: no listener to tell
	}
	if a != nil {
		h.mark(a, name)
	}
}

// mark notes a frame of name for the listeners of a. The caller holds mu.
func (h *liveHub) mark(a *liveAudience, name string) {
	a.last = h.now()
	a.frames++
	for c := range a.conns {
		c.mark(name)
	}
}

// drop clears the generations of the audiences of n and deletes those
// left without listeners.
func (n *liveName) drop() {
	for key, a := range n.audiences {
		a.gen = 0
		if len(a.conns) == 0 {
			delete(n.audiences, key)
		}
	}
	n.owned = 0
}

// mark notes name for the connection's goroutine and wakes it, never
// waiting. The caller holds the hub's mu.
func (c *liveConn) mark(name string) {
	c.pending[name] = true
	select {
	case c.wake <- struct{}{}:
	default: // awake already: it takes every pending name
	}
}

// acquire counts a new connection and reports false when the program holds
// liveMaxConns already.
func (h *liveHub) acquire() bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.conns >= liveMaxConns {
		return false
	}
	h.conns++
	return true
}

// release ends a connection acquire counted, and its registration: an
// audience left without listeners nor a generation of its own is deleted.
func (h *liveHub) release(c *liveConn) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.conns--
	if c == nil {
		return
	}
	for _, name := range c.names {
		n := h.names[name]
		audience := c.audiences[name]
		if audience == "" {
			delete(n.conns, c)
			continue
		}
		a := n.audiences[audience]
		delete(a.conns, c)
		if len(a.conns) == 0 && a.gen == 0 {
			delete(n.audiences, audience)
		}
	}
}

// register makes a connection that kept names, sent with the generation
// the page saw of each, for the audience of each in audiences (none when
// absent); the names whose generation for that audience moved since are
// marked at once, so they follow the open frame.
func (h *liveHub) register(kept map[string]uint64, audiences map[string]string) *liveConn {
	c := &liveConn{names: slices.Sorted(maps.Keys(kept)), audiences: audiences, pending: map[string]bool{}, wake: make(chan struct{}, 1)}
	h.mu.Lock()
	defer h.mu.Unlock()
	for name, seen := range kept {
		n := h.name(name)
		audience := audiences[name]
		if audience == "" {
			n.conns[c] = struct{}{}
		} else {
			n.audience(audience).conns[c] = struct{}{}
		}
		if n.generationFor(audience) != seen {
			c.mark(name)
		}
	}
	return c
}

// liveRefresh is one refresh frame: a name and its generation.
type liveRefresh struct {
	name string
	gen  uint64
}

// take returns the names marked for c, in order, with their generations
// for c's audiences now, and clears them.
func (h *liveHub) take(c *liveConn) []liveRefresh {
	h.mu.Lock()
	defer h.mu.Unlock()
	out := make([]liveRefresh, 0, len(c.pending))
	for _, name := range slices.Sorted(maps.Keys(c.pending)) {
		out = append(out, liveRefresh{name, h.name(name).generationFor(c.audiences[name])})
		delete(c.pending, name)
	}
	return out
}

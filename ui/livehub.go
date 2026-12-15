package ui

import (
	"maps"
	"math/rand/v2"
	"slices"
	"sync"
	"time"
)

// The registry of live shards and their connections (design decisions 4, 7
// and 8 of add-live-shards): per name the generation, the time of the last
// frame; per connection the names it kept and
// the names marked since it last wrote. Nothing here writes to a
// connection or waits for one: Invalidate marks names and wakes the
// connection's own goroutine.

const (
	// liveFrameEvery is the least time between two frames of one shard.
	liveFrameEvery = 100 * time.Millisecond
	// liveMaxConns is how many live connections a program holds at most.
	liveMaxConns = 1000
	// liveEpochBits is the size of a generation's random epoch; the frame
	// counter takes the 32 bits below it, so a generation stays below
	// 2^53, which JSON and JavaScript hold exactly.
	liveEpochBits = 21
)

// liveHub is the program's registry. now and afterFunc are the clock, a
// fake one in tests.
type liveHub struct {
	mu sync.Mutex
	// epoch and counter are where every live shard starts: both random
	// per process, so pages of an earlier process carry other generations
	// but with a chance of 2^-53.
	epoch     uint64
	counter   uint32
	names     map[string]*liveName
	conns     int // open connections, counted before their checks
	now       func() time.Time
	afterFunc func(d time.Duration, f func())
}

// liveName is the state of one live shard.
type liveName struct {
	epoch   uint64
	counter uint32 // the frame counter, from the hub's random start
	last    time.Time
	conns   map[*liveConn]struct{}
}

// liveConn is a connection's side of the registry: the names marked since
// it last wrote, and a one-slot channel that wakes its goroutine.
type liveConn struct {
	names   []string // the names it kept
	pending map[string]bool
	wake    chan struct{}
}

// hub is the program's registry.
var hub = newLiveHub(time.Now, func(d time.Duration, f func()) { time.AfterFunc(d, f) })

func newLiveHub(now func() time.Time, afterFunc func(time.Duration, func())) *liveHub {
	return &liveHub{epoch: newEpoch(1 << liveEpochBits), counter: rand.Uint32(), names: map[string]*liveName{}, now: now, afterFunc: afterFunc}
}

// newEpoch returns a random epoch other than old; 1<<liveEpochBits is
// none.
func newEpoch(old uint64) uint64 {
	for {
		if e := rand.Uint64N(1 << liveEpochBits); e != old {
			return e
		}
	}
}

// name returns the state of name, made on first use. The caller holds mu.
func (h *liveHub) name(name string) *liveName {
	n := h.names[name]
	if n == nil {
		n = &liveName{epoch: h.epoch, counter: h.counter, conns: map[*liveConn]struct{}{}}
		h.names[name] = n
	}
	return n
}

// generation returns the generation of live shard name now.
func (h *liveHub) generation(name string) uint64 {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.name(name).generation()
}

func (n *liveName) generation() uint64 { return n.epoch<<32 | uint64(n.counter) }

// invalidate applies the rate rule to name: a frame at once when the last
// one is older than liveFrameEvery, else one trailing frame at the end of
// the interval, which a later call within it joins.
//
// The rule holds for each clock alone: a testing/synctest bubble has its
// own, which starts in 2000 and whose timers never run once the bubble
// ended. So a last frame in the caller's future counts as long ago, and
// each call within the interval arms its own timer, and only the first to
// run writes the frame: a timer of another clock, maybe never to run, holds
// no frame back.
func (h *liveHub) invalidate(name string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	n := h.name(name)
	since := h.now().Sub(n.last)
	if n.last.IsZero() || since < 0 || since >= liveFrameEvery {
		h.frame(n, name)
		return
	}
	gen := n.generation()
	h.afterFunc(liveFrameEvery-since, func() {
		h.mu.Lock()
		defer h.mu.Unlock()
		if n.generation() == gen { // no frame since this call
			h.frame(n, name)
		}
	})
}

// frame moves the generation of name, n, and marks it on every connection
// that kept it. The caller holds mu.
func (h *liveHub) frame(n *liveName, name string) {
	n.last = h.now()
	if n.counter++; n.counter == 0 {
		n.epoch = newEpoch(n.epoch)
	}
	for c := range n.conns {
		c.mark(name)
	}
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

// release ends a connection acquire counted, and its registration.
func (h *liveHub) release(c *liveConn) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.conns--
	if c == nil {
		return
	}
	for _, name := range c.names {
		delete(h.names[name].conns, c)
	}
}

// register makes a connection that kept names, sent with the generation
// the page saw of each; the names whose generation moved since are marked
// at once, so they follow the open frame.
func (h *liveHub) register(kept map[string]uint64) *liveConn {
	c := &liveConn{names: slices.Sorted(maps.Keys(kept)), pending: map[string]bool{}, wake: make(chan struct{}, 1)}
	h.mu.Lock()
	defer h.mu.Unlock()
	for name, seen := range kept {
		n := h.name(name)
		n.conns[c] = struct{}{}
		if n.generation() != seen {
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
// now, and clears them.
func (h *liveHub) take(c *liveConn) []liveRefresh {
	h.mu.Lock()
	defer h.mu.Unlock()
	out := make([]liveRefresh, 0, len(c.pending))
	for _, name := range slices.Sorted(maps.Keys(c.pending)) {
		out = append(out, liveRefresh{name, h.name(name).generation()})
		delete(c.pending, name)
	}
	return out
}

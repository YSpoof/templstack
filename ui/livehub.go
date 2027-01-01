package ui

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/binary"
	"log/slog"
	"maps"
	"slices"
	"sync"
	"time"
)

// The registry of live shards and their connections (design decisions 4, 7
// and 8 of add-live-shards, 1, 2, 4 and 5 of add-live-audience), and of live
// resources, each under its key (liveResourceKey), a name as any other
// here: per name the generation, the rate state and the audiences; per
// connection the names it kept, the audience of each, and the names marked
// since it last wrote. Nothing here writes to a connection or waits for one:
// Invalidate marks names and wakes the connection's own goroutine.

const (
	// liveFrameEvery is the least time between two frames of one shard, or
	// of one audience of a shard.
	liveFrameEvery = 100 * time.Millisecond
	// liveMaxConns is how many live connections a program holds at most.
	liveMaxConns = 1000
	// liveMaxQueued is how many frames of server events wait for a
	// connection's goroutine at most; one more ends the connection as lost.
	liveMaxQueued = 64
)

// liveMaxAudiences is how many generations of its audiences a live shard
// keeps at most; a variable for tests.
var liveMaxAudiences = 100_000

// liveHub is the program's registry. now and afterFunc are the clock, a
// fake one in tests.
type liveHub struct {
	mu        sync.Mutex
	names     map[string]*liveName
	conns     int                               // open connections, counted before their checks
	byID      map[string]*liveConn              // registered connections by id
	bySession map[string]map[*liveConn]struct{} // connections, registered or at their checks (begin), by their session, none for ""
	events    map[string]*liveListeners         // the listeners of each server event that has any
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

// liveListeners are the connections that kept a server event: those
// without an audience, and those of each audience.
type liveListeners struct {
	all       map[*liveConn]struct{}
	audiences map[string]map[*liveConn]struct{}
}

// liveConn is a connection's side of the registry: its id, its session and
// those whose end ends it, its writer and attached streams, the names marked
// since it last wrote, the frames of server events queued, the cause it is
// to end with, and a one-slot channel that wakes its goroutine.
type liveConn struct {
	id        string                        // 22 characters of base64url, 16 random bytes
	session   string                        // the id of the session its answer left the browser with, before open the one its request carried, "" for none
	bound     []string                      // the sessions whose end ends it: the one its request carried and those its checks started
	released  bool                          // it left the hub: nothing lists it again
	listed    int                           // the names its request listed, kept or not
	w         *liveWriter                   // where its frames go, attached streams' too
	streams   map[uint32]context.CancelFunc // the attached streams, each with what stops it
	names     []string                      // the names it kept
	audiences map[string]string             // the audience of each kept name, "" for none
	events    map[string]string             // the server events it kept, with the audience of each, "" for none
	pending   map[string]bool
	queue     [][]byte // event frames, at most liveMaxQueued
	kick      string   // the cause it ends with when it wakes: reconnect or lost, or "" to run on
	wake      chan struct{}
	next      *liveKept // the names an update kept, applied when its goroutine wakes (livenames.go)
	checking  bool      // an update of its names is checked: one at a time
	// withResources: the body of its last open or update listed resources,
	// which its open and names frames then name (keptFrame).
	withResources bool
}

// hub is the program's registry.
var hub = newLiveHub(time.Now, func(d time.Duration, f func()) { time.AfterFunc(d, f) })

func newLiveHub(now func() time.Time, afterFunc func(time.Duration, func())) *liveHub {
	return &liveHub{names: map[string]*liveName{}, byID: map[string]*liveConn{}, bySession: map[string]map[*liveConn]struct{}{},
		events: map[string]*liveListeners{}, now: now, afterFunc: afterFunc}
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
	c.wakeUp()
}

// wakeUp wakes the connection's goroutine, never waiting. The caller holds
// the hub's mu.
func (c *liveConn) wakeUp() {
	select {
	case c.wake <- struct{}{}:
	default: // awake already: it takes everything pending
	}
}

// end has the connection end with cause when its goroutine wakes, unless a
// cause was set before. The caller holds the hub's mu.
func (c *liveConn) end(cause string) {
	if c.kick == "" {
		c.kick = cause
	}
	c.wakeUp()
}

// ending reports whether c is to end when its goroutine wakes (end).
func (h *liveHub) ending(c *liveConn) bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	return c.kick != ""
}

// emit queues the frame of the server event name with detail for its
// listeners: of audience, or every one for "". The frame is encoded once;
// nothing waits for a connection. A connection whose queue is full ends as
// lost: its page connects again, and the events meanwhile are lost, as for
// any page that was not connected.
func (h *liveHub) emit(name, audience, detail string) {
	if full := h.queue(name, audience, liveFrame(liveFrameEvent, name, detail)); full > 0 {
		slog.Debug("ui: live connections ended: their queue of events was full", "connections", full, "limit", liveMaxQueued)
	}
}

// queue queues frame, the event name's, for its listeners of audience, or
// every one for "", and returns how many connections it ended as lost.
func (h *liveHub) queue(name, audience string, frame []byte) (full int) {
	h.mu.Lock()
	defer h.mu.Unlock()
	l := h.events[name]
	if l == nil {
		return 0
	}
	sets := []map[*liveConn]struct{}{l.audiences[audience]}
	if audience == "" {
		sets = append(slices.Collect(maps.Values(l.audiences)), l.all)
	}
	for _, set := range sets {
		for c := range set {
			if !c.send(frame) {
				full++
			}
		}
	}
	return full
}

// send queues frame for the connection's goroutine and wakes it, or ends
// the connection as lost when its queue is full, and reports false then. A
// connection that is to end takes no more. The caller holds the hub's mu.
func (c *liveConn) send(frame []byte) bool {
	switch {
	case c.kick != "":
	case len(c.queue) == liveMaxQueued:
		c.end("lost")
		return false
	default:
		c.queue = append(c.queue, frame)
		c.wakeUp()
	}
	return true
}

// sessionEnded ends with ["reconnect"] every connection whose request
// carried the session id or whose checks started it, which an answer just
// started anew or ended, or EndSessions named: the audience and the access
// each kept were the old session's. "" ends none.
func (h *liveHub) sessionEnded(id string) {
	if id == "" {
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	for c := range h.bySession[id] {
		c.end(liveFrameReconnect)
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

// release ends a connection acquire counted, nil for one counted alone,
// and its registration: an audience left without listeners nor a
// generation of its own is deleted.
func (h *liveHub) release(c *liveConn) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.conns--
	if c == nil {
		return
	}
	delete(h.byID, c.id)
	for _, stop := range c.streams { // each frees its id when it ends
		stop()
	}
	for name, audience := range c.events {
		h.dropEvent(c, name, audience)
	}
	h.unbindSessions(c)
	c.released = true
	for _, name := range c.names {
		h.dropName(c, name, c.audiences[name])
	}
}

// addName makes c a listener of name, a live shard's or the key of a live
// resource, for audience, "" for none. The caller holds mu.
func (h *liveHub) addName(c *liveConn, name, audience string) {
	n := h.name(name)
	if audience == "" {
		n.conns[c] = struct{}{}
		return
	}
	n.audience(audience).conns[c] = struct{}{}
}

// dropName ends c's listening to name for audience: an
// audience left without listeners nor a generation of its own is deleted.
// The caller holds mu.
func (h *liveHub) dropName(c *liveConn, name, audience string) {
	n := h.names[name]
	if audience == "" {
		delete(n.conns, c)
		return
	}
	a := n.audiences[audience]
	delete(a.conns, c)
	if len(a.conns) == 0 && a.gen == 0 {
		delete(n.audiences, audience)
	}
}

// addEvent makes c a listener of the server event name for audience, ""
// for none. The caller holds mu.
func (h *liveHub) addEvent(c *liveConn, name, audience string) {
	l := h.events[name]
	if l == nil {
		l = &liveListeners{all: map[*liveConn]struct{}{}, audiences: map[string]map[*liveConn]struct{}{}}
		h.events[name] = l
	}
	if audience == "" {
		l.all[c] = struct{}{}
		return
	}
	if l.audiences[audience] == nil {
		l.audiences[audience] = map[*liveConn]struct{}{}
	}
	l.audiences[audience][c] = struct{}{}
}

// dropEvent ends c's listening to the server event name for audience;
// sets and events left without listeners are deleted. The caller holds
// mu.
func (h *liveHub) dropEvent(c *liveConn, name, audience string) {
	l := h.events[name]
	if audience == "" {
		delete(l.all, c)
	} else if set := l.audiences[audience]; set != nil {
		delete(set, c)
		if len(set) == 0 {
			delete(l.audiences, audience)
		}
	}
	if len(l.all) == 0 && len(l.audiences) == 0 {
		delete(h.events, name)
	}
}

// liveKept is what a connection kept at its checks: the names, the live
// shards and the live resources under their keys (liveResourceKey), with
// the generation the page saw of each, the audience of each that has one,
// the server events with the audience of each ("" for none), how many
// names it listed, the id of the session its request carried, "" for none,
// and its writer.
type liveKept struct {
	names     map[string]uint64
	audiences map[string]string
	events    map[string]string
	listed    int
	session   string
	w         *liveWriter
	token     string // of the update that kept them, echoed in its names frame
	// withResources: the body listed resources (liveRequestBody).
	withResources bool
}

// begin makes the connection of a request that carried the session id
// session, "" for none, as it arrived, before its body is read and before
// its checks: it has no id, no names and no writer yet, and only
// sessionEnded reaches it. An answer that ends or replaces that session
// while the body arrives or the checks run ends it as any other connection
// of the session, so open registers it ended and it is told to connect
// again right after its open frame: the checks passed with a session that
// is over.
func (h *liveHub) begin(session string) *liveConn {
	c := &liveConn{session: session, streams: map[uint32]context.CancelFunc{}, pending: map[string]bool{}, wake: make(chan struct{}, 1)}
	h.mu.Lock()
	defer h.mu.Unlock()
	h.bindSession(c, session)
	return c
}

// bindSession lists c under the session id too, until its release; none
// for "". The caller holds mu.
func (h *liveHub) bindSession(c *liveConn, id string) {
	if id == "" || slices.Contains(c.bound, id) {
		return
	}
	c.bound = append(c.bound, id)
	if h.bySession[id] == nil {
		h.bySession[id] = map[*liveConn]struct{}{}
	}
	h.bySession[id][c] = struct{}{}
}

// unbindSessions ends c's listing under its sessions. The caller holds mu.
func (h *liveHub) unbindSessions(c *liveConn) {
	for _, id := range c.bound {
		delete(h.bySession[id], c)
		if len(h.bySession[id]) == 0 {
			delete(h.bySession, id)
		}
	}
}

// open registers c, which begin made before the checks, with what it kept,
// k, under a new random id and the session of k, the one its answer leaves
// the browser with; the end of the one its request carried still ends it.
// The shards whose generation for their audience moved since the page saw
// it are marked at once, so they follow the open frame.
func (h *liveHub) open(c *liveConn, k liveKept) {
	kept, audiences := k.names, k.audiences
	h.mu.Lock()
	defer h.mu.Unlock()
	c.session = k.session
	h.bindSession(c, k.session)
	c.listed, c.w, c.names, c.audiences, c.events, c.withResources = k.listed, k.w, slices.Sorted(maps.Keys(kept)), audiences, k.events, k.withResources
	for c.id == "" || h.byID[c.id] != nil {
		c.id = newConnID()
	}
	h.byID[c.id] = c
	for name, audience := range c.events {
		h.addEvent(c, name, audience)
	}
	for name, seen := range kept {
		h.addName(c, name, audiences[name])
		if h.names[name].generationFor(audiences[name]) != seen {
			c.mark(name)
		}
	}
}

// newConnID returns a connection's id: 16 random bytes in base64url.
func newConnID() string {
	var b [16]byte
	_, _ = rand.Read(b[:]) // never fails
	return base64.RawURLEncoding.EncodeToString(b[:])
}

// liveRefresh is one refresh frame: a name and its generation.
type liveRefresh struct {
	name string
	gen  uint64
}

// liveWork is what a connection's goroutine writes when it wakes: the
// refresh frames, then the frames of server events, then the names frame
// of an update, or the cause to end with, which drops them.
type liveWork struct {
	refreshes []liveRefresh
	events    [][]byte
	names     []byte
	kick      string
}

// take returns the work pending for c and clears it: the names marked for
// c, in order, with their generations for c's audiences now, the frames of
// server events queued, in order, and, after an update, the names frame,
// with the new names in place; or only the cause c is to end with. One
// critical section: all the work before the names frame is of the old
// names, all that is marked or queued later of the new.
func (h *liveHub) take(c *liveConn) liveWork {
	h.mu.Lock()
	defer h.mu.Unlock()
	if c.kick != "" {
		c.queue = nil
		return liveWork{kick: c.kick}
	}
	work := liveWork{refreshes: make([]liveRefresh, 0, len(c.pending)), events: c.queue}
	c.queue = nil
	for _, name := range slices.Sorted(maps.Keys(c.pending)) {
		work.refreshes = append(work.refreshes, liveRefresh{name, h.name(name).generationFor(c.audiences[name])})
		delete(c.pending, name)
	}
	if c.next != nil {
		work.names = h.swap(c, work.refreshes)
	}
	return work
}

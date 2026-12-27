package ui

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/yspoof/templstack/ui/internal/link"
)

// withItemChain serves the item name of kind behind middleware for the rest
// of the test, and returns the chain.
func withItemChain(t *testing.T, kind, name string, middleware ...func(http.Handler) http.Handler) *link.Middleware {
	t.Helper()
	m := &link.Middleware{Package: "test " + name, Own: middleware}
	guards.Lock()
	defer guards.Unlock()
	it := item{kind, name}
	old := guards.items[it]
	guards.items[it] = &origin{chain: m}
	t.Cleanup(func() {
		guards.Lock()
		defer guards.Unlock()
		restoreItem(it, old)
	})
	return m
}

// withEventChains guards the guarded event by sign-in (X-User) and puts
// X-Account in the context of the account event's chain, for the rest of
// the test.
func withEventChains(t *testing.T) {
	t.Helper()
	var seen []string
	var mu sync.Mutex
	withItemChain(t, eventKey, "uiEventTest:guarded", signInChain(&seen, &mu))
	withItemChain(t, eventKey, "uiEventTest:account", func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
			if r.URL.Path != eventPath+"uiEventTest:account" || r.ContentLength != 0 {
				http.Error(rw, "not the event's own path", http.StatusBadRequest)
				return
			}
			next.ServeHTTP(rw, r.WithContext(context.WithValue(r.Context(), testAccountKey{}, r.Header.Get("X-Account"))))
		})
	})
}

// eventBody lists events, without shards.
func eventBody(events ...string) string {
	return `{"shards":{},"events":["` + strings.Join(events, `","`) + `"]}`
}

// Scenario "Guarded event" and the open frame: each listed event is kept
// after the tree check and its chain, for the chain's path; unknown and
// refused names are left out alike; the bound is the smallest Reconnect.
func TestLiveEventKept(t *testing.T) {
	withEventChains(t)
	server := liveServer(t)
	body := eventBody("uiEventTest:public", "uiEventTest:guarded", "uiEventTest:account", "x:never")
	out := connect(t, server, body, nil)
	if line := out.next(t, 5*time.Second); line != `["open",[],["uiEventTest:account","uiEventTest:public"],30000,"ID"]` {
		t.Errorf("signed out: %s", line)
	}
	in := connect(t, server, body, func(r *http.Request) { r.Header.Set("X-User", "ana") })
	if line := in.next(t, 5*time.Second); line != `["open",[],["uiEventTest:account","uiEventTest:guarded","uiEventTest:public"],4000,"ID"]` {
		t.Errorf("signed in: %s", line)
	}
	Emit(eventGuarded, "only for the signed-in")
	if line := in.next(t, 5*time.Second); line != `["event","uiEventTest:guarded","only for the signed-in"]` {
		t.Errorf("signed in: %s", line)
	}
	out.nothingWithin(t, 200*time.Millisecond)
	refused := connect(t, server, eventBody("uiEventTest:guarded", "x:never"), nil)
	if line := refused.next(t, 5*time.Second); line != `["open",[],[],30000,"ID"]` {
		t.Errorf("nothing kept: %s", line)
	}
	if line := refused.next(t, 5*time.Second); line != "" {
		t.Errorf("a connection that kept nothing goes on: %s", line)
	}
}

// Scenarios "Toast for everyone" and "Event for one account": Emit reaches
// every listener, EmitFor only the audience's; a page that kept the shard
// alone gets nothing.
func TestLiveEventAudience(t *testing.T) {
	withEventChains(t)
	server := liveServer(t)
	body := eventBody("uiEventTest:public", "uiEventTest:account")
	conns := map[string]*liveConnection{}
	for _, account := range []string{"a1", "a2", ""} {
		conns[account] = connect(t, server, body, as(account))
		conns[account].next(t, 5*time.Second)
	}
	shardOnly := connect(t, server, liveBody("uiLiveTest.public"), nil)
	shardOnly.next(t, 5*time.Second)
	EmitFor(eventAccount, "a1", "for a1")
	if line := conns["a1"].next(t, 5*time.Second); line != `["event","uiEventTest:account","for a1"]` {
		t.Errorf("a1: %s", line)
	}
	conns["a2"].nothingWithin(t, 100*time.Millisecond)
	conns[""].nothingWithin(t, 100*time.Millisecond)
	Emit(eventAccount, "<b>all</b>")
	Emit(eventPublic, "toast")
	for account, c := range conns {
		if line := c.next(t, 5*time.Second); line != `["event","uiEventTest:account","<b>all</b>"]` {
			t.Errorf("%q: %s", account, line)
		}
		if line := c.next(t, 5*time.Second); line != `["event","uiEventTest:public","toast"]` {
			t.Errorf("%q: %s", account, line)
		}
	}
	shardOnly.nothingWithin(t, 100*time.Millisecond)
}

// Requirement "No event from the page": the path of an event's checks
// serves nothing.
func TestLiveEventPathServesNothing(t *testing.T) {
	for _, method := range []string{http.MethodGet, http.MethodPost} {
		r := liveRequest(context.Background(), "", "", nil)
		r.Method, r.URL.Path = method, eventPath+"uiEventTest:public"
		rw := httptest.NewRecorder()
		Assets().ServeHTTP(rw, r)
		if rw.Code != http.StatusNotFound {
			t.Errorf("%s: %d", method, rw.Code)
		}
	}
}

// The hub's side of the queue: a connection's queue holds liveMaxQueued
// frames; one more ends it as lost without waiting, drops the queue and
// takes no more; a release forgets the listener.
func TestLiveEventQueue(t *testing.T) {
	h, _ := fakeHub()
	c := h.register(liveKept{events: map[string]string{"x:e": ""}})
	other := h.register(liveKept{events: map[string]string{"x:e": "a1"}})
	for range liveMaxQueued {
		h.emit("x:e", "", "d")
	}
	if work := h.take(other); len(work.events) != liveMaxQueued || work.kick != "" {
		t.Fatalf("other: %d frames, kick %q", len(work.events), work.kick)
	}
	h.emit("x:e", "", "one more")
	if c.kick != "lost" {
		t.Fatalf("kick %q", c.kick)
	}
	h.emit("x:e", "", "after")
	if work := h.take(c); work.kick != "lost" || len(work.events) != 0 || len(c.queue) != 0 {
		t.Errorf("work %+v", work)
	}
	if work := h.take(other); len(work.events) != 2 || string(work.events[1]) != `["event","x:e","after"]`+"\n" {
		t.Errorf("other: %q", work.events)
	}
	h.conns = 2
	h.release(c)
	h.release(other)
	if len(h.events) != 0 {
		t.Errorf("listeners left: %v", h.events)
	}
}

// Scenario "Page that stops reading": the writer of the connection blocks
// on an event, 65 more emits return at once, and the connection ends as
// lost with the events it did not write dropped; in a bubble.
func TestLiveEventQueueFull(t *testing.T) {
	liveBubble(t, func(t *testing.T) {
		gate := make(chan struct{})
		c := openBlocking(gate, eventBody("uiEventTest:public"))
		synctest.Wait()
		Emit(eventPublic, "x") // taken: its write waits at the gate
		synctest.Wait()
		for range liveMaxQueued + 1 {
			Emit(eventPublic, "y")
		}
		close(gate)
		<-c.done
		c.mu.Lock()
		defer c.mu.Unlock()
		if len(c.frames) != 2 || c.frames[1] != `["event","uiEventTest:public","x"]` {
			t.Errorf("frames %q", c.frames)
		}
	})
}

// openBlocking opens a live connection in the process whose writes after
// the open frame wait until gate is closed.
func openBlocking(gate <-chan struct{}, body string) *bubbleConn {
	drainRealTrailing()
	ctx, cancel := context.WithCancel(context.Background())
	r := liveRequest(ctx, "http://example.com", body, nil)
	c := &bubbleConn{header: http.Header{}, cancel: cancel, done: make(chan struct{})}
	w := &gatedWriter{bubbleConn: c, gate: gate}
	go func() {
		defer close(c.done)
		Assets().ServeHTTP(w, r)
	}()
	return c
}

// gatedWriter writes the first frame, then waits for gate before each.
type gatedWriter struct {
	*bubbleConn
	gate   <-chan struct{}
	opened bool
}

func (w *gatedWriter) Write(b []byte) (int, error) {
	if w.opened {
		<-w.gate
	}
	w.opened = true
	return w.bubbleConn.Write(b)
}

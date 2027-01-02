//go:build e2e

package visitor

import (
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/yspoof/templstack/internal/testscale"
)

// first returns what the middleware does when it does do once, with the
// first request of w whose address holds part.
func (w *window) first(part string, do func(*http.Request)) func(*http.Request) {
	var once sync.Once
	return func(r *http.Request) {
		if r.Referer() == w.address && strings.Contains(r.URL.Path, part) {
			once.Do(func() { do(r) })
		}
	}
}

// reads holds the requests of a window for its shards, until release.
type reads struct {
	w       *window
	open    chan struct{}
	release func()
	came    atomic.Int32 // the polls held so far
}

// holdReads holds the requests of w for its shards from now on.
func (w *window) holdReads() *reads {
	h := &reads{w: w, open: make(chan struct{})}
	h.release = sync.OnceFunc(func() { close(h.open) })
	w.t.Cleanup(h.release)
	arrive(h.hold)
	return h
}

// hold is what the middleware does with a request.
func (h *reads) hold(r *http.Request) {
	if r.Referer() != h.w.address || !strings.Contains(r.URL.Path, "/shard/") {
		return
	}
	if strings.Contains(r.URL.Path, "/visitor.polled") {
		h.came.Add(1)
	}
	select {
	case <-h.open:
	case <-r.Context().Done():
	}
}

// An identity proxy names bob where it named ann, and the application's
// middleware signs bob in on the next request of ann's page, whatever it is: a
// read is served and locks the page, a page fetched ahead and an act tell it
// nothing. That act, the first request of all, is refused by the server; those
// after the page's next poll it does not send.
func TestVisitorSwappedByMiddleware(t *testing.T) {
	for _, c := range []struct {
		name, part string
		ask        func(one *window) // what the page does, nil for what it does by itself
		status     int
		word       string
		fetched    []string
	}{
		{"poll", "/visitor.polled", nil, 200, "changed", nil},
		{"act", "/visitor.rename", func(one *window) { one.click("#rename") }, 412, "changed", nil},
		{"prefetch", "/second", func(one *window) { one.point("#toSecond") }, 200, "", []string{"GET /second 200 prefetch=true"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			one, two, from := twoWindows(t)
			one.enter("#name", "typed by ann")
			swapped := one.log.len()
			arrive(one.first(c.part, func(r *http.Request) { start(r.Context(), "bob") }))
			if c.ask != nil {
				c.ask(one)
			}
			two.waitFor(shows("bob") + ` && ` + marked) // the browser is bob's now
			r := one.awaitThat(swapped, c.part+" that bob is signed in on", func(r request) bool {
				return strings.Contains(r.line, c.part) && r.starts
			})
			clients(t, "ann's own", "bob's own")
			if r.status != c.status || r.word != c.word || r.given != "" || r.givenFor != "" {
				t.Errorf("the request bob is signed in on: %+v, want %d, %q and no tag told", r, c.status, c.word)
			}
			one.lockedBy(swapped, "visitor.polled")
			one.notSent(t, byProcedure)
			one.stayed(from, nil, c.fetched)
			clients(t, "ann's own", "bob's own")
			one.refreshed(t, "bob", "ann's own", "by the button")
		})
	}
}

// A function signs bob in on ann's page, which stays: the press is ann's own
// act, but the page is told nothing: the server refuses the next, and after a
// poll the page sends none, until it is refreshed. It is bob's then, and takes
// over nothing ann typed.
func TestVisitorSwappedInPlace(t *testing.T) {
	one, _, from := twoWindows(t)
	one.enter("#name", "typed by ann")
	tag, held, pressed := one.tag(), one.holdReads(), one.log.len()
	one.click("#become")
	one.waitFor(text("#became", "bob"))
	if r := one.await(pressed, "/visitor.become"); r.status != 200 || r.word != "" || r.given != "" {
		t.Errorf("the press that signs bob in: %+v, want 200 and nothing told", r)
	}
	one.refused(t, byProcedure, tag)
	held.release()
	one.lockedBy(pressed, "visitor.polled")
	one.notSent(t, byProcedure)
	one.waitFor(value("#name", "typed by ann"))
	one.stayed(from, nil, nil)

	one.refreshed(t, "bob", "ann's own", "by the button")
	one.stayed(from, []string{"refresh"}, []string{"GET /?window=1 200 prefetch=false"})
}

// A poll of ann's page, whose middleware renews ann's session, is answered
// after a function signed bob in on the page: its cookie is stored last, so
// the browser is ann's again, while the page shows what it got as bob. The
// page does not take the tag the answer tells: the server refuses its next
// act, and its next poll locks it.
func TestVisitorRenewedAfterASwap(t *testing.T) {
	one, _, from := twoWindows(t)
	one.enter("#name", "typed by ann")
	tag, sent := one.tag(), one.log.len()
	later := one.holdReads()
	held, release := make(chan struct{}), make(chan struct{})
	answer := sync.OnceFunc(func() { close(release) })
	t.Cleanup(answer)
	var renews atomic.Bool
	arrive(func(r *http.Request) {
		if r.Referer() == one.address && strings.Contains(r.URL.Path, "/visitor.polled") && renews.CompareAndSwap(false, true) {
			renewed(r.Context())
			close(held)
			<-release
			return
		}
		later.hold(r)
	})
	select {
	case <-held:
	case <-time.After(testscale.Limit(10 * time.Second)):
		t.Fatalf("waited %v for the poll that renews", testscale.Limit(10*time.Second))
	}
	one.click("#become")
	one.waitFor(text("#became", "bob"))
	answer()
	poll := one.awaitThat(sent, "the poll that renews", func(r request) bool {
		return strings.Contains(r.line, "/visitor.polled") && r.starts
	})
	if poll.tag != tag || poll.given == "" || poll.given == tag {
		t.Errorf("the poll: %+v, want it told the tag of ann's new session", poll)
	}
	// The page has the answer once it polls again.
	for start := time.Now(); later.came.Load() == 0; time.Sleep(10 * time.Millisecond) {
		if limit := testscale.Limit(10 * time.Second); time.Since(start) > limit {
			t.Fatalf("waited %v for the poll after the one that renews", limit)
		}
	}
	one.waitFor(text("#polled", "ann") + ` && ` + text("#became", "bob"))
	one.refused(t, byProcedure, tag)
	after := one.log.len()
	later.release()
	one.lockedBy(after, "visitor.polled")
	one.notSent(t, byProcedure)
	one.stayed(from, nil, nil)
	clients(t, "ann's own", "bob's own")
	one.refreshed(t, "ann", "by the button", "bob's own")
}

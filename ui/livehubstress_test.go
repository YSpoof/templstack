package ui

import (
	"fmt"
	"math/rand/v2"
	"sync"
	"testing"
	"time"
)

// The hub's books balance whatever the order: connections that register,
// change their names in place, take their work and end, beside
// invalidations for everyone and for audiences, events and a sign-out, all
// at once (run it with -race). When every connection ended, no listener,
// session or event is left, an audience stays only with a generation of
// its own, never the name's, within the bound, and no frame ever carried
// the generation 0.
func TestLiveHubBalances(t *testing.T) {
	old := liveMaxAudiences
	liveMaxAudiences = 5
	defer func() { liveMaxAudiences = old }()
	var timers sync.WaitGroup
	h := newLiveHub(time.Now, func(_ time.Duration, f func()) { timers.Go(f) }) // a trailing frame, at once
	names := []string{"a", "b", liveResourceKey("a"), liveResourceKey("c")}
	audiences := []string{"", "x", "y", "z", "u", "v", "w", "q"}
	events := []string{"e:1", "e:2"}
	var wg sync.WaitGroup
	for g := range 4 {
		wg.Go(func() {
			r := rand.New(rand.NewPCG(uint64(g), 7))
			for range 5000 {
				name, audience := names[r.IntN(len(names))], audiences[r.IntN(len(audiences))]
				switch r.IntN(5) {
				case 0:
					h.invalidate(name)
				case 1, 2:
					if audience != "" {
						h.invalidateFor(name, audience)
					}
				case 3:
					h.emit(events[r.IntN(len(events))], audience, "detail")
				case 4:
					h.generationFor(name, audience)
				}
			}
		})
	}
	kept := func(r *rand.Rand) liveKept {
		k := liveKept{names: map[string]uint64{}, audiences: map[string]string{}, events: map[string]string{}, session: fmt.Sprint(r.IntN(3))}
		for _, name := range names {
			if r.IntN(2) == 0 {
				k.names[name] = uint64(r.IntN(3))
				if audience := audiences[r.IntN(len(audiences))]; audience != "" {
					k.audiences[name] = audience
				}
			}
		}
		for _, ev := range events {
			if r.IntN(2) == 0 {
				k.events[ev] = audiences[r.IntN(len(audiences))]
			}
		}
		return k
	}
	for g := range 8 {
		wg.Go(func() {
			r := rand.New(rand.NewPCG(uint64(g), 99))
			for range 200 {
				if !h.acquire() {
					t.Error("the hub is full")
					return
				}
				k := kept(r)
				k.w = &liveWriter{}
				c := h.register(k)
				for range r.IntN(6) {
					switch r.IntN(3) {
					case 0:
						if claimed := h.claim(c.id, c.session); claimed != nil && r.IntN(4) == 0 {
							h.unclaim(claimed)
						} else if claimed != nil {
							h.rename(claimed, kept(r))
						}
					case 1:
						select {
						case <-c.wake:
							for _, f := range h.take(c).refreshes {
								if f.gen == 0 {
									t.Errorf("%s: a frame with the generation 0", f.name)
								}
							}
						default:
						}
					case 2:
						h.sessionEnded(fmt.Sprint(r.IntN(3)))
					}
				}
				h.release(c)
			}
		})
	}
	wg.Wait()
	timers.Wait()
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.conns != 0 || len(h.byID) != 0 || len(h.bySession) != 0 || len(h.events) != 0 {
		t.Errorf("left: %d connections counted, %d by id, %d sessions, %d events", h.conns, len(h.byID), len(h.bySession), len(h.events))
	}
	for name, n := range h.names {
		if len(n.conns) != 0 {
			t.Errorf("%s: %d listeners left", name, len(n.conns))
		}
		owned := 0
		for audience, a := range n.audiences {
			switch {
			case len(a.conns) != 0:
				t.Errorf("%s for %s: %d listeners left", name, audience, len(a.conns))
			case a.gen == 0:
				t.Errorf("%s for %s: an audience without listeners nor a generation stays", name, audience)
			case a.gen == n.gen:
				t.Errorf("%s for %s: the audience's generation is the name's", name, audience)
			}
			if a.gen != 0 {
				owned++
			}
		}
		if owned != n.owned || owned > liveMaxAudiences {
			t.Errorf("%s: %d audiences with a generation, %d counted, %d at most", name, owned, n.owned, liveMaxAudiences)
		}
	}
}

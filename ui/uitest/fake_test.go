package uitest

import (
	"fmt"
	"net/http"
	"runtime"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/ui/uitest/internal/fixture"
)

// fakeT is a testing.TB whose Fatalf records the message and stops the
// goroutine, as testing's does, so a test sees a helper fail; its cleanups
// run once the goroutine ended. Any other method of testing.TB panics: the
// helpers use Helper, Fatalf and Cleanup only.
type fakeT struct {
	testing.TB
	mu       sync.Mutex
	helped   bool
	failure  string
	cleanups []func()
}

func (f *fakeT) Cleanup(fn func()) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.cleanups = append(f.cleanups, fn)
}

func (f *fakeT) Helper() {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.helped = true
}

func (f *fakeT) Fatalf(format string, args ...any) {
	f.mu.Lock()
	f.failure = fmt.Sprintf(format, args...)
	f.mu.Unlock()
	runtime.Goexit()
}

// failing runs fn with a fake t in a goroutine of its own and returns the
// message it failed with, "" when it passed. A failure without Helper
// called first fails t.
func failing(t *testing.T, fn func(ft testing.TB)) string {
	t.Helper()
	f := &fakeT{}
	done := make(chan struct{})
	go func() {
		defer close(done)
		fn(f)
	}()
	<-done
	for _, fn := range slices.Backward(f.cleanups) {
		fn()
	}
	if f.failure != "" && !f.helped {
		t.Errorf("the helper failed without t.Helper(): %s", f.failure)
	}
	return f.failure
}

// mustFail checks that fn fails with a message holding every one of want.
func mustFail(t *testing.T, fn func(ft testing.TB), want ...string) {
	t.Helper()
	got := failing(t, fn)
	if got == "" {
		t.Errorf("passed, want a failure with %q", want)
	}
	for _, w := range want {
		if !strings.Contains(got, w) {
			t.Errorf("failure %q lacks %q", got, w)
		}
	}
}

// with returns a that reports to t.
func (a *Answer) with(t testing.TB) *Answer {
	b := *a
	b.t = t
	return &b
}

// spy is a handler that records the requests it serves, then serves them
// with h.
type spy struct {
	h        http.Handler
	mu       sync.Mutex
	requests []*http.Request
}

func (s *spy) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	s.requests = append(s.requests, r)
	s.mu.Unlock()
	s.h.ServeHTTP(w, r)
}

// count returns how many requests the spy served.
func (s *spy) count() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.requests)
}

// last returns the last request the spy served.
func (s *spy) last() *http.Request {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.requests[len(s.requests)-1]
}

// newSpy returns a spy of the fixture's application.
func newSpy() *spy { return &spy{h: fixture.App()} }

// inModes runs fn in development mode and outside it. The mode is global:
// a test that calls it does not run in parallel.
func inModes(t *testing.T, fn func(t *testing.T)) {
	for _, dev := range []bool{false, true} {
		name := "production"
		if dev {
			name = "development"
		}
		t.Run(name, func(t *testing.T) {
			defer render.SwitchDev(dev)()
			fn(t)
		})
	}
}

// TestFakeT: a Fatalf through the fake stops the goroutine and records the
// message.
func TestFakeT(t *testing.T) {
	after := false
	got := failing(t, func(ft testing.TB) {
		ft.Helper()
		ft.Fatalf("stop %d", 1)
		after = true
	})
	if got != "stop 1" || after {
		t.Errorf("failure %q, code after Fatalf ran: %v", got, after)
	}
	if got := failing(t, func(testing.TB) {}); got != "" {
		t.Errorf("a passing function failed: %q", got)
	}
}

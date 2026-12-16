package ui

import (
	"context"
	"net/http"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/a-h/templ"
)

// The live shards of the tests of fake time: the hub is the program's, so
// each test has its own name.
var (
	liveBubbleBefore = NewShard0("uiLiveTest.bubbleBefore", func() templ.Component { return text("<p>a</p>") }, Live())
	liveBubbleAfter  = NewShard0("uiLiveTest.bubbleAfter", func() templ.Component { return text("<p>b</p>") }, Live())
	liveBubbleTwice  = NewShard0("uiLiveTest.bubbleTwice", func() templ.Component { return text("<p>c</p>") }, Live())
	liveBubbleOne    = NewShard0("uiLiveTest.bubbleOne", func() templ.Component { return text("<p>d</p>") }, Live())
)

// bubbleConn is a live connection served in the process, without a
// network, so that it works in a testing/synctest bubble.
type bubbleConn struct {
	mu     sync.Mutex
	header http.Header
	frames []string // the open frame's id replaced by ID
	id     string   // the id its open frame named
	cancel context.CancelFunc
	done   chan struct{}
}

func (c *bubbleConn) Header() http.Header { return c.header }
func (c *bubbleConn) WriteHeader(int)     {}

func (c *bubbleConn) Write(b []byte) (int, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	line := strings.TrimSuffix(string(b), "\n")
	if m := openIDForm.FindStringSubmatch(line); m != nil && c.id == "" {
		c.id = line[len(m[1])+2 : len(line)-2]
	}
	c.frames = append(c.frames, withoutConnID(line))
	return len(b), nil
}

// openInProcess opens a live connection that keeps names with their
// current generations; close ends it.
func openInProcess(names ...string) *bubbleConn {
	ctx, cancel := context.WithCancel(context.Background())
	r := liveRequest(ctx, "http://example.com", liveBody(names...), nil)
	c := &bubbleConn{header: http.Header{}, cancel: cancel, done: make(chan struct{})}
	go func() {
		defer close(c.done)
		Assets().ServeHTTP(c, r)
	}()
	return c
}

// close ends the connection, as a page that goes away does, and waits for
// its handler: a bubble ends only once its goroutines did.
func (c *bubbleConn) close() {
	c.cancel()
	<-c.done
}

// wantFrames checks, once the bubble is idle, that the connection wrote
// the open frame and then refreshes frames of name.
func (c *bubbleConn) wantFrames(t *testing.T, when, name string, refreshes int) {
	t.Helper()
	synctest.Wait()
	c.mu.Lock()
	defer c.mu.Unlock()
	ok := len(c.frames) == refreshes+1 && c.frames[0] == `["open",["`+name+`"],[],30000,"ID"]`
	for i := 1; ok && i < len(c.frames); i++ {
		ok = strings.HasPrefix(c.frames[i], `["refresh","`+name+`",`)
	}
	if !ok {
		t.Fatalf("%s: frames %q, want the open frame and %d refreshes", when, c.frames, refreshes)
	}
}

// underFakeTime checks in a bubble the rule of 100 ms under fake time: the
// first call writes a frame at once, a second within the interval one at
// its end. It returns with a trailing frame pending, as a test does that
// ends without waiting.
func underFakeTime(t *testing.T, s Shard) {
	t.Helper()
	name := s.shardName()
	c := openInProcess(name)
	defer c.close()
	c.wantFrames(t, "open", name, 0)
	Invalidate(s)
	c.wantFrames(t, "first call", name, 1)
	Invalidate(s)
	time.Sleep(liveFrameEvery - time.Millisecond)
	c.wantFrames(t, "within the interval", name, 1)
	time.Sleep(time.Millisecond)
	c.wantFrames(t, "at the interval's end", name, 2)
	Invalidate(s)
}

// A bubble that ends with a trailing frame pending, its timer never to
// run, leaves Invalidate working outside it.
func TestLiveBubbleBefore(t *testing.T) {
	withLiveTimes(t, time.Hour, time.Hour)
	synctest.Test(t, func(t *testing.T) {
		Invalidate(liveBubbleBefore) // no connection needed
		Invalidate(liveBubbleBefore)
	})
	c := connect(t, liveServer(t), liveBody("uiLiveTest.bubbleBefore"), nil)
	if line := c.next(t, 5*time.Second); line != `["open",["uiLiveTest.bubbleBefore"],[],30000,"ID"]` {
		t.Fatalf("open %s", line)
	}
	Invalidate(liveBubbleBefore)
	if line := c.next(t, 5*time.Second); !strings.HasPrefix(line, `["refresh","uiLiveTest.bubbleBefore",`) {
		t.Fatalf("frame %s", line)
	}
}

// A frame written in real time, years after the start of a bubble's fake
// clock, leaves the rule working in a bubble. One call only: a trailing
// frame of real time would mark the bubble's connection from outside it,
// which stops the program.
func TestLiveBubbleAfter(t *testing.T) {
	Invalidate(liveBubbleAfter)
	synctest.Test(t, func(t *testing.T) { underFakeTime(t, liveBubbleAfter) })
}

// Two bubbles in a row: both clocks start at one instant, and the first
// left a trailing frame pending.
func TestLiveBubbleTwice(t *testing.T) {
	synctest.Test(t, func(t *testing.T) { underFakeTime(t, liveBubbleTwice) })
	synctest.Test(t, func(t *testing.T) { underFakeTime(t, liveBubbleTwice) })
}

// An application tests its live shard under fake time.
func TestLiveBubbleOne(t *testing.T) {
	synctest.Test(t, func(t *testing.T) { underFakeTime(t, liveBubbleOne) })
}

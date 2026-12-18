package ui

import (
	"context"
	"net/http"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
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
	liveBubbleReal   = NewShard0("uiLiveTest.bubbleReal", func() templ.Component { return text("<p>e</p>") }, Live())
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

// binaryStart is the real clock when the test binary started: the fake
// clock of a bubble, which starts in 2000, is before it.
var binaryStart = time.Now().Round(0)

// realTrailing counts the trailing frames of the program's hub that are
// armed on the real clock and have not run yet (rate): each would mark the
// listeners of its name when it runs, also a connection a later test opened
// in a bubble, and a send on a bubble's channel from outside it stops the
// test binary.
var realTrailing atomic.Int64

func init() {
	arm := hub.afterFunc
	hub.afterFunc = func(d time.Duration, f func()) {
		if time.Now().Round(0).Before(binaryStart) {
			arm(d, f) // a bubble's own timer, which never runs once the bubble ended
			return
		}
		realTrailing.Add(1)
		arm(d, func() {
			defer realTrailing.Add(-1)
			f()
		})
	}
}

// drainRealTrailing waits, in real time also inside a bubble, until every
// trailing frame armed on the real clock ran: a test before left at most
// one per name and audience, due within liveFrameEvery. Every connection
// opened in the process, the only kind a bubble holds, waits here first.
func drainRealTrailing() {
	for realTrailing.Load() != 0 {
		runtime.Gosched()
	}
}

// liveBubble runs f in a bubble once no trailing frame is armed on the
// real clock (drainRealTrailing): for the tests that open a live connection
// in the bubble. They wait before the bubble, so the generations a test
// lists in its connection's body are those of after the trailing frames.
func liveBubble(t *testing.T, f func(t *testing.T)) {
	t.Helper()
	drainRealTrailing()
	synctest.Test(t, f)
}

// openInProcess opens a live connection that keeps names with their
// current generations; close ends it.
func openInProcess(names ...string) *bubbleConn {
	drainRealTrailing()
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
// clock, leaves the rule working in a bubble.
func TestLiveBubbleAfter(t *testing.T) {
	Invalidate(liveBubbleAfter)
	liveBubble(t, func(t *testing.T) { underFakeTime(t, liveBubbleAfter) })
}

// Two bubbles in a row: both clocks start at one instant, and the first
// left a trailing frame pending.
func TestLiveBubbleTwice(t *testing.T) {
	liveBubble(t, func(t *testing.T) { underFakeTime(t, liveBubbleTwice) })
	liveBubble(t, func(t *testing.T) { underFakeTime(t, liveBubbleTwice) })
}

// An application tests its live shard under fake time.
func TestLiveBubbleOne(t *testing.T) {
	liveBubble(t, func(t *testing.T) { underFakeTime(t, liveBubbleOne) })
}

// A trailing frame a test before left armed on the real clock (two calls
// within the interval, as TestLiveNamesExactCut ends) never marks a
// connection a bubble opens next: the connection waits for it before it
// registers (drainRealTrailing), or the frame's send on the bubble's
// channel from outside would stop the test binary. The bubble then stays
// open for two intervals of real time, held by a channel that is not its
// own, and reads no frame: the trailing one ran before it connected.
func TestLiveBubbleAfterRealTrailingFrame(t *testing.T) {
	Invalidate(liveBubbleReal)
	Invalidate(liveBubbleReal)
	if realTrailing.Load() == 0 {
		t.Fatal("no trailing frame is armed on the real clock")
	}
	held := make(chan struct{})
	timer := time.AfterFunc(2*liveFrameEvery, func() { close(held) })
	defer timer.Stop()
	synctest.Test(t, func(t *testing.T) {
		const name = "uiLiveTest.bubbleReal"
		c := openInProcess(name)
		defer c.close()
		if left := realTrailing.Load(); left != 0 {
			t.Errorf("%d trailing frames of the real clock are armed while a bubble's connection is open", left)
		}
		c.wantFrames(t, "open", name, 0)
		<-held
		c.wantFrames(t, "after the real interval", name, 0)
	})
}

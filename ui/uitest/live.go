package uitest

import (
	"context"
	"fmt"
	"net/http"
	"reflect"
	"runtime/debug"
	"sync"
	"testing"

	"github.com/yspoof/templstack/ui/internal/link"
	"github.com/yspoof/templstack/ui/uitest/internal/lines"
)

// Live is the live connection of a page (Client.Live): what its open frame
// kept, and its frames one at a time.
type Live struct {
	t      testing.TB
	c      *Client
	conn   string // the connection's id
	shards []string
	events []string
	lines  chan []byte
	cancel context.CancelFunc
	done   chan struct{}
	close  sync.Once

	mu       sync.Mutex
	attached int                  // the streams attached so far
	types    map[int]string       // the type text of each attached stream
	values   map[int]reflect.Type // the value type of each
}

// LiveFrame is a frame of a live connection after its open frame, but a
// ping. Kind is refresh, with Name, the live shard to render again; event,
// with Name and Detail, a server event (ui.Emit); attach, value, end or
// fail, with Stream, the id of an attached stream (Live.Attach), a value
// read with LiveValue; reconnect or shutdown, the last frame of the
// connection.
type LiveFrame struct {
	Kind   string
	Name   string
	Detail string
	Stream int
	// typ and value are a value frame's type text and value.
	typ, value string
}

// Live opens the live connection the page answered as page, of this
// client, holds while it is shown: it lists each live shard the page
// places, with the generation its markers carry, and each server event a
// window handler of the page listens to, and sends the client's cookies, so
// the server keeps what it keeps for this visitor. Shards and Events tell
// what it kept; Next reads its frames. It fails the test when the server
// does not open the connection, naming the status.
//
// The connection is served in a goroutine of its own, inside the test's
// testing/synctest bubble when there is one, where waiting for a frame
// takes no time. It ends with the test, or with Close.
func (c *Client) Live(page *Answer) *Live {
	c.t.Helper()
	if page == nil {
		c.t.Fatalf("uitest.Live: the page is nil")
	}
	path, body, err := link.EncodeLive(page.Body, link.ReadToken(page.Header, page.Body))
	if err != nil {
		c.t.Fatalf("uitest.Live: %v", err)
	}
	r := c.request(http.MethodPost, path, link.ShardRequest, "", body)
	ctx, cancel := context.WithCancel(r.Context())
	w := lines.New(64)
	l := &Live{t: c.t, c: c, lines: w.Lines, cancel: cancel, done: make(chan struct{}), types: map[int]string{}, values: map[int]reflect.Type{}}
	go func() {
		defer close(l.done)
		defer close(w.Lines)
		defer func() {
			if v := recover(); v != nil && v != http.ErrAbortHandler {
				c.t.Errorf("uitest: the handler panicked on the live connection: %v\n%s", v, debug.Stack())
			}
		}()
		c.h.ServeHTTP(w, r.WithContext(ctx))
	}()
	c.t.Cleanup(l.Close)
	line, ok := <-l.lines
	if !ok {
		l.Close()
		status, rest := w.Ended()
		c.t.Fatalf("uitest.Live: the server did not open the connection: status %d, %s", status, rest)
	}
	f, err := link.ReadLiveFrame(line)
	if err != nil || f.Kind != "open" {
		l.Close()
		c.t.Fatalf("uitest.Live: the first frame %s is no open frame (%v)", line, err)
	}
	l.shards, l.events, l.conn = f.Shards, f.Events, f.Conn
	return l
}

// Attach reads the stream declared as stream with args on the connection,
// as the runtime does for a stream declared with ui.Restart: its request
// carries the connection's id and the next stream id, from 1. It returns
// the request's answer once the stream began (200, its values to come from
// Next) or ended before its first value (a redirect, a status, a refusal),
// and the stream's id. A stream that sends nothing begins after 15 s, at
// once in a testing/synctest bubble.
func (l *Live) Attach(stream any, args ...any) (*Answer, int) {
	l.t.Helper()
	path, body, value, err := link.EncodeStream(stream, args)
	if err != nil {
		l.t.Fatalf("uitest.Attach: %v", err)
	}
	l.mu.Lock()
	l.attached++
	id := l.attached
	l.values[id] = value
	l.mu.Unlock()
	r := l.c.request(http.MethodPost, path, link.StreamRequest, "", body)
	addHeader(r.Header, link.AttachHeader(l.conn, id))
	a := l.c.serve(r)
	a.typ = value
	return a, id
}

// LiveValue returns the value of a value frame of live, one of the stream
// Live.Attach attached, as a value of type V. It fails the test for
// another frame, or a value of another type.
func LiveValue[V any](live *Live, f LiveFrame) V {
	live.t.Helper()
	want := reflect.TypeFor[V]()
	live.mu.Lock()
	typ := live.values[f.Stream]
	live.mu.Unlock()
	if f.Kind != "value" || typ == nil {
		live.t.Fatalf("uitest.LiveValue: %+v is no value frame of an attached stream", f)
	}
	v, err := link.ReadLiveValue(f.typ, []byte(f.value), want)
	if err == nil && typ != want {
		err = fmt.Errorf("the stream's values are of type %s, not %s", typ, want)
	}
	if err != nil {
		live.t.Fatalf("uitest.LiveValue: %v", err)
	}
	return v.Interface().(V)
}

// Shards returns the names of the live shards the connection kept: those
// the page shows that the visitor may follow.
func (l *Live) Shards() []string { return l.shards }

// Events returns the names of the server events the connection kept:
// those the page listens to that the visitor may hear.
func (l *Live) Events() []string { return l.events }

// Next returns the next frame, but a ping, waiting for it. It fails the
// test when the connection ended without one or a frame is malformed.
func (l *Live) Next() LiveFrame {
	l.t.Helper()
	for line := range l.lines {
		f, err := link.ReadLiveFrame(line)
		if err != nil {
			l.t.Fatalf("uitest.Live: %v", err)
		}
		l.mu.Lock()
		if f.Kind == "attach" {
			l.types[f.Stream] = f.Type
		}
		typ := l.types[f.Stream]
		l.mu.Unlock()
		switch f.Kind {
		case "ping":
		case "value":
			return LiveFrame{Kind: f.Kind, Stream: f.Stream, typ: typ, value: string(f.Value)}
		default:
			return LiveFrame{Kind: f.Kind, Name: f.Name, Detail: f.Detail, Stream: f.Stream}
		}
	}
	l.t.Fatalf("uitest.Live: the connection ended without another frame")
	return LiveFrame{}
}

// Close ends the connection, as a page that goes away does, and waits for
// its handler. Closing twice does nothing.
func (l *Live) Close() {
	l.close.Do(func() {
		l.cancel()
		for range l.lines { // the handler may be writing
		}
		<-l.done
	})
}

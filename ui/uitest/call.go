package uitest

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"

	"github.com/yspoof/templstack/ui/internal/link"
	"github.com/yspoof/templstack/ui/uitest/internal/first"
)

// Call calls the procedure declared as proc with args, as the runtime does,
// and returns the answer: Value reads its result, Answer.Redirect,
// Answer.Refreshes and Answer.Emitted what it asks of the page, and
// Answer.Rendered the shards of Showing it renders and Answer.Carried the
// resources of ShowingResources it carries.
//
// args are checked against the procedure's parameters before the request,
// as a call site checks them: the count must match; an argument assignable
// to its parameter's type is taken; an int, float64, string or bool, the
// types of untyped constants, is converted to a parameter of that
// underlying type when no value is lost (an int to a float64 within 2^53,
// a float64 to an int when whole and in range). Anything else fails the
// test, naming the argument's position and both types.
func (c *Client) Call(proc any, args ...any) *Answer {
	c.t.Helper()
	path, body, result, err := link.EncodeCall(proc, args, c.riders("uitest.Call"), c.reads())
	if err != nil {
		c.t.Fatalf("uitest.Call: %v", err)
	}
	a := c.send(http.MethodPost, path, link.CallRequest, "", body)
	a.typ = result
	a.sent = c.readKeys("uitest.Call")
	return a
}

// Stream opens the stream declared as stream with args, checked as Call
// checks them, as the runtime does, and returns its answer once the
// handler returned: give the stream an end or a limit, or run the test in
// a testing/synctest bubble, where waiting takes no time. Frames reads the
// values.
func (c *Client) Stream(stream any, args ...any) *Answer {
	c.t.Helper()
	path, body, value, err := link.EncodeStream(stream, args)
	if err != nil {
		c.t.Fatalf("uitest.Stream: %v", err)
	}
	a := c.send(http.MethodPost, path, link.StreamRequest, "", body)
	a.typ = value
	return a
}

// StreamFirst opens the stream declared as stream with args, as Stream
// does, and cancels its request once it sent n values, as a page that goes
// away does: for a stream that never ends by itself. It returns the answer
// once the handler returned, also when the stream ended before n values.
// Frames reads an answer cut so without its last frame, as not failed.
func (c *Client) StreamFirst(n int, stream any, args ...any) *Answer {
	c.t.Helper()
	if n < 1 {
		c.t.Fatalf("uitest.StreamFirst: n is %d; read at least one value", n)
	}
	path, body, value, err := link.EncodeStream(stream, args)
	if err != nil {
		c.t.Fatalf("uitest.StreamFirst: %v", err)
	}
	r := c.request(http.MethodPost, path, link.StreamRequest, "", body)
	ctx, cancel := context.WithCancel(r.Context())
	defer cancel()
	rec := httptest.NewRecorder()
	w := &first.Writer{ResponseRecorder: rec, Left: n, Cancel: cancel, IsValue: link.IsValueFrame}
	a := c.serveTo(rec, w, r.WithContext(ctx))
	a.typ = value
	a.cut = w.Left == 0
	return a
}

// Frames returns the values the stream that a is the answer to sent, as
// values of type V, and whether the stream failed: it ended with ["fail"],
// or with ["shutdown"], which a page reads as a failure unless the stream
// restarts. It fails the test when a is no stream, such as a refusal or a
// redirect, a value is not of type V, or the stream's last frame is
// missing, unless StreamFirst cut it. For an answer of Do, V is checked
// only as far as the wire tells, as Value does.
func Frames[V any](a *Answer) (values []V, failed bool) {
	a.t.Helper()
	want := reflect.TypeFor[V]()
	frames, failed, err := link.ReadFrames(a.Status, a.Header, []byte(a.Body), want, a.cut)
	if err == nil && a.typ != nil && a.typ != want {
		err = fmt.Errorf("the stream's values are of type %s, not %s", a.typ, want)
	}
	if err != nil {
		a.t.Fatalf("uitest.Frames: %v", err)
	}
	for _, f := range frames {
		values = append(values, f.Interface().(V))
	}
	return values, failed
}

package ui

import (
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"net/http"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"time"

	"github.com/yspoof/templstack/internal/render"
)

// Restarting streams on the live connection (add-server-events, design
// decisions 5 to 8): a stream request of a stream declared with Restart,
// with X-Templstack-Attach: CONN.ID, passes every check of a stream request,
// then finds the page's connection by its id and session. Until the
// function's first frame the request is held and answers as a call; at the
// start its frames go to the connection, ["attach", ID, TYPE] first, the
// request answers 200 and returns, and the function runs on with a context
// of the request's values, ended by the connection's end, a detach or its
// duration.

const (
	// attachHeader is CONN.ID on a stream request that attaches, and
	// attached, stale or full on its answer.
	attachHeader = "X-Templstack-Attach"
	// liveMaxStreams is how many streams a connection holds at most.
	liveMaxStreams = 32
	// detachMaxBody bounds a detach's body.
	detachMaxBody = 1 << 10
	// maxAttachID is the largest id of an attached stream, 2^31 - 1.
	maxAttachID = 1<<31 - 1
)

// The answers of an attach request, in attachHeader, and the frame that
// starts an attached stream.
const (
	attachAttached = "attached"
	attachStale    = "stale"
	attachFull     = "full"
	frameAttach    = "attach"
)

// detachPath is where a page stops its attached streams.
const detachPath = livePath + "/detach"

// attachForm is the form of attachHeader on a request: the connection's
// id, a dot and the stream's id, from 1 to 2^31 - 1, without leading zeros.
var attachForm = regexp.MustCompile(`^([A-Za-z0-9_-]{22})\.([1-9][0-9]{0,9})$`)

// attachOf returns the connection and the stream id the attach header of r
// names, and whether it is well formed.
func attachOf(r *http.Request) (conn string, id uint32, ok bool) {
	values := r.Header.Values(attachHeader)
	if len(values) != 1 {
		return "", 0, false
	}
	m := attachForm.FindStringSubmatch(values[0])
	if m == nil {
		return "", 0, false
	}
	n, err := strconv.ParseUint(m[2], 10, 32)
	if err != nil || n > maxAttachID {
		return "", 0, false
	}
	return m[1], uint32(n), true
}

// serveAttached serves an attach request of the stream p, called name,
// with args, after every check of a stream request: 400 for another form
// of the header or a stream without Restart, 409 stale for a connection
// unknown, ended or of another session, 409 full for one that holds
// liveMaxStreams or the id; else the stream, as runStream does, its frames
// on the connection once it began.
func serveAttached(rw http.ResponseWriter, r *http.Request, p *proc, name string, args []reflect.Value) {
	connID, id, ok := attachOf(r)
	if !ok || !p.stream.restart {
		answerError(rw, r, "400 bad request: "+attachHeader+" is CONN.ID, on a request of a stream declared with ui.Restart", http.StatusBadRequest)
		return
	}
	// The values of the request, without its end: the stream outlives it.
	client, cancel := context.WithCancel(context.WithoutCancel(r.Context()))
	c, refusal := hub.attach(connID, requestSession(r), id, cancel) // the cookie as it arrived
	if refusal != "" {
		cancel()
		refuseAttach(rw, r, refusal)
		return
	}
	// The request is held until the stream begins, 15 s at most: the
	// server's WriteTimeout, which would cut its answer, is cleared, as for
	// a direct stream; its end gets the deadline of a frame.
	rc := http.NewResponseController(rw)
	_ = rc.SetWriteDeadline(time.Time{})
	defer endDeadline(rc)
	typ, _ := render.Descriptor(p.stream.send.In(0)) // checked at registration
	sink := &attachedSink{rw: rw, r: r, w: c.w, id: id, typ: typ, begun: make(chan struct{})}
	// The function's request has the stream's context, which outlives the
	// attach request's, as a direct stream's request does its own.
	w := newStreamWriter(rw, r.WithContext(client), p, name, client, sink)
	// Until the stream begins, the request's end, its client gone, ends it.
	unwatch := context.AfterFunc(r.Context(), func() {
		w.mu.Lock()
		defer w.mu.Unlock()
		if !w.started {
			cancel()
		}
	})
	refuseFlash(r, "a stream")
	done := w.run(p, args)
	out, ok, began := w.wait(done, sink.begun)
	unwatch()
	ended := func() {
		w.stop()
		hub.endStream(c, id)
	}
	if began {
		go func() {
			defer ended()
			// The failure is logged and told here, before the last frame: a
			// log handler or a response writer that panics, or an error hook
			// that ends the goroutine (runtime.Goexit), ends neither the
			// program nor the page's wait for that frame.
			finished := false
			defer func() {
				if v := recover(); v != nil {
					w.reportPanic(v)
				}
				if !finished {
					w.failLast()
				}
			}()
			if out, ok, _ := w.wait(done, nil); ok {
				w.endAttached(out) // begun: nothing to raise again
			}
			finished = true
		}()
		return
	}
	// The stream may have begun all the same: wait may report the outcome when
	// it finds both.
	defer ended()
	if ok {
		if abort := w.endAttached(out); abort != nil {
			panic(abort)
		}
	}
}

// endAttached is end for an attached stream. Once the stream began, its
// request is answered and http.ErrAbortHandler has no answer to abort: the
// page that reads the connection is told it failed, and nil is returned.
func (w *streamWriter) endAttached(out streamOutcome) (abort any) {
	abort = w.end(out)
	w.mu.Lock()
	defer w.mu.Unlock()
	if abort == nil || !w.started {
		return abort
	}
	w.finish(frameFail, false)
	return nil
}

// failLast writes ["fail"] of a begun stream whose end was cut short. The
// writer may be what panicked, and panic again: then the page gets no frame.
func (w *streamWriter) failLast() {
	defer func() {
		if v := recover(); v != nil {
			w.reportPanic(v)
		}
	}()
	w.mu.Lock()
	defer w.mu.Unlock()
	w.finish(frameFail, false)
}

// refuseAttach answers an attach request 409 with refusal, stale or full.
func refuseAttach(rw http.ResponseWriter, r *http.Request, refusal string) {
	rw.Header().Set(attachHeader, refusal)
	answerError(rw, r, "409 conflict: the stream cannot attach to the live connection ("+refusal+")", http.StatusConflict)
}

// attachedSink writes an attached stream's frames on its connection's
// writer: ["attach", ID, TYPE] when it begins, ["value", ID, VALUE] without
// the type, ["end", ID] and ["fail", ID]. Pings and the server's shutdown
// are the connection's.
type attachedSink struct {
	rw    http.ResponseWriter // the attach request's, answered when it begins
	r     *http.Request       // the attach request
	w     *liveWriter
	id    uint32
	typ   string
	begun chan struct{} // closed once begin answered the attach request
}

func (s *attachedSink) begin() bool {
	defer close(s.begun)
	if !s.w.write(liveFrame(frameAttach, s.id, s.typ)) {
		refuseAttach(s.rw, s.r, attachStale)
		return false
	}
	s.rw.Header().Set(attachHeader, attachAttached)
	s.rw.WriteHeader(http.StatusOK)
	return true
}

func (s *attachedSink) frame(kind string, typed []any) ([]byte, error) {
	switch kind {
	case frameValue:
		if typed[0] != s.typ {
			return nil, fmt.Errorf("a value of type %v, not %s", typed[0], s.typ)
		}
		return json.Marshal([]any{frameValue, s.id, typed[1]})
	case frameEnd, frameFail:
		return json.Marshal([]any{kind, s.id})
	}
	return nil, nil
}

func (s *attachedSink) write(frame []byte) bool { return s.w.write(append(frame, '\n')) }

// gone answers an attach request whose stream ended before it began, its
// client gone: the connection ended, the stream was detached, or the
// request itself went away. A page that still reads makes its connection
// again.
func (s *attachedSink) gone() { refuseAttach(s.rw, s.r, attachStale) }

// serveDetach serves POST detachPath, {"conn": CONN, "streams": [ID...]}:
// the request checks of the live connection, no chain, a body of at most
// detachMaxBody with at most liveMaxStreams ids; it stops those attached
// streams of that connection and answers 204, whatever it found. Only who
// holds the connection's id, its own page, can name them.
func serveDetach(rw http.ResponseWriter, r *http.Request, protection *http.CrossOriginProtection) {
	rw.Header().Set("Cache-Control", "no-store")
	if !checkPost(rw, r, protection, liveEndpoint, "") {
		return
	}
	var body struct {
		Conn    string   `json:"conn"`
		Streams []uint32 `json:"streams"`
	}
	data, err := io.ReadAll(http.MaxBytesReader(rw, r.Body, detachMaxBody))
	if err != nil && readError(err) == nil {
		err = errUnread // the reader's own text is not the client's to read
	}
	// One text for every body of another form: the decoder's own would
	// quote the body's member names.
	if err == nil && (json.Unmarshal(data, &body, json.RejectUnknownMembers(true)) != nil ||
		len(body.Streams) > liveMaxStreams || slices.ContainsFunc(body.Streams, func(id uint32) bool { return id == 0 || id > maxAttachID })) {
		err = errors.New(`the body is {"conn": CONN, "streams": [ID...]}, at most 32 ids from 1 to 2^31-1`)
	}
	if err != nil {
		refuseBody(rw, r, err)
		return
	}
	hub.detach(body.Conn, body.Streams)
	rw.WriteHeader(http.StatusNoContent)
}

// attach takes the id of a stream, which stop stops, on the connection
// connID for a request of the session id session, and returns the
// connection; or the refusal, attachStale for a connection unknown, ended
// or of another session, attachFull for one that holds liveMaxStreams
// streams or the id.
func (h *liveHub) attach(connID, session string, id uint32, stop context.CancelFunc) (*liveConn, string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	c := h.byID[connID]
	switch {
	case c == nil || c.session != session || c.kick != "" || c.w == nil:
		return nil, attachStale
	case len(c.streams) >= liveMaxStreams || c.streams[id] != nil:
		return nil, attachFull
	}
	c.streams[id] = stop
	return c, ""
}

// holdsStreams reports whether c holds an attached stream.
func (h *liveHub) holdsStreams(c *liveConn) bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	return len(c.streams) > 0
}

// endStream frees the id of an attached stream of c that ended, and stops
// it.
func (h *liveHub) endStream(c *liveConn, id uint32) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if stop := c.streams[id]; stop != nil {
		stop()
		delete(c.streams, id)
	}
}

// detach stops the attached streams ids of the connection connID, those it
// holds; each frees its id when it ends.
func (h *liveHub) detach(connID string, ids []uint32) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if c := h.byID[connID]; c != nil {
		for _, id := range ids {
			if stop := c.streams[id]; stop != nil {
				stop()
			}
		}
	}
}

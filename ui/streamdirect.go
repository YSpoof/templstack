package ui

import (
	"encoding/json/v2"
	"errors"
	"log/slog"
	"net/http"
	"time"
)

// directSink writes a stream's frames in its own answer: the header with
// the first frame, then a line per frame, ["value", TYPE, VALUE] for a
// value.
type directSink struct {
	rw   http.ResponseWriter
	rc   *http.ResponseController
	r    *http.Request
	name string
	// failed is the function's own failure before a first frame, nil for
	// none, of a request whose context ended (gone).
	failed error
	// unsupported is set once a writer without Flush or a write deadline
	// was logged: once per stream.
	unsupported bool
}

func (s *directSink) begin() bool {
	h := s.rw.Header()
	h.Set("Content-Type", "application/x-ndjson")
	h.Set("X-Content-Type-Options", "nosniff")
	// nginx and other proxies would deliver the stream at its end.
	h.Set("X-Accel-Buffering", "no")
	s.rw.WriteHeader(http.StatusOK)
	return true
}

func (s *directSink) frame(kind string, typed []any) ([]byte, error) {
	if kind == frameValue {
		return json.Marshal([]any{frameValue, typed[0], typed[1]})
	}
	return json.Marshal([]string{kind})
}

func (s *directSink) write(frame []byte) bool {
	// Cleared after the write: on HTTP/2 a deadline is a timer that resets
	// the stream when it fires, a write under way or not, so a stream quiet
	// for longer would be cut.
	s.setDeadline(time.Now().Add(writeTimeout()))
	defer s.setDeadline(time.Time{})
	if _, err := s.rw.Write(append(frame, '\n')); err != nil {
		return false
	}
	switch err := s.rc.Flush(); {
	case errors.Is(err, http.ErrNotSupported):
		s.notSupported("Flush; the frames arrive at the end")
	case err != nil:
		return false
	}
	return true
}

// gone answers 503 to a client still there and has the error hook told of
// the function's own failure with it. A client that left is answered
// nothing, and nothing is told: any client can leave.
func (s *directSink) gone() {
	gone := clientGone(s.r)
	if s.failed != nil && !gone {
		logFailure(s.r, Failure{Kind: "stream", Name: s.name, Status: endedStatus(gone), Err: s.failed}, "ui: stream failed", "stream", s.name, "error", s.failed)
	}
	answerContextDone(s.rw, s.r, gone)
}

// setDeadline sets the write deadline of the answer, or clears it for a
// zero t. Not every writer supports a deadline: then the server's
// WriteTimeout stays in force.
func (s *directSink) setDeadline(t time.Time) {
	if err := s.rc.SetWriteDeadline(t); err != nil {
		s.notSupported("a write deadline; the server's WriteTimeout stays in force")
	}
}

// notSupported says once per stream, at debug level, what the response
// writer lacks: a wrapper without Unwrap, or a server without deadlines.
func (s *directSink) notSupported(what string) {
	if s.unsupported {
		return
	}
	s.unsupported = true
	slog.DebugContext(s.r.Context(), "ui: the stream's response writer has no "+what, "stream", s.name)
}

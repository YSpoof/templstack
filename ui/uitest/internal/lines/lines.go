// Package lines holds the writer of uitest.Client.Live, outside the
// package's public surface.
package lines

import (
	"bytes"
	"net/http"
	"sync"
)

// Writer is the response writer of an answer read line by line: it hands
// each line to Lines, and keeps the status and what is not a line yet.
type Writer struct {
	mu     sync.Mutex
	header http.Header
	status int
	rest   []byte
	Lines  chan []byte
}

// New returns a writer whose lines go to a channel of size lines.
func New(lines int) *Writer {
	return &Writer{header: http.Header{}, Lines: make(chan []byte, lines)}
}

// Header returns the answer's header.
func (w *Writer) Header() http.Header { return w.header }

// WriteHeader records the first status.
func (w *Writer) WriteHeader(status int) {
	if w.status == 0 {
		w.status = status
	}
}

// Write hands each line the bytes complete to Lines, waiting for room.
func (w *Writer) Write(b []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.WriteHeader(http.StatusOK)
	w.rest = append(w.rest, b...)
	for i := bytes.IndexByte(w.rest, '\n'); i >= 0; i = bytes.IndexByte(w.rest, '\n') {
		w.Lines <- bytes.Clone(w.rest[:i])
		w.rest = w.rest[i+1:]
	}
	return len(b), nil
}

// Flush has nothing to flush: each line is handed over as it is written.
func (w *Writer) Flush() {}

// Ended returns the status and what was written after the last line, once
// the handler returned.
func (w *Writer) Ended() (status int, rest []byte) {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.status, w.rest
}

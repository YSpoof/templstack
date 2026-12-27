package ui

import (
	"log/slog"
	"net/http"
	"sync/atomic"
)

// answerWriter is the writer a resource's chain writes through
// (serveResourceChain). Once the read behind the chain answered, what the
// chain writes is dropped: a status, bytes or a flush, so its middleware
// never changes the status or the body of the items, which the endpoint
// wrote inside the chain and a batch writes after every chain returned.
// The first dropped write that would change the answer is logged, as the
// application's mistake. The header map stays the answer's: a line added
// to it goes out with the items, as far as the answer still can send it.
type answerWriter struct {
	http.ResponseWriter
	r *http.Request
	// name is the resource; dir the directory whose middleware it runs
	// behind, for the message.
	name, dir string
	// wrote is set by the first write that passes; answered once the read
	// answered; told once the drop is logged.
	wrote, answered, told atomic.Bool
}

func (w *answerWriter) WriteHeader(status int) {
	if w.dropped(status != http.StatusOK) {
		return
	}
	w.wrote.Store(true)
	w.ResponseWriter.WriteHeader(status)
}

func (w *answerWriter) Write(b []byte) (int, error) {
	if w.dropped(len(b) > 0) {
		return len(b), nil
	}
	w.wrote.Store(true)
	return w.ResponseWriter.Write(b)
}

// FlushError is the flush of http.ResponseController, dropped once the
// read answered.
func (w *answerWriter) FlushError() error {
	if w.answered.Load() {
		return nil
	}
	w.wrote.Store(true)
	return http.NewResponseController(w.ResponseWriter).Flush()
}

// Unwrap returns the writer underneath, for http.ResponseController.
func (w *answerWriter) Unwrap() http.ResponseWriter { return w.ResponseWriter }

// dropped reports whether the read answered, so a write is dropped, and
// logs the first drop of a write that changes the answer, once.
func (w *answerWriter) dropped(changes bool) bool {
	if !w.answered.Load() {
		return false
	}
	if changes && !w.told.Swap(true) {
		slog.WarnContext(w.r.Context(), "ui: the middleware of "+w.dir+" wrote after the resource "+w.name+" had answered: dropped")
	}
	return true
}

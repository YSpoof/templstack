package ui

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// answerWriter, the writer a resource's chain writes through: until the
// read answered everything passes, a flush included; after, a flush is
// dropped as a status and bytes are, with no log line, while a drop that
// changes the answer is logged once.
func TestAnswerWriterFlush(t *testing.T) {
	log := captureCallLog(t)
	r := httptest.NewRequest(http.MethodPost, resourcePath+"uiResourceTest.rows", nil)
	rec := httptest.NewRecorder()
	w := &answerWriter{ResponseWriter: rec, r: r, name: "uiResourceTest.rows", dir: "test"}
	if err := w.FlushError(); err != nil || !rec.Flushed || !w.wrote.Load() {
		t.Errorf("before the answer: err %v, flushed %v, wrote %v", err, rec.Flushed, w.wrote.Load())
	}
	later := httptest.NewRecorder()
	w = &answerWriter{ResponseWriter: later, r: r, name: "uiResourceTest.rows", dir: "test"}
	w.answered.Store(true)
	if err := w.FlushError(); err != nil || later.Flushed || w.wrote.Load() {
		t.Errorf("after the answer: err %v, flushed %v, wrote %v; want nil, a dropped flush", err, later.Flushed, w.wrote.Load())
	}
	if err := http.NewResponseController(w).Flush(); err != nil || later.Flushed {
		t.Errorf("through the controller: err %v, flushed %v", err, later.Flushed)
	}
	if log.Len() != 0 {
		t.Errorf("a dropped flush is logged: %s", log)
	}
	// What would change the answer is logged once.
	w.WriteHeader(http.StatusTeapot)
	_, _ = w.Write([]byte("late"))
	if later.Code != http.StatusOK || later.Body.Len() != 0 || strings.Count(log.String(), "wrote after the resource uiResourceTest.rows had answered") != 1 {
		t.Errorf("%d %q, log %s", later.Code, later.Body, log)
	}
}

// A resource's middleware that writes, flushes and sets a status after
// next returned changes nothing of the answer of the endpoint, which the
// resource wrote inside the chain: no flush reaches the client's writer
// before the answer is complete.
func TestResourceChainLateWritesDropped(t *testing.T) {
	captureCallLog(t)
	plain := postResource("uiResourceTest.rows", `[["1"]]`, nil)
	withResourceChain(t, "uiResourceTest.rows", func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
			next.ServeHTTP(rw, r)
			rw.WriteHeader(http.StatusTeapot)
			_, _ = rw.Write([]byte("late"))
			_ = http.NewResponseController(rw).Flush()
		})
	})
	rw := postResource("uiResourceTest.rows", `[["1"]]`, nil)
	if rw.Code != plain.Code || rw.Body.String() != plain.Body.String() || rw.Flushed != plain.Flushed {
		t.Errorf("%d %q flushed %v, without the late writes %d %q flushed %v", rw.Code, rw.Body, rw.Flushed, plain.Code, plain.Body, plain.Flushed)
	}
}

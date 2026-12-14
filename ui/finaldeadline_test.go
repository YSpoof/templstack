package ui

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

// The end of a held answer, which net/http writes after the handler
// returns (HTTP/1.1's last chunk), has a write deadline: a client that
// stopped reading cannot hold the goroutine in that write.

// deadlineRecorder records the write deadlines set through
// http.ResponseController.
type deadlineRecorder struct {
	*httptest.ResponseRecorder
	mu       sync.Mutex
	deadline time.Time
	set      int
}

func newDeadlineRecorder() *deadlineRecorder {
	return &deadlineRecorder{ResponseRecorder: httptest.NewRecorder()}
}

func (d *deadlineRecorder) SetWriteDeadline(t time.Time) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.deadline, d.set = t, d.set+1
	return nil
}

// wantFinalDeadline checks that the last deadline set before the handler
// returned is about streamWriteTimeout from returned.
func (d *deadlineRecorder) wantFinalDeadline(t *testing.T, what string, returned time.Time) {
	t.Helper()
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.set == 0 {
		t.Fatalf("%s: no write deadline set", what)
	}
	if d.deadline.IsZero() {
		t.Fatalf("%s: the write deadline is cleared after the handler returned", what)
	}
	if left := d.deadline.Sub(returned); left <= 0 || left > streamWriteTimeout {
		t.Errorf("%s: deadline %v after the return, want within %v", what, left, streamWriteTimeout)
	}
}

// postWith returns a POST of body to path with the headers the runtime
// sends, under ctx.
func postWith(ctx context.Context, path, body string) *http.Request {
	r := httptest.NewRequestWithContext(ctx, http.MethodPost, path, strings.NewReader(body))
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("X-Templstack-Request", "1")
	r.Header.Set("Sec-Fetch-Site", "same-origin")
	return r
}

// A live connection's answer: one that keeps no name, and one the client
// leaves.
func TestFinalDeadlineLive(t *testing.T) {
	withLiveTimes(t, time.Hour, time.Hour)
	for _, tc := range []struct{ what, body string }{
		{"refused", `{"shards":{"uiLiveTest.unknown":0}}`},
		{"lost", liveBody("uiLiveTest.public")},
	} {
		ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
		rw := newDeadlineRecorder()
		Assets().ServeHTTP(rw, postWith(ctx, livePath, tc.body))
		returned := time.Now()
		cancel()
		if !strings.HasPrefix(rw.Body.String(), `["open",`) {
			t.Fatalf("%s: %d %q", tc.what, rw.Code, rw.Body)
		}
		rw.wantFinalDeadline(t, "live "+tc.what, returned)
	}
}

// A stream's answer: frames and their end, and a failure before the first
// frame.
func TestFinalDeadlineStream(t *testing.T) {
	for _, tc := range []struct{ name, body, want string }{
		{"uiStreamTest.rows", `["3"]`, `["end"]`},
		{"uiStreamTest.failBefore", `[]`, ""},
	} {
		rw := newDeadlineRecorder()
		newStreamHandler().ServeHTTP(rw, postWith(context.Background(), streamPath+tc.name, tc.body))
		returned := time.Now()
		if !strings.Contains(rw.Body.String(), tc.want) {
			t.Fatalf("%s: %d %q", tc.name, rw.Code, rw.Body)
		}
		rw.wantFinalDeadline(t, tc.name, returned)
	}
}

// The development event stream's answer, which ends when the client
// leaves.
func TestFinalDeadlineDevEvents(t *testing.T) {
	setDev(t, true)
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	r := httptest.NewRequestWithContext(ctx, http.MethodGet, devEventsPath, nil)
	r.Host = "localhost"
	rw := newDeadlineRecorder()
	serveDevEvents(rw, r)
	returned := time.Now()
	if !strings.Contains(rw.Body.String(), buildID) {
		t.Fatalf("%d %q", rw.Code, rw.Body)
	}
	rw.wantFinalDeadline(t, "dev events", returned)
}

package ui

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"
)

// The resources and the procedure of the test of a riding read that ends
// its request: the slow resource takes longer than the deadline its chain
// sets.
var (
	rideSlow = NewResource0("uiRideDeadline.slow", func(cx *Cx) (int, error) {
		time.Sleep(80 * time.Millisecond)
		return 1, nil
	})
	rideFast = NewResource0("uiRideDeadline.fast", func(cx *Cx) (int, error) { return 2, nil })
	_        = NewProc0("uiRideDeadline.add", func(cx *Cx) int {
		cx.Refresh(rideSlow, rideFast)
		return 3
	}, Refreshes(rideSlow, rideFast))
)

// withDeadline is middleware that gives the request of the resource name a
// deadline of 20 ms, as a timeout middleware does.
func withDeadline(t *testing.T, name string) {
	withResourceChain(t, name, func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
			ctx, cancel := context.WithTimeout(r.Context(), 20*time.Millisecond)
			defer cancel()
			next.ServeHTTP(rw, r.WithContext(ctx))
		})
	})
}

// A riding read whose resource ends its request (the deadline of its
// chain passed while it ran) rides in no answer: its item is null, so the
// browser asks for it and gets the endpoint's 503; the other resource's
// item and the mutation's result stand. When it is the only one riding,
// nothing carries and the answer is the plain one.
func TestResourceRideDeadlineEndsTheRead(t *testing.T) {
	withDeadline(t, "uiRideDeadline.slow")
	slow, fast := `["uiRideDeadline.slow",[]]`, `["uiRideDeadline.fast",[]]`
	rw := postCallTo(Assets(), "uiRideDeadline.add", rideBody(`[]`, slow, fast), nil)
	result, items, _ := rideAnswer(t, rw)
	if got, want := strings.Join(items, ","), `null,["i","2"]`; result != `["i","3"]` || got != want {
		t.Errorf("result %s, items %s; want [\"i\",\"3\"], %s", result, got, want)
	}
	rw = postCallTo(Assets(), "uiRideDeadline.add", rideBody(`[]`, slow), nil)
	if rw.Code != http.StatusOK || rw.Body.String() != `["i","3"]` {
		t.Errorf("slow alone: %d %q, want the plain answer", rw.Code, rw.Body)
	}
	// The endpoint's own answer for the same read: 503.
	if rw := postResource("uiRideDeadline.slow", `[[]]`, nil); rw.Code != http.StatusServiceUnavailable {
		t.Errorf("endpoint: %d %q", rw.Code, rw.Body)
	}
}

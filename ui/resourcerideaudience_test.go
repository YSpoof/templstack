package ui

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"testing"
)

// The live resource of the test of a rider's audience: its own middleware
// names the account (X-Account), as a sign-in check does, and the
// procedure that refreshes it is behind no middleware.
var (
	rideGuardedRows = NewResource0("uiRideAudienceTest.rows", func(cx *Cx) (string, error) {
		return "rows of " + testAccountOf(cx.Context()), nil
	}, Live(Audience(testAccountOf)))

	_ = NewProc0("uiRideAudienceTest.save", func(cx *Cx) string {
		cx.Refresh(rideGuardedRows)
		return ""
	}, Refreshes(rideGuardedRows))
)

// A rider's generation is the one of the audience its resource's own
// middleware hands on, the audience of the page's live connection
// (handsOn), also when the mutation is behind other middleware: the
// answer's generation is the one the connection's frames carry, so the
// frame of the mutation's own change asks nothing.
func TestResourceRideLiveAudienceBehindItsChain(t *testing.T) {
	const name = "uiRideAudienceTest.rows"
	withResourceChain(t, name, func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
			next.ServeHTTP(rw, r.WithContext(context.WithValue(r.Context(), testAccountKey{}, r.Header.Get("X-Account"))))
		})
	})
	key := liveResourceKey(name)
	hub.mu.Lock()
	hub.frameFor(hub.name(key), key, "rc1")
	hub.mu.Unlock()
	gen := hub.generationFor(key, "rc1")
	if gen == hub.generation(key) {
		t.Fatal("the audience has no generation of its own")
	}
	rw := postCallTo(Assets(), "uiRideAudienceTest.save", rideBody(`[]`, `["`+name+`",[]]`), as("rc1"))
	if want := fmt.Sprintf(`{"result":["t",""],"resources":[["t","rows of rc1"]],"live":[[%q,%d]]}`, name, gen); rw.Body.String() != want {
		t.Errorf("%q\nwant %q", rw.Body, want)
	}
	// An audience that fails behind the chain leaves the reads out, logged.
	log := captureCallLog(t)
	rw = postCallTo(Assets(), "uiRideAudienceTest.save", rideBody(`[]`, `["`+name+`",[]]`), as("long"))
	if rw.Body.String() != `["t",""]` || rw.Header().Get(resourcesHeader) != name {
		t.Errorf("a failing audience: %q %v", rw.Body, rw.Header())
	}
	if n := strings.Count(log.String(), "level=ERROR"); n != 1 || !strings.Contains(log.String(), name) {
		t.Errorf("the failing audience is logged %d times: %s", n, log)
	}
}

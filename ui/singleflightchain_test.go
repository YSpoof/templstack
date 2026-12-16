package ui_test

import (
	"net/http"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/yspoof/templstack/ui/gen"
	_ "github.com/yspoof/templstack/ui/internal/mwtest/admin/flight" // for its procedure
	_ "github.com/yspoof/templstack/ui/internal/mwtest/outside"      // for its procedure
)

// flightChain puts admin/flight behind admin's chain and one more
// middleware.
var flightChain = gen.Chain(adminChain, mwPkg+"/admin/flight", logRequests)

// flightWarnRuns counts the runs of TestSingleFlightBehindMiddleware.
var flightWarnRuns atomic.Int64

// flightBody is a call without arguments carrying instance 1 of the
// guarded shard mw.admin.stats.
const flightBody = `{"args":[],"shards":[{"name":"mw.admin.stats","request":{"instance":"1","args":[],"signals":{}}}]}`

// Scenarios "Shard behind other middleware" and the requirement "Inline
// renders run behind the shard's own checks": a shard renders inline only
// when its whole chain ran for the call's request, as the start of the
// call's chain; the shard's middleware never runs again for it.
func TestSingleFlightBehindMiddleware(t *testing.T) {
	log := captureLog(t)
	_ = flightChain
	for _, c := range []struct {
		proc   string
		inline bool
		runs   int64
	}{
		{"mw.admin.flight", true, 1},
		{"mw.admin.flight.deeper", true, 1},
		{"mw.outside.flight", false, 0},
		{"mw.outside.flight", false, 0},
	} {
		before := middlewareRuns.Load()
		rw := post(assets, "/_templstack/call/"+c.proc, flightBody, "ana", nil)
		body := rw.Body.String()
		if rw.Code != http.StatusOK || rw.Header().Get("X-Templstack-Refresh") != "mw.admin.stats" || middlewareRuns.Load()-before != c.runs {
			t.Errorf("%s: %d %q %v, middleware runs %d", c.proc, rw.Code, body, rw.Header(), middlewareRuns.Load()-before)
		}
		if got := strings.Contains(body, `"shards":[{"name":"mw.admin.stats","instance":"1","html":"stats of ana"`); got != c.inline {
			t.Errorf("%s: inline %v, want %v: %s", c.proc, got, c.inline, body)
		}
	}
	// Once per procedure and shard in the process: in the first run only.
	want := 0
	if flightWarnRuns.Add(1) == 1 {
		want = 1
	}
	if n := strings.Count(log.String(), "behind middleware that did not run"); n != want || want == 1 && !strings.Contains(log.String(), "mw.outside.flight") {
		t.Errorf("%d warnings, want %d: %s", n, want, log)
	}
	// Signed out: the call's own chain redirects; nothing renders.
	wantRedirectAnswer(t, "signed out", post(assets, "/_templstack/call/mw.admin.flight", flightBody, "", nil), "/signin")
}

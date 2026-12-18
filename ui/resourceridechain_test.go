package ui_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/yspoof/templstack/ui/gen"
)

// panickyChain puts mwtest/panicky behind a middleware that panics.
var panickyChain = gen.Chain(nil, mwPkg+"/panicky", func(http.Handler) http.Handler {
	return http.HandlerFunc(func(http.ResponseWriter, *http.Request) { panic("middleware panic") })
})

// Scenario "Each read passes its own chain": a read that rides runs behind
// its resource's whole chain, against the endpoint's request, once; a
// chain that refuses leaves it out, and the mutation stands. Nothing the
// call's chain stored, and no header the read's chain set, crosses over.
func TestResourceRideBehindItsChain(t *testing.T) {
	const stats = `{"args":[],"resources":[["mw.admin.rideStats",[]]]}`
	before := middlewareRuns.Load()
	rw := post(assets, "/_templstack/call/mw.outside.ride", stats, "ana", nil)
	if rw.Code != http.StatusOK || rw.Body.String() != `{"result":["i","1"],"resources":[["t","stats of ana"]]}` || middlewareRuns.Load()-before != 1 {
		t.Errorf("a user: %d %q, middleware runs %d", rw.Code, rw.Body, middlewareRuns.Load()-before)
	}
	for _, user := range []string{"", "forbidden", "evil"} {
		rw := post(assets, "/_templstack/call/mw.outside.ride", stats, user, nil)
		if rw.Code != http.StatusOK || rw.Body.String() != `["i","1"]` || rw.Header().Get("X-Templstack-Resources") != "mw.admin.rideStats" {
			t.Errorf("user %q: %d %q %v", user, rw.Code, rw.Body, rw.Header())
		}
	}
	rw = post(assets, "/_templstack/call/mw.admin.ride", `{"args":[],"resources":[["mw.public.rideWho",[]]]}`, "ana", nil)
	if rw.Code != http.StatusOK || rw.Body.String() != `{"result":["t","ana"],"resources":[["t","@/_templstack/resource/mw.public.rideWho"]]}` || rw.Header().Get("X-Log") != "" {
		t.Errorf("the call's user: %d %q %v", rw.Code, rw.Body, rw.Header())
	}
}

// Scenario "A middleware that panics": the read is left out and logged,
// the other resource rides, and the mutation's answer stands.
func TestResourceRidePanickingChain(t *testing.T) {
	log := captureLog(t)
	_ = panickyChain
	rw := post(assets, "/_templstack/call/mw.outside.rideBoom", `{"args":[],"resources":[["mw.panicky.boom",[]],["mw.admin.rideStats",[]]]}`, "ana", nil)
	if rw.Code != http.StatusOK || rw.Body.String() != `{"result":["i","1"],"resources":[null,["t","stats of ana"]]}` {
		t.Errorf("%d %q", rw.Code, rw.Body)
	}
	if !strings.Contains(log.String(), "middleware panic") || !strings.Contains(log.String(), "mw.panicky.boom") {
		t.Errorf("the panic is not logged: %s", log)
	}
}

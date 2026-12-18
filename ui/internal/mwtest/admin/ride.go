package admin

import (
	"github.com/yspoof/templstack/ui"
	"github.com/yspoof/templstack/ui/internal/mwtest"
	"github.com/yspoof/templstack/ui/internal/mwtest/public"
)

// RideStats is a resource behind admin's chain: it shows the user that
// chain handed on.
var RideStats = ui.NewResource0("mw.admin.rideStats", func(cx *ui.Cx) (string, error) {
	return "stats of " + mwtest.User(cx.Context()), nil
})

// Ride refreshes public's RideWho, which it declares with ui.Refreshes:
// the read rides in its answer, behind public's chain, and never sees the
// user admin's chain handed on to the call.
var Ride = ui.NewProc0("mw.admin.ride", func(cx *ui.Cx) string {
	cx.Refresh(public.RideWho)
	return mwtest.User(cx.Context())
}, ui.Refreshes(public.RideWho))

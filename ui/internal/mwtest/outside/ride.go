package outside

import (
	"github.com/yspoof/templstack/ui"
	"github.com/yspoof/templstack/ui/internal/mwtest/admin"
	"github.com/yspoof/templstack/ui/internal/mwtest/panicky"
)

// Ride refreshes admin's RideStats, which its own request does not guard:
// the read rides in its answer only when admin's chain passes it.
var Ride = ui.NewProc0("mw.outside.ride", func(cx *ui.Cx) int {
	cx.Refresh(admin.RideStats)
	return 1
}, ui.Refreshes(admin.RideStats))

// RideBoom refreshes panicky's Boom, whose middleware panics, and admin's
// RideStats: the first is left out, the second rides.
var RideBoom = ui.NewProc0("mw.outside.rideBoom", func(cx *ui.Cx) int {
	cx.Refresh(panicky.Boom, admin.RideStats)
	return 1
}, ui.Refreshes(panicky.Boom, admin.RideStats))

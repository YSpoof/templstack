package fixture

import (
	"github.com/yspoof/templstack/ui"
	"github.com/yspoof/templstack/ui/uitest/internal/fixture/data/guarded"
)

// RideSecret refreshes guarded.Secret from outside its guard: the read
// rides in the answer only when the guard, the resource's own middleware,
// hands the request on.
var RideSecret = ui.NewProc0("fixture.rideSecret", func(cx *ui.Cx) int {
	cx.Refresh(guarded.Secret)
	return 1
}, ui.Refreshes(guarded.Secret))

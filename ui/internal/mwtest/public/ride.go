package public

import (
	"github.com/yspoof/templstack/ui"
	"github.com/yspoof/templstack/ui/internal/mwtest"
)

// RideWho shows the user its context carries and the path of its request.
var RideWho = ui.NewResource0("mw.public.rideWho", func(cx *ui.Cx) (string, error) {
	return mwtest.User(cx.Context()) + "@" + cx.Request().URL.Path, nil
})

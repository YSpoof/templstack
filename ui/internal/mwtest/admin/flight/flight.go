// Package flight is below admin, behind admin's middleware and one more of
// its own: the tests register its chain.
package flight

import (
	"github.com/yspoof/templstack/ui"
	"github.com/yspoof/templstack/ui/internal/mwtest"
	"github.com/yspoof/templstack/ui/internal/mwtest/admin"
)

// Deeper refreshes admin's Stats, whose chain starts the chain of this
// package: its answer carries the render.
var Deeper = ui.NewProc0("mw.admin.flight.deeper", func(cx *ui.Cx) string {
	cx.Refresh(admin.Stats)
	return mwtest.User(cx.Context())
}, ui.Refreshes(admin.Stats))

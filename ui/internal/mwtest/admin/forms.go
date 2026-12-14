package admin

import (
	"sync/atomic"

	"github.com/yspoof/templstack/ui"
)

// PurgeRuns counts the runs of the form Purge.
var PurgeRuns atomic.Int64

// Purge is a form of the guarded directory: it is submitted only behind
// the directory's chain.
var Purge = ui.NewForm("mw.admin.purge", func(cx *ui.Cx, in struct{ What string }) error {
	PurgeRuns.Add(1)
	cx.Redirect("/admin")
	return nil
})

package shared

import (
	"sync/atomic"

	"github.com/yspoof/templstack/ui"
)

// OpenRuns counts the runs of the form OpenForm.
var OpenRuns atomic.Int64

// OpenForm is a form of a package outside every tree: any page may hold it.
var OpenForm = ui.NewForm("mw.shared.openForm", func(cx *ui.Cx, in struct{ What string }) error {
	OpenRuns.Add(1)
	return nil
})

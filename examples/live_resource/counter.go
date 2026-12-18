package main

import (
	"sync/atomic"

	"github.com/yspoof/templstack/ui"
)

// count is the data every page shows: it changes on the server.
var count atomic.Int64

// counter is the count, a live resource: a page that shows it names it on
// its live connection, and each ui.Invalidate makes every such page ask
// again for it, through the resource's endpoint. The frame carries no data.
var counter = ui.NewResource0("counter.value", func(cx *ui.Cx) (int, error) {
	return int(count.Load()), nil
}, ui.Live())

// increment adds one to the count and tells every page that shows it. The
// page that clicked gets the new count in the call's answer (ui.Refreshes,
// cx.Refresh) with the generation of this invalidation, so the frame of it
// asks nothing there; every other page asks once.
var increment = ui.NewProc0("counter.increment", func(cx *ui.Cx) int {
	n := count.Add(1)
	ui.Invalidate(counter)
	cx.Refresh(counter)
	return int(n)
}, ui.Refreshes(counter))

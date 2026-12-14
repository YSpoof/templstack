// Package misc is a feature package that no tree attaches: its
// declarations belong to no tree.
package misc

import (
	"sync/atomic"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/ui"
)

// Runs counts the runs of the package's functions.
var Runs atomic.Int64

var (
	// Ping is a procedure of no tree.
	Ping = ui.NewProc0("misc.ping", func(*ui.Cx) string { Runs.Add(1); return "pong" })
	// Stats is a shard of no tree.
	Stats = ui.NewShard0("misc.stats", func() templ.Component { Runs.Add(1); return templ.Raw("stats") })
	// Contact is a form of no tree.
	Contact = ui.NewForm("misc.contact", func(*ui.Cx, struct{ Message string }) error { Runs.Add(1); return nil })
)

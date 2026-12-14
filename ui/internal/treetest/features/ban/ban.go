// Package ban is a feature package outside the trees that web/admin
// attaches: its declarations are behind the middleware of admin.
package ban

import (
	"sync/atomic"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/ui"
)

// Runs counts the runs of the package's functions.
var Runs atomic.Int64

var (
	// User is a procedure of the attached package.
	User = ui.NewProc0("ban.user", func(*ui.Cx) string { Runs.Add(1); return "banned" })
	// List is a shard of the attached package.
	List = ui.NewShard0("ban.list", func() templ.Component { Runs.Add(1); return templ.Raw("list") })
	// Reason is a form of the attached package.
	Reason = ui.NewForm("ban.reason", func(*ui.Cx, struct{ Why string }) error { Runs.Add(1); return nil })
)

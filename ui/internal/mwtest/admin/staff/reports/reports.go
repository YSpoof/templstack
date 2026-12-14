// Package reports is below two guards, admin and staff, and has no chain
// of its own: its procedures are behind the chain of staff, which holds
// admin's.
package reports

import (
	"github.com/yspoof/templstack/ui"
	"github.com/yspoof/templstack/ui/internal/mwtest"
	"github.com/yspoof/templstack/ui/internal/mwtest/public"
)

// Hidden returns the user of its request.
var Hidden = ui.NewProc0("mw.reports.hidden", func(cx *ui.Cx) string { return mwtest.User(cx.Context()) })

// TwoChains creates a procedure through public, a package of another
// chain.
func TwoChains() { public.Create("mw.reports.twochains") }

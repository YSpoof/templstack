// Package users is below admin without middleware of its own: its chain is
// that of admin.
package users

import (
	"github.com/yspoof/templstack/ui"
	"github.com/yspoof/templstack/ui/internal/mwtest"
)

// Make creates a procedure that returns the user.
func Make(name string) ui.Proc0[string] {
	return ui.NewProc0(name, func(cx *ui.Cx) string { return mwtest.User(cx.Context()) })
}

// Package late is a directory whose chain the tests register after its
// procedures exist, and after the chain of late/caller, so that its
// registration meets a procedure of two chains among many of its own.
package late

import (
	"strconv"

	"github.com/yspoof/templstack/ui"
)

// Own is the number of procedures late creates on its own:
// mw.late.own0 and so on.
const Own = 30

func init() {
	for i := range Own {
		Create("mw.late.own" + strconv.Itoa(i))
	}
}

// Create creates a procedure, for whichever package calls it.
func Create(name string) { ui.NewProc0(name, func(*ui.Cx) string { return "created" }) }

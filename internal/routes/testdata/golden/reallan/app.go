// Package reallan is the second tree of the real ui beside realattach: it
// imports realmisc without attaching it.
package reallan

import (
	_ "github.com/yspoof/templstack/internal/routes/testdata/attachlib/realmisc"
	"github.com/yspoof/templstack/ui"
)

var open = ui.NewProc0("reallan.open", func(*ui.Cx) string { return "lan" })

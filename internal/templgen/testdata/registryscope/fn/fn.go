// Package fn declares one procedure name at its top level and again in
// places the generator does not read: inside a function other than init,
// inside a function literal called in a declaration, and inside a nested
// statement of init. None of them is reported at generation; the second run
// of such a declaration panics at start, as the program's first use of it.
package fn

import (
	"os"

	"github.com/yspoof/templstack/ui"
)

var first = ui.NewProc0("scope.fn", func(cx *ui.Cx) int { return 1 })

// register is not init: what it declares is not read.
func register() {
	_ = ui.NewProc0("scope.fn", func(cx *ui.Cx) int { return 2 })
}

var viaLiteral = func() ui.Proc0[int] {
	return ui.NewProc0("scope.fn", func(cx *ui.Cx) int { return 3 })
}

var later any

func init() {
	if len(os.Args) < 0 { // a nested statement of init is not read either
		later = ui.NewProc0("scope.fn", func(cx *ui.Cx) int { return 4 })
	}
}

var _, _ = register, viaLiteral

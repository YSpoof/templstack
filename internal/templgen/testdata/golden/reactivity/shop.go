// Package reactivity uses each form of client reactivity.
package reactivity

import "github.com/yspoof/templstack/ui"

type item struct {
	Name  string
	Price float64
}

var save = ui.NewProc1("templgenTest.save", func(cx *ui.Cx, n int) int { return n })

// Package switchblocks holds every shape of a switch over state: a switch
// is a block when its tag or any of its case expressions reads state.
package switchblocks

import "github.com/yspoof/templstack/ui"

// Listen is what a dialog shows: its phase picks the body.
type Listen struct {
	Phase string
	Count int
}

// The resources are never served: the package is generated, not run.
var listen = ui.NewResource0("templgenTest.listen", func(cx *ui.Cx) (Listen, error) { return Listen{}, nil })

func half(n int) int { return n / 2 }

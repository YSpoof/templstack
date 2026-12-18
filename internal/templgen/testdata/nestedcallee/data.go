// Package nestedcallee has pages that call components of another package
// of the module that pass what they are given on to a second component.
package nestedcallee

import (
	"github.com/yspoof/templstack/internal/templgen/testdata/nestedcallee/base"
	"github.com/yspoof/templstack/ui"
)

var items = ui.NewResource0("nestedcallee.items", func(cx *ui.Cx) (base.Item, error) { return base.Item{}, nil })

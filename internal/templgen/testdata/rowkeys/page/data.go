package page

import (
	"github.com/yspoof/templstack/internal/templgen/testdata/rowkeys/kit"
	"github.com/yspoof/templstack/ui"
)

// items is the list the views range over.
var items = ui.NewResource0("rowkeys.items", func(cx *ui.Cx) ([]kit.Item, error) { return nil, nil })

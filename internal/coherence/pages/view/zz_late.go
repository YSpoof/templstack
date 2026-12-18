package view

import (
	"github.com/a-h/templ"

	"github.com/yspoof/templstack/ui"
)

// lateList refreshes itself in its declaration's shape: assigned in init,
// in a file whose name sorts after every generated file of the package.
var lateList ui.Shard0

// lateAdd names lateList by address.
var lateAdd = ui.NewProc0("pages.lateAdd", func(cx *ui.Cx) bool { cx.Refresh(lateList); return true }, ui.Refreshes(&lateList))

func init() {
	lateList = ui.NewShard0("pages.lateList", func() templ.Component { return templ.NopComponent })
}

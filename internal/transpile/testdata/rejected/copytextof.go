package rejected

import (
	"github.com/yspoof/templstack/rx"
	"github.com/yspoof/templstack/ui"
)

// copyOf calls ui.CopyTextOf from a package function, which is pure.
func copyOf() bool { return ui.CopyTextOf(box) }

// copyTextOfCases call ui.CopyTextOf where it cannot run: a reactive
// expression reads no element.
var copyTextOfCases = []any{
	ui.CopyTextOf(box), // want "calling ui.CopyTextOf outside a handler"
	func() string { return rx.If(ui.CopyTextOf(box), "copied", "") }, // want "calling ui.CopyTextOf outside a handler"
	func() bool { return ui.CopyTextOf(box) }(),                      // want "calling ui.CopyTextOf outside a handler"
	func() { later := func() { ui.CopyTextOf(box) }; later() },       // want "calling ui.CopyTextOf in a nested function literal"
	func() { _ = copyOf() },                                          // want "calling ui.CopyTextOf in a package function"
	func(e rx.Event) { ui.CopyTextOf(box); e.PreventDefault() },      // want "would run after the event was handled"
}

package rejected

import (
	"github.com/yspoof/templstack/rx"
	"github.com/yspoof/templstack/ui"
)

var (
	feed    ui.Stream1[string, string]
	shown   rx.Signal[string]
	showRow = func(r string) {}
)

var streamCases = []any{
	func() { feed.Each("a", showRow) },                                                        // want "the last argument of Each must be a function literal"
	func() bool { feed.Each("a", func(r string) {}); return true }(),                          // want "calling a procedure outside a handler"
	func() { feed.Each("a", func(r string) { shown.Set(r); double.Call(1) }) },                // want "calling a procedure in a nested function literal"
	func() { f := func() { feed.Each("a", func(string) {}) }; f() },                           // want "calling a procedure in a nested function literal"
	func() { ui.NewStream0("x", func(cx *ui.Cx, send func(int) error) error { return nil }) }, // want "creating a procedure"
}

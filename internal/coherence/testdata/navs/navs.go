// Package navs holds handlers that navigate. It is type-checked and
// translated by nav_test.go, never compiled into a test: ui.Go, ui.Replace
// and ui.Back panic on the server, so there is no Go side; the JavaScript
// driver records the calls the translations make.
package navs

import (
	"github.com/yspoof/templstack/rx"
	"github.com/yspoof/templstack/ui"
)

const checkout = "https://pay.example/checkout"

// Handlers maps a test name to a handler.
var Handlers = map[string]any{
	"navGo":      func(id rx.Signal[int]) { ui.Go("/posts/" + rx.Format(id.Get())) },
	"navReplace": func() { ui.Replace("/done?a=1#top") },
	"navBack":    func() { ui.Back() },
	// The call starts the navigation and returns: the next statement runs.
	"navThen": func(out rx.Signal[string]) {
		ui.Go("/a")
		out.Set("after")
	},
	"navExternal": func() { ui.Go(checkout) },
	// A value computed in the browser goes as a path, without the
	// permission for an absolute URL.
	"navDynamic": func(target rx.Signal[string]) { ui.Replace(target.Get()) },
	// The function of an Effect, with a nested function literal.
	"navEffect": func(done bool) {
		visit := func(p string) { ui.Go(p) }
		if done {
			ui.Replace("/done")
			return
		}
		for i := 0; i < 2; i++ {
			visit("/step/" + rx.Format(i))
		}
	},
}

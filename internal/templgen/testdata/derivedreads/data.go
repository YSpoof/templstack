// Package derivedreads is a route tree of pages that declare a derived
// value over a resource: the server reads the resource where the Derived
// is declared, so the read is among the view's reads whether or not the
// first render shows the value.
package derivedreads

import "github.com/yspoof/templstack/ui"

var status = ui.NewResource0("derivedreads.status", func(cx *ui.Cx) (string, error) { return "ok", nil })

var count = ui.NewResource0("derivedreads.count", func(cx *ui.Cx) (int, error) { return 2, nil })

var item = ui.NewResource1("derivedreads.item", func(cx *ui.Cx, id string) (string, error) { return "item " + id, nil })

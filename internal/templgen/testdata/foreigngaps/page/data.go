// Package page holds blocks that call the components of kit and nogen,
// other packages of the module.
package page

import "github.com/yspoof/templstack/ui"

// ticks is the stream CallsTicker passes to kit.Ticker.
var ticks = ui.NewStream0("foreigngaps.ticks", func(cx *ui.Cx, send func(int) error) error { return send(1) })

// counts is the resource CallsCount passes to kit.Count.
var counts = ui.NewResource1("foreigngaps.counts", func(cx *ui.Cx, key string) (int, error) { return len(key), nil })

// Package streamtrigger starts a stream from a trigger, without a click.
package streamtrigger

import "github.com/yspoof/templstack/ui"

// Ticks sends a count until the client goes away.
var Ticks = ui.NewStream0("templgenTest.ticks", func(cx *ui.Cx, send func(int) error) error {
	<-cx.Done()
	return nil
})

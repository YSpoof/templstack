package main

import (
	"time"

	"github.com/yspoof/templstack/ui"
)

// clock sends the server's time, in UTC, at once and then every second: a
// stream that stays open. ui.NoLimit lifts its time limit; ui.Restart has
// the page start it again when it ends or fails, and after the server
// restarted. It sends its first value at once: until a stream's first
// frame the page cannot tell an open stream from one still connecting, so
// it keeps the busy mark and the last failure until then.
var clock = ui.NewStream0("streams.clock", func(cx *ui.Cx, send func(string) error) error {
	tick := time.NewTicker(time.Second)
	defer tick.Stop()
	for {
		if err := send(time.Now().UTC().Format(time.TimeOnly)); err != nil {
			return err
		}
		select {
		case <-cx.Done():
			return cx.Err()
		case <-tick.C:
		}
	}
}, ui.StreamLimits{Duration: ui.NoLimit, Values: ui.NoLimit}, ui.Restart)

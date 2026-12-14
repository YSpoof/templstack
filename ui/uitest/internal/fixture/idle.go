package fixture

import (
	"time"

	"github.com/yspoof/templstack/ui"
)

// Idle sends 1, waits 50 seconds, in which the framework sends three pings, sends 2
// and ends.
var Idle = ui.NewStream0("fixture.idle", func(cx *ui.Cx, send func(int) error) error {
	if err := send(1); err != nil {
		return err
	}
	time.Sleep(50 * time.Second)
	return send(2)
})

// Forever sends 1, 2, 3 and on, a second apart, until its client goes
// away.
var Forever = ui.NewStream0("fixture.forever", func(cx *ui.Cx, send func(int) error) error {
	for i := 1; ; i++ {
		select {
		case <-cx.Done():
			return cx.Err()
		case <-time.After(time.Second):
		}
		if err := send(i); err != nil {
			return err
		}
	}
}, ui.StreamLimits{Duration: ui.NoLimit})

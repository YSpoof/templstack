// Package player is the player bar the example's layouts show: where
// playback is, which a stream keeps current in the browser, and what is
// playing, a live shard that a skip invalidates.
package player

import (
	"math"
	"sync/atomic"
	"time"

	"github.com/yspoof/templstack/ui"
)

// Clock is the time playback follows; tests replace it.
var Clock = time.Now

// started is when playback started.
var started = time.Now()

// At returns where playback is, in whole seconds: what a render shows
// first, until the stream's first value.
func At() float64 { return math.Floor(Clock().Sub(started).Seconds()) }

// Starts counts the runs of the position stream.
var Starts atomic.Int64

// position sends where playback is, in tenths of a second, at once and
// then every tenth: a stream that stays open, started again by the page
// when it ends or fails (ui.Restart).
var position = ui.NewStream0("liveLayout.position", func(cx *ui.Cx, send func(float64) error) error {
	Starts.Add(1)
	tick := time.NewTicker(100 * time.Millisecond)
	defer tick.Stop()
	for {
		if err := send(math.Floor(Clock().Sub(started).Seconds()*10) / 10); err != nil {
			return err
		}
		select {
		case <-cx.Done():
			return cx.Err()
		case <-tick.C:
		}
	}
}, ui.StreamLimits{Duration: ui.NoLimit, Values: ui.NoLimit}, ui.Restart)

// tracks are what plays, one after the other; track is the one playing.
var (
	tracks = []string{"Overture", "Second movement", "Finale"}
	track  atomic.Int64
)

// Title returns the title of the track playing.
func Title() string { return tracks[track.Load()%int64(len(tracks))] }

// nowPlaying shows the track playing. It is live: next invalidates it, and
// every page showing it renders it again.
var nowPlaying = ui.NewShard0("liveLayout.now", Playing, ui.Live())

// next skips to the next track.
var next = ui.NewProc0("liveLayout.next", func(cx *ui.Cx) struct{} {
	track.Add(1)
	ui.Invalidate(nowPlaying)
	return struct{}{}
})

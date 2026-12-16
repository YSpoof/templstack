package main

import (
	"sync"
	"sync/atomic"

	"github.com/yspoof/templstack/ui"
)

// The job's progress as a restarting stream, which the inbox page reads:
// the value itself reaches each page, five times a second while a job
// runs, with no shard request. Declared with ui.Restart, it rides the
// page's live connection, beside the inbox's frames and the toasts, so a
// page holds one lasting request whatever it shows (docs/streams.md).

// changes is closed and made anew each time the job's progress moves, so a
// stream waits for the next move.
var changes = struct {
	sync.Mutex
	next chan struct{}
}{next: make(chan struct{})}

// nextChange returns the channel closed at the next move.
func nextChange() <-chan struct{} {
	changes.Lock()
	defer changes.Unlock()
	return changes.next
}

// moved tells the pages that the job's progress moved: the cards render
// again, and each progress stream sends the new value.
func moved() {
	ui.Invalidate(cards)
	changes.Lock()
	defer changes.Unlock()
	close(changes.next)
	changes.next = make(chan struct{})
}

// watching counts the progress streams running: the visible pages that
// follow the job on /inbox. A hidden page's stream stops.
var watching atomic.Int64

// progress sends the job's progress now, then at each move, until its page
// goes away or hides: its context ends then.
var progress = ui.NewStream0("live.progress", func(cx *ui.Cx, send func(int) error) error {
	watching.Add(1)
	defer watching.Add(-1)
	for {
		next := nextChange()
		_, percent := snapshot()
		if err := send(percent); err != nil {
			return nil
		}
		select {
		case <-cx.Done():
			return nil
		case <-next:
		}
	}
}, ui.StreamLimits{Duration: ui.NoLimit, Values: ui.NoLimit}, ui.Restart)

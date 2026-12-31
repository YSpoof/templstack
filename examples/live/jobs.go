package main

import (
	"context"
	"net/http"
	"sync"
	"sync/atomic"
	"time"

	"github.com/yspoof/templstack/ui"
)

// job is the one job the tool runs at a time, kept in memory.
var job struct {
	sync.Mutex
	running  bool
	progress int           // percent done
	abort    chan struct{} // closed to abort the running job
}

// step is how long each five percent of a job take; a variable for tests.
var step = 200 * time.Millisecond

// cards shows the job's progress. It is live: the job's goroutine calls
// ui.Invalidate(cards) after each step, and every visible page that shows
// it renders it again, in every window. After a lost connection a page
// tries again at least every 2 s (ui.Reconnect), so it shows the job's
// state at most about 2 s after the tool answers again.
var cards = ui.NewShard0("live.cards", Cards, ui.Live(ui.Reconnect(2*time.Second)))

// start starts a job unless one runs. Its goroutine has no request at
// hand: ui.Invalidate needs none.
var start = ui.NewProc0("live.start", func(*ui.Cx) string {
	job.Lock()
	defer job.Unlock()
	if job.running || stopping.Load() {
		return "A job runs already."
	}
	job.running, job.progress, job.abort = true, 0, make(chan struct{})
	go run(job.abort, step)
	moved()
	return ""
})

// run advances the job, a step at a time, until it is done or aborted.
func run(abort chan struct{}, step time.Duration) {
	defer moved()
	for {
		select {
		case <-abort:
			return
		case <-time.After(step):
		}
		job.Lock()
		if job.abort != abort || !job.running { // aborted since the wait ended
			job.Unlock()
			return
		}
		job.progress += 5
		done := job.progress >= 100
		job.running = !done
		job.Unlock()
		if done {
			return
		}
		moved()
	}
}

// snapshot returns the job's state, for a render.
func snapshot() (running bool, progress int) {
	job.Lock()
	defer job.Unlock()
	return job.running, job.progress
}

// abortAll aborts the running job.
func abortAll() {
	job.Lock()
	defer job.Unlock()
	if job.running {
		close(job.abort)
		job.running = false
	}
}

// The quit recipe of docs/liveshards.md: stopping is set, the job aborted,
// every live shard invalidated so each visible page asks for it and
// follows its redirect to /stopped, and after a grace period the server
// shuts down, which ends every live connection with ["shutdown"].
var (
	stopping atomic.Bool
	// server is the tool's server, set by main.
	server atomic.Pointer[http.Server]
	// grace is how long visible pages get to ask; a variable for tests.
	grace = 2 * time.Second
	// stopped is closed once Shutdown returned: main waits for it, since
	// ListenAndServe returns as soon as Shutdown starts, before the
	// connections got their shutdown frames.
	stopped = make(chan struct{})
)

var stop = ui.NewProc0("live.stop", func(cx *ui.Cx) string {
	cx.Redirect("/stopped") // this page leaves at once
	if stopping.Swap(true) {
		return "" // a second window's button: one quit closes stopped
	}
	abortAll()
	ui.Invalidate(cards) // each live shard of the tool's pages
	ui.Invalidate(inbox) // every page of it, whatever its account
	ui.Invalidate(board) // the team's board on /plans
	go quit(stopped)
	return ""
})

// quit shuts the server down after the grace period, with a timeout, and
// closes stopped once Shutdown returned.
func quit(stopped chan struct{}) {
	time.Sleep(grace)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if s := server.Load(); s != nil {
		_ = s.Shutdown(ctx)
	}
	close(stopped)
}

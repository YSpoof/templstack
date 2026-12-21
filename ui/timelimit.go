package ui

import (
	"fmt"
	"time"

	"github.com/yspoof/templstack/internal/render"
)

// LimitOption is what TimeLimit returns: today an option of a procedure.
type LimitOption struct{ d time.Duration }

func (LimitOption) procOption() {}

// maxTimeLimit is the longest limit the browser's timer holds: 2^31-1
// milliseconds, about 24.8 days.
const maxTimeLimit = (1<<31 - 1) * time.Millisecond

// TimeLimit sets the time the browser waits for the answer of a request,
// given where the request's target is declared; today a procedure, as an
// option of NewProc0 to NewProc3:
//
//	var export = ui.NewProc1("x.export", exportFn, ui.TimeLimit(3*time.Minute))
//
// Without it a call waits 30 seconds, from the moment its request is sent
// until its answer is read whole: a call waiting in a Queue takes none of
// it. Past it the browser aborts the request, which cancels its
// cx.Context(), and the call fails with the reason "timeout"; the server
// may still run it to its end. TimeLimit(NoLimit) lifts the limit;
// NoLimit is an untyped -1, so TimeLimit(-1 * time.Nanosecond) is the same
// value. The limit travels in whole milliseconds, rounded down: a duration
// from 1ms to about 24.8 days (2^31-1 ms), other than NoLimit, and a
// second TimeLimit in one declaration panic, naming it. The server
// enforces nothing: see docs/timelimits.md.
func TimeLimit(d time.Duration) LimitOption { return LimitOption{d} }

// millis returns the limit as it travels, in whole milliseconds, -1 for
// NoLimit, and panics, naming the declaration kind name, on one out of
// range.
func (o LimitOption) millis(kind, name string) int64 {
	switch {
	case o.d == NoLimit:
		return -1
	case o.d < time.Millisecond || o.d > maxTimeLimit:
		panic(fmt.Sprintf("ui: %s %q: ui.TimeLimit(%v) is out of range: give from 1ms to %v, or ui.NoLimit for no limit", kind, name, o.d, maxTimeLimit))
	}
	return o.d.Milliseconds()
}

// limitMillis returns the milliseconds of the TimeLimit among the options
// of the declaration kind name, 0 for none (the browser's default), and
// panics on more than one or one out of range.
func limitMillis(kind, name string, limits []LimitOption) int64 {
	switch len(limits) {
	case 0:
		return 0
	case 1:
		return limits[0].millis(kind, name)
	}
	panic(fmt.Sprintf("ui: %s %q is declared with %d ui.TimeLimit; give at most one", kind, name, len(limits)))
}

func init() {
	render.ProcTimeLimit = func(name string) int64 {
		if p := lookupProc(name); p != nil {
			return p.limit
		}
		return 0
	}
}

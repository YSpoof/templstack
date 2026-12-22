package uitest

import (
	"fmt"
	"testing"
	"time"

	"github.com/yspoof/templstack/ui/internal/link"
)

// maxTimeCap is the longest cap, the longest wait a browser timer holds,
// 2^31-1 ms.
const maxTimeCap = (1<<31 - 1) * time.Millisecond

// CapTimeLimits makes the runtime of every page this process serves wait at
// most d for the requests whose lapse the page sees as a timeout, for the
// rest of the test, so a test of a browser reaches one without waiting 30 s:
// procedure calls, shard requests, resource reads, submissions in place (the
// upload stall and the answer's wait too), the hooks of direct uploads and
// their parts' stall, and a shard answer's wait for its code modules. A
// limit shorter than d stays, and ui.NoLimit stays unlimited. A navigation's
// own wait, the page refresh, start-up's code modules, streams, the live
// connection and prefetch are never capped (docs/timelimits.md). d is in
// whole milliseconds, rounded down, from 1 ms to 2^31-1 ms, else the test
// fails. A second call in the same test replaces the first; the cleanup
// restores the cap the call found, so a subtest's call ends with its
// parent's cap again.
//
// Call it before the browser loads the test's first page: the cap is part of
// the page's script element, which the head digest covers, so a navigation
// in place between pages served under different caps loads the document.
// The browser reads it once per document; a Client's own requests have no
// limit timer. It is one value for the whole process, so a test that calls
// it must not call t.Parallel, nor run beside one that serves pages, as
// ui.ServerNavigation.
func CapTimeLimits(t testing.TB, d time.Duration) {
	t.Helper()
	if d < time.Millisecond || d > maxTimeCap {
		t.Fatalf("uitest.CapTimeLimits: %v is outside 1ms to %dms", d, maxTimeCap.Milliseconds())
	}
	previous := link.SetTimeCap(d.Milliseconds())
	t.Cleanup(func() { link.SetTimeCap(previous) })
}

// CapTimeLimitsForProcess is CapTimeLimits for a program that is no Go
// test: a main built for a test of a browser (behind a build tag of its own,
// never the production one) that serves the application to a browser driven
// from outside. Call it once, before the server starts: the cap holds until
// the process ends. d is as for CapTimeLimits, and 0 lifts the cap; any
// other d panics. Nothing but a call of these two functions sets a cap: no
// header, cookie, query or environment variable does.
func CapTimeLimitsForProcess(d time.Duration) {
	if d != 0 && (d < time.Millisecond || d > maxTimeCap) {
		panic(fmt.Sprintf("uitest.CapTimeLimitsForProcess: %v is neither 0 nor from 1ms to %dms", d, maxTimeCap.Milliseconds()))
	}
	link.SetTimeCap(d.Milliseconds())
}

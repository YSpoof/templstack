package handlertest_test

import (
	"fmt"
	"os"
	"runtime"
	"sync"
	"testing"
	"time"
)

// linear fails t when the work of work(n), called, grows faster than n: it
// takes the processor time at n and at 4n, the best of three each, in one
// run. Linear work takes some 4 times as long at 4n, quadratic work 16
// times, on a slow or loaded machine as on a fast one. n is to be large
// enough that quadratic work would be most of it.
func linear(t *testing.T, what string, n int, work func(n int) func()) {
	t.Helper()
	runtime.LockOSThread() // cpuTime is the thread's
	defer runtime.UnlockOSThread()
	small, large := work(n), work(4*n)
	calls := 1
	cost := func(f func()) time.Duration {
		start := cpuTime()
		for range calls {
			f()
		}
		return cpuTime() - start
	}
	// Well above the clock's grain, a scheduler tick.
	for cost(small) < 30*time.Millisecond {
		calls *= 2
	}
	atSmall, atLarge := cost(small), cost(large)
	for range 2 {
		atSmall, atLarge = min(atSmall, cost(small)), min(atLarge, cost(large))
	}
	ratio := float64(atLarge) / float64(atSmall)
	t.Logf("%s: %d calls take %v at %d, %v at %d: %.1f times", what, calls, atSmall, n, atLarge, 4*n, ratio)
	if ratio > 8 {
		t.Fatalf("%s: 4 times the size takes %.1f times as long, want some 4 (quadratic work: 16)", what, ratio)
	}
}

var began = time.Now()

// cpuTime returns how long the thread has run on a processor, which leaves
// out what else the machine runs; where the system does not tell (Linux
// does), the time that passed.
func cpuTime() time.Duration {
	if threadClock() {
		return threadTime()
	}
	return time.Since(began)
}

// threadClock is asked once, so that the two reads of a measurement never
// come from different clocks.
var threadClock = sync.OnceValue(func() bool { return threadTime() > 0 })

// threadTime returns 0 where the system does not tell.
func threadTime() time.Duration {
	var ran time.Duration
	stat, _ := os.ReadFile("/proc/thread-self/schedstat")
	_, _ = fmt.Sscan(string(stat), (*int64)(&ran))
	return ran
}

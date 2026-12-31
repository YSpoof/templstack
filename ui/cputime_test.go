package ui

import (
	"fmt"
	"os"
	"sync"
	"time"
)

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

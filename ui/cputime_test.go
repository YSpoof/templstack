package ui

import (
	"fmt"
	"os"
	"time"
)

var began = time.Now()

// cpuTime returns how long the thread has run on a processor, which leaves
// out what else the machine runs; where the system does not tell (Linux
// does), the time that passed.
func cpuTime() time.Duration {
	var ran time.Duration
	stat, err := os.ReadFile("/proc/thread-self/schedstat")
	if err == nil {
		_, err = fmt.Sscan(string(stat), (*int64)(&ran))
	}
	if err != nil || ran == 0 {
		return time.Since(began)
	}
	return ran
}

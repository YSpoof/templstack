//go:build linux

package dev

import (
	"runtime"
	"sync"
	"syscall"
	"testing"
	"time"
)

// TestChildSurvivesThreadChurn starts a child, which has the parent death
// signal, and lets goroutines lock threads and exit, so that the runtime
// ends threads, for a bounded time. The child must still run afterwards.
// This cannot prove that the starting thread never goes away, only that
// ordinary thread churn does not reach the child.
func TestChildSurvivesThreadChurn(t *testing.T) {
	out := &syncBuffer{}
	p := startHelper(t, out, "stubborn")
	waitOutput(t, out, `(ready)`)

	var wg sync.WaitGroup
	deadline := time.Now().Add(500 * time.Millisecond)
	for time.Now().Before(deadline) {
		for range 20 {
			wg.Go(func() {
				runtime.LockOSThread() // exits locked: the runtime ends this thread
				time.Sleep(time.Millisecond)
			})
		}
		wg.Wait()
	}

	if err := syscall.Kill(p.cmd.Process.Pid, 0); err != nil || gone(p.cmd.Process.Pid) {
		t.Errorf("the child is gone after the thread churn: %v", err)
	}
	select {
	case <-p.done:
		t.Error("the child exited during the thread churn")
	default:
	}
	if err := p.stop(200 * time.Millisecond); err != nil {
		t.Errorf("stop: %v", err)
	}
}

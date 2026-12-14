package dev

import (
	"errors"
	"io"
	"os"
	"os/exec"
	"runtime"
	"slices"
	"strings"
	"time"
)

const (
	// stopGrace is how long a process has to exit after the interrupt
	// before it is killed.
	stopGrace = 3 * time.Second
	// pipeDelay bounds how long Wait waits for output pipes once the
	// process has exited or was cancelled: a child that inherited the pipe
	// and keeps running must not hang the loop.
	pipeDelay = time.Second
)

// process is a running application.
type process struct {
	cmd    *exec.Cmd
	done   chan struct{} // closed once the process exited and its group is gone
	exited chan error    // receives the result of Wait once; buffered
}

// startProcess starts bin with args in dir, in its own process group where
// the platform has them, so that stopping it also stops what it started.
// When the leader exits, by itself or not, what is left of its group is
// killed.
func startProcess(bin string, args []string, dir string, stdout, stderr io.Writer) (*process, error) {
	cmd := exec.Command(bin, args...)
	cmd.Dir = dir
	cmd.Stdout, cmd.Stderr = stdout, stderr
	cmd.Env = environ()
	cmd.WaitDelay = pipeDelay
	setGroup(cmd)
	p := &process{cmd: cmd, done: make(chan struct{}), exited: make(chan error, 1)}
	started := make(chan error, 1)
	go func() {
		lockThread()
		defer runtime.UnlockOSThread()
		err := cmd.Start()
		started <- err
		if err != nil {
			return
		}
		err = cmd.Wait()
		if errors.Is(err, exec.ErrWaitDelay) {
			err = nil // the leader exited cleanly; a child kept the output open
		}
		_ = kill(cmd) // children the leader left behind
		waitGroupGone(cmd)
		close(p.done)
		p.exited <- err
	}()
	if err := <-started; err != nil {
		return nil, err
	}
	return p, nil
}

// lockThread locks the calling goroutine to its OS thread, which keeps the
// thread alive until the goroutine unlocks it. On Linux the parent death
// signal (SysProcAttr.Pdeathsig) fires when the thread that started the
// child ends, not when the process does (golang/go#27505), and the Go
// runtime ends a thread whose locked goroutine exited, or that another
// goroutine locked and left. So every child is started, and waited for, by
// one goroutine that holds its thread until Wait has returned: the thread
// that started the child cannot go away while the child runs.
func lockThread() { runtime.LockOSThread() }

// runLocked runs f on a goroutine that holds its OS thread until f returns,
// and waits for it, for commands started and waited for inside f.
func runLocked(f func()) {
	done := make(chan struct{})
	go func() {
		defer close(done)
		lockThread()
		defer runtime.UnlockOSThread()
		f()
	}()
	<-done
}

// stop interrupts the process group, kills it when it has not exited after
// grace, and waits until the process has exited and its group is gone, or
// for a short time at most.
func (p *process) stop(grace time.Duration) error {
	select {
	case <-p.done:
		return nil // the leader exited and the group was killed then
	default:
	}
	_ = interrupt(p.cmd) // when it fails, the kill below still stops the group
	select {
	case <-p.done:
		return nil
	case <-time.After(grace):
	}
	err := kill(p.cmd)
	<-p.done
	return err
}

// environ is the environment of the application: the loop's own, with
// TEMPLSTACK_DEV=1, which makes the application tell the browser to reload when
// it restarts, and without TEMPL_DEV_MODE, since templ's text fast path
// reads strings by an index that the framework's generation shifts.
func environ() []string {
	env := slices.DeleteFunc(os.Environ(), func(kv string) bool {
		return strings.HasPrefix(kv, "TEMPL_DEV_MODE=") || strings.HasPrefix(kv, "TEMPLSTACK_DEV=")
	})
	return slices.Insert(env, 0, "TEMPLSTACK_DEV=1")
}

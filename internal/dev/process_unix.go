//go:build unix

package dev

import (
	"errors"
	"os/exec"
	"syscall"
	"time"
)

const exeSuffix = ""

// setGroup puts the command in a process group of its own, and where the
// platform allows, makes the kernel kill it when the loop dies.
func setGroup(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	deathSignal(cmd.SysProcAttr)
}

// interrupt sends SIGINT to the process group the loop created.
func interrupt(cmd *exec.Cmd) error { return signalGroup(cmd, syscall.SIGINT) }

// kill sends SIGKILL to the process group the loop created.
func kill(cmd *exec.Cmd) error { return signalGroup(cmd, syscall.SIGKILL) }

func signalGroup(cmd *exec.Cmd, sig syscall.Signal) error {
	err := syscall.Kill(-cmd.Process.Pid, sig)
	if errors.Is(err, syscall.ESRCH) {
		return nil // the group is gone already
	}
	return err
}

// groupWait is how long waitGroupGone waits for a killed group to vanish.
const groupWait = 2 * time.Second

// waitGroupGone waits, for at most groupWait, until no process of the
// group is left, so that whatever held a listener has released it when the
// caller starts the next application. Signal 0 only checks that the group
// exists.
func waitGroupGone(cmd *exec.Cmd) {
	deadline := time.Now().Add(groupWait)
	for time.Now().Before(deadline) {
		if err := syscall.Kill(-cmd.Process.Pid, 0); errors.Is(err, syscall.ESRCH) {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
}

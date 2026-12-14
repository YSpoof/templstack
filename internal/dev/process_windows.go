//go:build windows

package dev

import (
	"errors"
	"os"
	"os/exec"
)

const exeSuffix = ".exe"

// setGroup does nothing on Windows: there is no process group to signal,
// so only the application itself is stopped, not what it started.
func setGroup(*exec.Cmd) {}

// interrupt cannot be delivered to a console-less child on Windows; the
// stop falls through to kill after the grace period. Killing at once saves
// that wait.
func interrupt(cmd *exec.Cmd) error { return kill(cmd) }

// waitGroupGone does nothing: there is no group to wait for.
func waitGroupGone(*exec.Cmd) {}

func kill(cmd *exec.Cmd) error {
	err := cmd.Process.Kill()
	if errors.Is(err, os.ErrProcessDone) {
		return nil
	}
	return err
}

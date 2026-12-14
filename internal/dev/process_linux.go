//go:build linux

package dev

import "syscall"

// deathSignal makes the kernel kill the child when the thread that started
// it exits, which is when the loop's process dies (panic, SIGTERM, closed
// terminal). The signal reaches the child itself, not its group: what the
// child started survives its death, as it does when the loop is killed
// without a chance to clean up.
func deathSignal(attr *syscall.SysProcAttr) { attr.Pdeathsig = syscall.SIGKILL }

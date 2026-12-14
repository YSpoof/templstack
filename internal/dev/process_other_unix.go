//go:build unix && !linux

package dev

import "syscall"

// deathSignal does nothing: only Linux can ask the kernel to kill a child
// when its parent dies. On other Unix systems an application started by a
// loop that died without cleaning up keeps running, in its own group.
func deathSignal(*syscall.SysProcAttr) {}

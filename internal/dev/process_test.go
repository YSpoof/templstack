//go:build unix

package dev

import (
	"context"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/yspoof/templstack/internal/testscale"
)

// buildTimeout bounds one go build in the tests. Two builds run on a cold
// build cache (the helper, and the application of the real loop test), and
// scripts/test.sh caps the whole test binary at 180 seconds, so each gets
// well under half of that; with a warm cache they take a second. testscale
// lengthens it, which a run with a factor matches with a higher CAP_TIMEOUT.
var buildTimeout = testscale.Limit(80 * time.Second)

// goBuild builds the package at src into bin.
func goBuild(src, bin string) error {
	ctx, cancel := context.WithTimeout(context.Background(), buildTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, "go", "build", "-o", bin, ".")
	cmd.Dir = src
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("go build %s: %v\n%s", src, err, out)
	}
	return nil
}

// scratchName is the name of a scratch directory under testdata: the pid of
// the test process is its last element, so a later run can tell whether a
// leftover belongs to a process that still runs.
func scratchName(name string) string {
	return filepath.Join("testdata", "tmp-"+name+"-"+strconv.Itoa(os.Getpid()))
}

// scratch returns an empty directory of the test, removed by exact path
// when the test ends.
func scratch(t *testing.T, name string) string {
	t.Helper()
	dir, err := filepath.Abs(scratchName(name))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.RemoveAll(dir); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(dir, 0o777); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := os.RemoveAll(dir); err != nil {
			t.Error(err)
		}
	})
	return dir
}

// removeStaleScratch removes the scratch directories of test processes that
// are gone, left behind by a run that was killed. Each is removed by its
// exact path.
func removeStaleScratch() {
	dirs, _ := filepath.Glob(filepath.Join("testdata", "tmp-*"))
	for _, dir := range dirs {
		name := filepath.Base(dir)
		pid, err := strconv.Atoi(name[strings.LastIndexByte(name, '-')+1:])
		if err != nil || pid == os.Getpid() {
			continue
		}
		if err := syscall.Kill(pid, 0); err == syscall.ESRCH {
			_ = os.RemoveAll(dir)
		}
	}
}

// helperBin is testdata/helper, built once for the package by TestMain.
var helperBin string

func TestMain(m *testing.M) {
	removeStaleScratch()
	dir, err := filepath.Abs(scratchName("helper")) // absolute: go build runs in another directory
	if err == nil {
		err = os.MkdirAll(dir, 0o777)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	helperBin = filepath.Join(dir, "helper")
	code := 1
	if err := goBuild(filepath.Join("testdata", "helper"), helperBin); err != nil {
		fmt.Fprintln(os.Stderr, err)
	} else {
		code = m.Run()
	}
	_ = os.RemoveAll(dir)
	os.Exit(code)
}

// startHelper starts the helper with args and makes sure that it, and
// every child it reports, is killed when the test ends, also when an
// assertion fails first: the helpers ignore interrupts and would run
// forever.
func startHelper(t *testing.T, out *syncBuffer, args ...string) *process {
	t.Helper()
	p, err := startProcess(helperBin, args, ".", out, out)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = syscall.Kill(-p.cmd.Process.Pid, syscall.SIGKILL)
	})
	return p
}

// child waits for the helper to report a child, makes sure the child is
// killed at the end of the test and returns its pid.
func child(t *testing.T, out *syncBuffer) int {
	t.Helper()
	pid, _ := strconv.Atoi(waitOutput(t, out, `child (\d+)`))
	t.Cleanup(func() { _ = syscall.Kill(pid, syscall.SIGKILL) })
	return pid
}

// waitOutput waits until out matches pattern and returns the first group.
func waitOutput(t *testing.T, out *syncBuffer, pattern string) string {
	t.Helper()
	re := regexp.MustCompile(pattern)
	deadline := time.Now().Add(guard)
	for {
		if m := re.FindStringSubmatch(out.String()); m != nil {
			return m[len(m)-1]
		}
		if time.Now().After(deadline) {
			t.Fatalf("output %q never matched %s", out.String(), pattern)
		}
		time.Sleep(5 * time.Millisecond)
	}
}

// gone reports whether pid no longer runs: it does not exist, or it is a
// zombie its new parent has not reaped yet.
func gone(pid int) bool {
	if syscall.Kill(pid, 0) == syscall.ESRCH {
		return true
	}
	stat, err := os.ReadFile("/proc/" + strconv.Itoa(pid) + "/stat")
	if err != nil {
		return false
	}
	fields := strings.Fields(string(stat[strings.LastIndexByte(string(stat), ')')+1:]))
	return len(fields) > 0 && fields[0] == "Z"
}

func waitGone(t *testing.T, pid int) {
	t.Helper()
	deadline := time.Now().Add(guard)
	for !gone(pid) {
		if time.Now().After(deadline) {
			t.Fatalf("process %d still runs", pid)
		}
		time.Sleep(5 * time.Millisecond)
	}
}

func TestStopKillsAProcessThatIgnoresInterrupt(t *testing.T) {
	out := &syncBuffer{}
	p := startHelper(t, out, "stubborn")
	waitOutput(t, out, `(ready)`)
	begin := time.Now()
	if err := p.stop(200 * time.Millisecond); err != nil {
		t.Errorf("stop: %v", err)
	}
	if elapsed := time.Since(begin); elapsed < 200*time.Millisecond || elapsed > guard {
		t.Errorf("stop took %v, want the grace period and then a kill", elapsed)
	}
	waitGone(t, p.cmd.Process.Pid)
}

func TestStopEndsTheWholeGroup(t *testing.T) {
	out := &syncBuffer{}
	p := startHelper(t, out, "parent")
	grandchild := child(t, out)
	waitOutput(t, out, `(ready)`)
	if err := p.stop(200 * time.Millisecond); err != nil {
		t.Errorf("stop: %v", err)
	}
	waitGone(t, p.cmd.Process.Pid)
	waitGone(t, grandchild)
}

func TestLeaderExitEndsTheGroup(t *testing.T) {
	out := &syncBuffer{}
	p := startHelper(t, out, "orphan")
	orphan := child(t, out)
	// The child keeps the output pipe open; the exit is still reported,
	// after pipeDelay, and the child is killed with the group.
	select {
	case err := <-p.exited:
		if err != nil {
			t.Errorf("exit: %v", err)
		}
	case <-time.After(guard):
		t.Fatal("the exit of the leader was not reported")
	}
	waitGone(t, orphan)
	if err := p.stop(stopGrace); err != nil {
		t.Errorf("stop after the exit: %v", err)
	}
}

// TestStopWaitsForTheListener: a grandchild holds a TCP listener; when stop
// returns, the next application can listen on the same address at once.
func TestStopWaitsForTheListener(t *testing.T) {
	addr := freeAddr(t)
	out := &syncBuffer{}
	p := startHelper(t, out, "holder", addr)
	child(t, out)
	waitOutput(t, out, `(ready)`)
	if err := p.stop(200 * time.Millisecond); err != nil {
		t.Errorf("stop: %v", err)
	}
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		t.Fatalf("listening right after stop: %v", err)
	}
	ln.Close()
}

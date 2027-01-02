package chrometest

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"
)

// The tests run a stand-in for Chrome: sleep lasts until something ends it,
// and holds the pipe's two descriptors open meanwhile. None waits for a timer
// to come before or after anything: a saturated server is what the messages
// are for.

// standIn is the stand-in's command under a limit of a minute that passes when
// the test says so.
func standIn(t *testing.T, path string, args ...string) (chrome *process, endLimit func()) {
	ctx, cancel := context.WithCancelCause(context.Background())
	t.Cleanup(func() { cancel(nil) })
	return commandIn(ctx, time.Minute, path, args...), func() { cancel(errLimit) }
}

// listen is a stand-in that reads the first byte of what it is asked, says so
// on stderr, and stays.
const listen = "head -c1 <&3 >/dev/null; echo >&2; exec sleep 60"

func TestTheLimitsContextNamesTheLimit(t *testing.T) {
	ctx, cancel := limitContext(time.Nanosecond)
	defer cancel()
	<-ctx.Done()
	if cause := context.Cause(ctx); cause != errLimit {
		t.Errorf("the cause is %v", cause)
	}
}

func TestDumpNamesItsLimit(t *testing.T) {
	chrome, endLimit := standIn(t, "sh", "-c", "echo said-on-stderr >&2; echo >&3; exec sleep 60")
	ready, said, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer ready.Close()
	chrome.ExtraFiles = []*os.File{said}
	wait, err := begin(chrome)
	said.Close()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ready.Read(make([]byte, 1)); err != nil {
		t.Fatal(err)
	}
	endLimit()
	_, err = wait()
	says(t, err, "signal: killed", "\nsaid-on-stderr")
	byLimit(t, err)
}

func TestDumpNamesAKillThatWasNotItsLimit(t *testing.T) {
	chrome, _ := standIn(t, "sleep", "60")
	wait, err := begin(chrome)
	if err != nil {
		t.Fatal(err)
	}
	time.Sleep(50 * time.Millisecond)
	if err := chrome.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	_, err = wait()
	says(t, err, "signal: killed")
	notByLimit(t, err, 50*time.Millisecond, time.Minute)
}

func TestPipeNamesItsLimit(t *testing.T) {
	chrome, endLimit := standIn(t, "sh", "-c", listen)
	log := newHeard()
	p, _ := attach(t, chrome, log)
	p.exitWait = time.Minute
	go func() {
		<-log.said
		endLimit()
	}()
	_, err := p.Ask("", "Runtime.evaluate", nil)
	says(t, err, "signal: killed")
	byLimit(t, err)
	if !errors.Is(err, io.EOF) {
		t.Errorf("the read's error is lost: %v", err)
	}
}

func TestPipeNamesAKillThatWasNotItsLimit(t *testing.T) {
	chrome, _ := standIn(t, "sh", "-c", listen)
	log := newHeard()
	p, _ := attach(t, chrome, log)
	p.exitWait = time.Minute
	go func() {
		<-log.said
		chrome.Process.Kill()
	}()
	_, err := p.Ask("", "Runtime.evaluate", nil)
	says(t, err, "signal: killed")
	notByLimit(t, err, 0, time.Minute)
}

// A test may ask long after Chrome died: what ended it, and when, is what
// held at its death, also once the limit has passed.
func TestPipeNamesAnEarlierKillAfterTheLimitPassed(t *testing.T) {
	chrome, endLimit := standIn(t, "sleep", "60")
	p, _ := attach(t, chrome, nil)
	if err := chrome.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	<-p.exited
	endLimit()
	_, err := p.Ask("", "Runtime.evaluate", nil)
	says(t, err, "signal: killed")
	notByLimit(t, err, 0, time.Minute)
	if !errors.Is(err, syscall.EPIPE) {
		t.Errorf("the write's error is lost: %v", err)
	}
}

// A pipe that broke under a Chrome that lives on is reported without waiting
// for its exit.
func TestPipeDoesNotWaitForAChromeThatLivesOn(t *testing.T) {
	chrome, _ := standIn(t, "sh", "-c", "exec 3<&- 4>&-; exec sleep 60")
	p, _ := attach(t, chrome, nil)
	defer chrome.Process.Kill()
	start := time.Now()
	_, err := p.Ask("", "Runtime.evaluate", nil)
	says(t, err, "no exit status", "of a limit of 1m0s, which has not ended it")
	if waited := time.Since(start); waited > 30*time.Second {
		t.Errorf("Ask waited %v", waited)
	}
}

// A page's log writer is no file, so Wait copies to it until the last
// process that holds Chrome's stderr is gone: a child that outlives Chrome
// must not hide its death.
func TestPipeNamesAKillWhileAChildHoldsStderr(t *testing.T) {
	log := newHeard()
	chrome, _ := standIn(t, "sh", "-c", "sleep 60 3<&- 4>&- & echo $! >&2; exec sleep 60")
	p, stop := attach(t, chrome, log)
	p.exitWait = 15 * time.Second
	<-log.said
	child, err := strconv.Atoi(strings.TrimSpace(log.text.String()))
	if err != nil {
		t.Fatal(err)
	}
	if err := chrome.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	_, err = p.Ask("", "Runtime.evaluate", nil)
	says(t, err, "signal: killed", "not by this limit")
	start := time.Now()
	stop()
	if waited := time.Since(start); waited > 20*time.Second {
		t.Errorf("stop waited %v", waited)
		return // the child has ended by itself
	}
	syscall.Kill(child, syscall.SIGKILL)
}

// heard is a stderr that is not a file; said is closed at its first line.
type heard struct {
	text bytes.Buffer
	said chan struct{}
	once sync.Once
}

func newHeard() *heard { return &heard{said: make(chan struct{})} }

func (h *heard) Write(data []byte) (int, error) {
	h.text.Write(data)
	if bytes.ContainsRune(data, '\n') {
		h.once.Do(func() { close(h.said) })
	}
	return len(data), nil
}

// Killed at the limit and not to be waited for: what an unkillable Chrome
// would give.
func TestPipeNamesItsLimitWithoutAnExitStatus(t *testing.T) {
	chrome, _ := standIn(t, "sleep", "60")
	chrome.limited.Store(true)
	p := &Pipe{chrome: chrome, exited: make(chan struct{})}
	time.Sleep(time.Millisecond)
	err := p.broken(io.EOF)
	says(t, err, "no exit status after 0s")
	byLimit(t, err)
}

// On Linux a kill succeeds on a process that is dead but not yet waited for:
// one that exited by itself just before its limit was not ended by it.
func TestAnExitJustBeforeTheLimitIsNotBlamedOnIt(t *testing.T) {
	chrome, _ := standIn(t, "sh", "-c", "exit 1")
	wait, err := begin(chrome)
	if err != nil {
		t.Fatal(err)
	}
	chrome.limited.Store(true) // the kill came between its death and the wait
	_, err = wait()
	says(t, err, "exit status 1")
	notByLimit(t, err, 0, time.Minute)

	chrome, _ = standIn(t, "sh", "-c", "exit 1")
	p, _ := attach(t, chrome, nil)
	p.exitWait = time.Minute
	<-p.exited
	chrome.limited.Store(true)
	_, err = p.Ask("", "Runtime.evaluate", nil)
	says(t, err, "exit status 1")
	notByLimit(t, err, 0, time.Minute)
}

func TestDumpReportsAnExitOfItsOwn(t *testing.T) {
	chrome, _ := standIn(t, "sh", "-c", "echo why >&2; exit 3")
	wait, err := begin(chrome)
	if err != nil {
		t.Fatal(err)
	}
	_, err = wait()
	says(t, err, "exit status 3", "\nwhy")
	notByLimit(t, err, 0, time.Minute)
}

func TestPipeReportsAnExitOfItsOwn(t *testing.T) {
	chrome, _ := standIn(t, "sh", "-c", "exit 3")
	p, _ := attach(t, chrome, nil)
	p.exitWait = time.Minute
	<-p.exited
	_, err := p.Ask("", "Runtime.evaluate", nil)
	says(t, err, "exit status 3")
	notByLimit(t, err, 0, time.Minute)
}

// A kill at the limit succeeds on a Chrome that has exited and is not yet
// waited for, and Wait then returns the context's error: the document is
// complete.
func TestDumpKeepsTheDocumentOfAChromeThatEndedAtItsLimit(t *testing.T) {
	chrome, endLimit := standIn(t, "sh", "-c", "echo document")
	killed := make(chan struct{})
	chrome.Cancel = func() error { // a kill that finds the process dead
		close(killed)
		return nil
	}
	wait, err := begin(chrome)
	if err != nil {
		t.Fatal(err)
	}
	endLimit()
	<-killed
	dom, err := wait()
	if err != nil || string(dom) != "document\n" {
		t.Errorf("%q, %v", dom, err)
	}
}

// Only a Chrome that ended well keeps its document: one that failed as its
// limit ended is still a failure.
func TestDumpFailsForAChromeThatFailedAtItsLimit(t *testing.T) {
	chrome, endLimit := standIn(t, "sh", "-c", "echo partial; exit 1")
	killed := make(chan struct{})
	chrome.Cancel = func() error { // a kill that finds the process dead
		close(killed)
		return nil
	}
	wait, err := begin(chrome)
	if err != nil {
		t.Fatal(err)
	}
	endLimit()
	<-killed
	if dom, err := wait(); err == nil {
		t.Errorf("%q and no error", dom)
	}
}

func TestDumpReturnsWhatWasWrittenToStdoutOnly(t *testing.T) {
	chrome, _ := standIn(t, "sh", "-c", "echo document; echo noise >&2")
	wait, err := begin(chrome)
	if err != nil {
		t.Fatal(err)
	}
	dom, err := wait()
	if err != nil || string(dom) != "document\n" {
		t.Errorf("%q, %v", dom, err)
	}
}

// byLimit fails the test unless err blames the limit and says how long the
// process had run.
func byLimit(t *testing.T, err error) {
	t.Helper()
	found := regexp.MustCompile(`its limit of 1m0s ended it after ([0-9.]+[µm]?s)`).FindStringSubmatch(err.Error())
	if found == nil {
		t.Errorf("%q does not say that the limit ended it, and after how long", err)
		return
	}
	if ran, parseError := time.ParseDuration(found[1]); parseError != nil || ran <= 0 {
		t.Errorf("%q: no time it ran for", err)
	}
}

// says fails the test unless err holds every one of parts.
func says(t *testing.T, err error, parts ...string) {
	t.Helper()
	if err == nil {
		t.Fatal("no error")
	}
	for _, part := range parts {
		if !strings.Contains(err.Error(), part) {
			t.Errorf("%q does not say %q", err, part)
		}
	}
}

// notByLimit fails the test unless err says that the process ended by other
// means than its limit, and when: between least and the limit.
func notByLimit(t *testing.T, err error, least, limit time.Duration) {
	t.Helper()
	found := regexp.MustCompile(`ended after (\S+) of a limit of (\S+), not by this limit`).FindStringSubmatch(err.Error())
	if found == nil {
		t.Errorf("%q does not say that the limit did not end it", err)
		return
	}
	ran, parseError := time.ParseDuration(found[1])
	if parseError != nil || ran < least || ran >= limit || found[2] != limit.String() {
		t.Errorf("%q: want a time from %v to under %v, and that limit", err, least, limit)
	}
}

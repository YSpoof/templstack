// Package chrometest starts headless Chrome for the end-to-end tests: once
// to dump a document, or attached over the DevTools Protocol.
package chrometest

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	"github.com/yspoof/templstack/internal/testscale"
)

// Path returns the browser to run; CHROME names it when it is not in PATH.
func Path(t testing.TB) string {
	t.Helper()
	for _, name := range []string{os.Getenv("CHROME"), "google-chrome-stable", "google-chrome", "chromium", "chromium-browser"} {
		if path, err := exec.LookPath(name); name != "" && err == nil {
			return path
		}
	}
	t.Fatal("the end-to-end test needs Google Chrome or Chromium; set CHROME to its path")
	return ""
}

// Flags returns the flags every test starts Chrome with: headless, muted,
// with a new profile that the test's end removes. The profile stays inside
// the repository, in .templstack of the test's directory; nothing is
// written elsewhere.
func Flags(t testing.TB) []string {
	t.Helper()
	if err := os.MkdirAll(".templstack", 0o755); err != nil {
		t.Fatal(err)
	}
	profile, err := os.MkdirTemp(".templstack", "chrome")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(profile) })
	return []string{
		"--headless=new", "--disable-gpu", "--no-first-run", "--disable-extensions", "--mute-audio",
		"--disable-dev-shm-usage", "--no-sandbox", "--user-data-dir=" + profile,
	}
}

// process is one Chrome under its time limit. It remembers who ended it: a
// kill at the limit and one from outside both read "signal: killed".
type process struct {
	*exec.Cmd
	ctx     context.Context
	began   time.Time
	limit   time.Duration
	limited atomic.Bool // the limit's end of the context killed it
}

// errLimit is the cause of a context that ended because of the limit, not
// because of the test's end.
var errLimit = errors.New("chrome's time limit")

// fate says who ended the process after it had run for ran, for the message
// of a failure; state is how it ended, nil when that is not known.
func (p *process) fate(state *os.ProcessState, ran time.Duration) string {
	ran = ran.Round(time.Millisecond)
	limited := p.limited.Load()
	// A kill also succeeds on a process that is dead and not yet waited for,
	// so one that ended by itself just before its limit has the flag too.
	if limited && state != nil {
		status := state.Sys().(syscall.WaitStatus)
		limited = status.Signaled() && status.Signal() == syscall.SIGKILL
	}
	if limited {
		return fmt.Sprintf("its limit of %v ended it after %v", p.limit, ran)
	}
	return fmt.Sprintf("ended after %v of a limit of %v, not by this limit", ran, p.limit)
}

// command is Chrome with Flags and args, ended with the test or after limit,
// which testscale lengthens: every caller's limit is scaled here.
func command(t testing.TB, limit time.Duration, args ...string) *process {
	t.Helper()
	path, flags := Path(t), Flags(t)
	limit = testscale.Limit(limit)
	ctx, cancel := limitContext(limit)
	t.Cleanup(cancel)
	return commandIn(ctx, limit, path, append(flags, args...)...)
}

// limitContext ends after limit, with errLimit as its cause.
func limitContext(limit time.Duration) (context.Context, context.CancelFunc) {
	return context.WithTimeoutCause(context.Background(), limit, errLimit)
}

// commandIn is the process that ends with ctx. The tests end ctx themselves,
// with errLimit as its cause, so that none depends on how fast the machine
// is.
func commandIn(ctx context.Context, limit time.Duration, path string, args ...string) *process {
	p := &process{Cmd: exec.CommandContext(ctx, path, args...), ctx: ctx, began: time.Now(), limit: limit}
	p.Cancel = func() error {
		// Kill fails for a process already waited for, which ended by other
		// means.
		err := p.Process.Kill()
		if err == nil && context.Cause(ctx) == errLimit {
			p.limited.Store(true)
		}
		return err
	}
	return p
}

// Dump runs Chrome with args, the last one the address to load, and returns
// the document it wrote once the page settled (--dump-dom). Chrome is ended
// after limit.
func Dump(t testing.TB, limit time.Duration, args ...string) []byte {
	t.Helper()
	wait, err := begin(command(t, limit, append([]string{"--dump-dom"}, args...)...))
	if err != nil {
		t.Fatalf("chrome: %v", err)
	}
	dom, err := wait()
	if err != nil {
		t.Fatalf("chrome: %v", err)
	}
	return dom
}

// begin starts chrome; wait returns what it wrote to its output once it has
// ended, and when it failed an error with who ended it and its stderr.
func begin(chrome *process) (wait func() ([]byte, error), err error) {
	var stdout, stderr bytes.Buffer
	chrome.Stdout, chrome.Stderr = &stdout, &stderr
	if err := chrome.Start(); err != nil {
		return nil, err
	}
	return func() ([]byte, error) {
		err := chrome.Wait()
		// A kill at the limit also succeeds on a Chrome that has exited and
		// is not yet waited for, and Wait then returns the context's error:
		// the document is complete.
		atLimit := context.Cause(chrome.ctx) == errLimit && errors.Is(err, chrome.ctx.Err())
		if err != nil && !(atLimit && chrome.ProcessState.Success()) {
			return nil, fmt.Errorf("%w: %s\n%s", err, chrome.fate(chrome.ProcessState, time.Since(chrome.began)), stderr.String())
		}
		return stdout.Bytes(), nil
	}, nil
}

// Pipe is the Chrome DevTools Protocol over --remote-debugging-pipe: JSON
// messages, each ended by a NUL byte, written to Chrome's file descriptor 3
// and read from its descriptor 4. The browser's tabs share the pipe, each
// with a session of its own.
type Pipe struct {
	in       *os.File
	out      *bufio.Reader
	next     int
	chrome   *process
	exited   chan struct{} // closed once chrome was waited for
	ran      time.Duration // how long it ran; set before exited closes
	exitWait time.Duration // exitWait, longer in a test that must get the status
	// Event, when set, is given every event read while an answer is
	// awaited.
	Event func(method string, params jsontext.Value)
}

// Start starts Chrome on about:blank with flags added and returns its
// pipe. Chrome writes its log to stderr when that is not nil. It ends when
// stop is called, with the test, or after limit.
func Start(t testing.TB, limit time.Duration, stderr io.Writer, flags ...string) (p *Pipe, stop func()) {
	t.Helper()
	return attach(t, command(t, limit, append(flags, "--remote-debugging-pipe", "about:blank")...), stderr)
}

// attach is Start for a command not yet started.
func attach(t testing.TB, chrome *process, stderr io.Writer) (p *Pipe, stop func()) {
	t.Helper()
	toChrome, in, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	out, fromChrome, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	chrome.ExtraFiles = []*os.File{toChrome, fromChrome} // descriptors 3 and 4
	if stderr != nil {
		chrome.Stderr = stderr
	}
	// Wait also copies to a stderr that is no file, until the last process
	// holding it is gone: cut that off, before a broken pipe's report gives
	// up waiting, so that a child that outlives Chrome cannot hide its death.
	chrome.WaitDelay = exitWait / 2
	if err := chrome.Start(); err != nil {
		t.Fatal(err)
	}
	toChrome.Close()
	fromChrome.Close()
	p = &Pipe{in: in, out: bufio.NewReader(out), chrome: chrome, exited: make(chan struct{}), exitWait: exitWait}
	// Waited for at once, not in stop: how long Chrome ran, and whether its
	// limit ended it, are settled when it dies, however late the pipe is
	// read.
	go func() {
		chrome.Wait()
		p.ran = time.Since(chrome.began)
		close(p.exited)
	}()
	stop = sync.OnceFunc(func() {
		in.Close() // Chrome exits when its pipe closes
		<-p.exited
	})
	t.Cleanup(stop)
	return p, stop
}

// exitWait is how long a broken pipe's report waits for Chrome's exit
// status: the pipe closes a moment before the process can be waited for.
const exitWait = 2 * time.Second

// broken adds to the error of a read or write on the pipe how Chrome ended.
func (p *Pipe) broken(err error) error {
	select {
	case <-p.exited:
		return fmt.Errorf("%w: Chrome: %v: %s", err, p.chrome.ProcessState, p.chrome.fate(p.chrome.ProcessState, p.ran))
	case <-time.After(p.exitWait):
	}
	if p.chrome.limited.Load() {
		return fmt.Errorf("%w: Chrome: no exit status after %v: %s", err, p.exitWait, p.chrome.fate(nil, time.Since(p.chrome.began)))
	}
	return fmt.Errorf("%w: Chrome: no exit status after %v: running for %v of a limit of %v, which has not ended it",
		err, p.exitWait, time.Since(p.chrome.began).Round(time.Millisecond), p.chrome.limit)
}

// Refused is the message of the protocol's error answer.
type Refused string

func (r Refused) Error() string { return string(r) }

// Ask sends method with params, in session when it is not empty, and
// returns its result; events and other answers are skipped. The error is
// a Refused for the protocol's error answer, and otherwise what broke the
// pipe, with how Chrome ended.
func (p *Pipe) Ask(session, method string, params map[string]any) (jsontext.Value, error) {
	p.next++
	message := map[string]any{"id": p.next, "method": method, "params": params}
	if session != "" {
		message["sessionId"] = session
	}
	data, err := json.Marshal(message)
	if err != nil {
		return nil, err
	}
	if _, err := p.in.Write(append(data, 0)); err != nil {
		return nil, p.broken(err)
	}
	for {
		line, err := p.out.ReadBytes(0)
		if err != nil {
			return nil, p.broken(err)
		}
		var answer struct {
			ID     int            `json:"id"`
			Result jsontext.Value `json:"result"`
			Error  *struct {
				Message string `json:"message"`
			} `json:"error"`
			Method string         `json:"method"`
			Params jsontext.Value `json:"params"`
		}
		if err := json.Unmarshal(bytes.TrimSuffix(line, []byte{0}), &answer); err != nil {
			return nil, err
		}
		if p.Event != nil && answer.Method != "" {
			p.Event(answer.Method, answer.Params)
		}
		if answer.ID != p.next {
			continue
		}
		if answer.Error != nil {
			return nil, Refused(answer.Error.Message)
		}
		return answer.Result, nil
	}
}

// Call is Ask that fails the test on an error.
func (p *Pipe) Call(t testing.TB, session, method string, params map[string]any) jsontext.Value {
	t.Helper()
	result, err := p.Ask(session, method, params)
	if err != nil {
		t.Fatalf("%s: %v", method, err)
	}
	return result
}

// Page attaches to the page Chrome started with and returns its session.
func (p *Pipe) Page(t testing.TB) string {
	t.Helper()
	var targets struct {
		TargetInfos []struct {
			TargetID string `json:"targetId"`
			Type     string `json:"type"`
		} `json:"targetInfos"`
	}
	if err := json.Unmarshal(p.Call(t, "", "Target.getTargets", map[string]any{}), &targets); err != nil {
		t.Fatal(err)
	}
	for _, target := range targets.TargetInfos {
		if target.Type == "page" {
			var attached struct {
				SessionID string `json:"sessionId"`
			}
			json.Unmarshal(p.Call(t, "", "Target.attachToTarget", map[string]any{"targetId": target.TargetID, "flatten": true}), &attached)
			if attached.SessionID != "" {
				return attached.SessionID
			}
			break
		}
	}
	t.Fatal("no page to attach to")
	return ""
}

// Evaluate runs expression in the page of session, awaiting a promise, and
// returns its value as JSON text. A thrown expression fails the test.
func (p *Pipe) Evaluate(t testing.TB, session, expression string) string {
	t.Helper()
	var result struct {
		Result struct {
			Value any `json:"value"`
		} `json:"result"`
		ExceptionDetails any `json:"exceptionDetails"`
	}
	raw := p.Call(t, session, "Runtime.evaluate", map[string]any{"expression": expression, "awaitPromise": true, "returnByValue": true})
	if err := json.Unmarshal(raw, &result); err != nil || result.ExceptionDetails != nil {
		t.Fatalf("evaluate %s: %v %v", expression, err, result.ExceptionDetails)
	}
	text, _ := json.Marshal(result.Result.Value)
	return string(text)
}

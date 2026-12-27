// Package chrometest starts headless Chrome for the end-to-end tests: once
// to dump a document, or attached over the DevTools Protocol.
package chrometest

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"io"
	"os"
	"os/exec"
	"sync"
	"testing"
	"time"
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

// command is Chrome with Flags and args, ended after limit or with the
// test.
func command(t testing.TB, limit time.Duration, args ...string) *exec.Cmd {
	t.Helper()
	path, flags := Path(t), Flags(t)
	ctx, cancel := context.WithTimeout(context.Background(), limit)
	t.Cleanup(cancel)
	return exec.CommandContext(ctx, path, append(flags, args...)...)
}

// Dump runs Chrome with args, the last one the address to load, and returns
// the document it wrote once the page settled (--dump-dom). Chrome is ended
// after limit.
func Dump(t testing.TB, limit time.Duration, args ...string) []byte {
	t.Helper()
	chrome := command(t, limit, append([]string{"--dump-dom"}, args...)...)
	var stderr bytes.Buffer
	chrome.Stderr = &stderr
	dom, err := chrome.Output()
	if err != nil {
		t.Fatalf("chrome: %v\n%s", err, stderr.String())
	}
	return dom
}

// Pipe is the Chrome DevTools Protocol over --remote-debugging-pipe: JSON
// messages, each ended by a NUL byte, written to Chrome's file descriptor 3
// and read from its descriptor 4. The browser's tabs share the pipe, each
// with a session of its own.
type Pipe struct {
	in   *os.File
	out  *bufio.Reader
	next int
	// Event, when set, is given every event read while an answer is
	// awaited.
	Event func(method string, params jsontext.Value)
}

// Start starts Chrome on about:blank with flags added and returns its
// pipe. Chrome writes its log to stderr when that is not nil. It ends when
// stop is called, with the test, or after limit.
func Start(t testing.TB, limit time.Duration, stderr io.Writer, flags ...string) (p *Pipe, stop func()) {
	t.Helper()
	toChrome, in, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	out, fromChrome, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	chrome := command(t, limit, append(flags, "--remote-debugging-pipe", "about:blank")...)
	chrome.ExtraFiles = []*os.File{toChrome, fromChrome} // descriptors 3 and 4
	if stderr != nil {
		chrome.Stderr = stderr
	}
	if err := chrome.Start(); err != nil {
		t.Fatal(err)
	}
	toChrome.Close()
	fromChrome.Close()
	stop = sync.OnceFunc(func() {
		in.Close() // Chrome exits when its pipe closes
		chrome.Wait()
	})
	t.Cleanup(stop)
	return &Pipe{in: in, out: bufio.NewReader(out)}, stop
}

// Refused is the message of the protocol's error answer.
type Refused string

func (r Refused) Error() string { return string(r) }

// Ask sends method with params, in session when it is not empty, and
// returns its result; events and other answers are skipped. The error is
// a Refused for the protocol's error answer, and otherwise what broke the
// pipe.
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
		return nil, err
	}
	for {
		line, err := p.out.ReadBytes(0)
		if err != nil {
			return nil, err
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

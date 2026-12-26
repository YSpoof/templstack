package differ

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"sync"
	"testing"
	"time"
)

// cdp is a small client of the Chrome DevTools Protocol over
// --remote-debugging-pipe, as browser/e2e's: JSON messages, each ended by a
// NUL byte, written to Chrome's file descriptor 3 and read from its
// descriptor 4.
type cdp struct {
	t       *testing.T
	in      *os.File
	out     *bufio.Reader
	next    int
	session string
}

// call sends method with params, in the attached session when there is one,
// and returns its result; events and other answers are skipped.
func (c *cdp) call(method string, params map[string]any) jsontext.Value {
	c.t.Helper()
	c.next++
	message := map[string]any{"id": c.next, "method": method, "params": params}
	if c.session != "" {
		message["sessionId"] = c.session
	}
	data, err := json.Marshal(message)
	if err != nil {
		c.t.Fatal(err)
	}
	if _, err := c.in.Write(append(data, 0)); err != nil {
		c.t.Fatalf("%s: %v", method, err)
	}
	for {
		line, err := c.out.ReadBytes(0)
		if err != nil {
			c.t.Fatalf("%s: %v", method, err)
		}
		var answer struct {
			ID     int            `json:"id"`
			Result jsontext.Value `json:"result"`
			Error  *struct {
				Message string `json:"message"`
			} `json:"error"`
		}
		if err := json.Unmarshal(bytes.TrimSuffix(line, []byte{0}), &answer); err != nil {
			c.t.Fatalf("%s: %v", method, err)
		}
		if answer.ID != c.next {
			continue
		}
		if answer.Error != nil {
			c.t.Fatalf("%s: %s", method, answer.Error.Message)
		}
		return answer.Result
	}
}

// try runs expression in the page, awaiting a promise, and decodes its
// value into v. It returns what went wrong: a thrown expression, or a
// document that went away while it ran (a navigation that loaded a
// document).
func (c *cdp) try(expression string, v any) error {
	c.t.Helper()
	c.next++
	message := map[string]any{"id": c.next, "method": "Runtime.evaluate", "sessionId": c.session,
		"params": map[string]any{"expression": expression, "awaitPromise": true, "returnByValue": true}}
	data, err := json.Marshal(message)
	if err != nil {
		return err
	}
	if _, err := c.in.Write(append(data, 0)); err != nil {
		return err
	}
	for {
		line, err := c.out.ReadBytes(0)
		if err != nil {
			return err
		}
		var answer struct {
			ID     int `json:"id"`
			Result struct {
				Result struct {
					Value jsontext.Value `json:"value"`
				} `json:"result"`
				ExceptionDetails jsontext.Value `json:"exceptionDetails"`
			} `json:"result"`
			Error *struct {
				Message string `json:"message"`
			} `json:"error"`
		}
		if err := json.Unmarshal(bytes.TrimSuffix(line, []byte{0}), &answer); err != nil {
			return err
		}
		switch {
		case answer.ID != c.next:
			continue
		case answer.Error != nil:
			return fmt.Errorf("evaluate %.120s: %s", expression, answer.Error.Message)
		case answer.Result.ExceptionDetails != nil:
			return fmt.Errorf("evaluate %.120s: %.400s", expression, answer.Result.ExceptionDetails)
		case v == nil || answer.Result.Result.Value == nil:
			return nil
		}
		if err := json.Unmarshal(answer.Result.Result.Value, v); err != nil {
			return fmt.Errorf("evaluate %.120s: %v: %.200s", expression, err, answer.Result.Result.Value)
		}
		return nil
	}
}

// readyWait is how long open waits for a page's runtime: a fresh server and
// Chrome's first load of it took more than 20 seconds once on a machine
// under sixteen other runs, and the wait costs nothing where the page comes.
const readyWait = time.Minute

// serverLife is how long the server of one run lives at most: the run may
// wait readyWait for its first page and then makes three navigations.
const serverLife = 3 * time.Minute

// open loads url in the page and waits until the runtime is ready; false
// after readyWait.
func (c *cdp) open(url string) bool {
	c.t.Helper()
	c.call("Page.navigate", map[string]any{"url": url})
	check := `location.href === ` + strconv.Quote(url) + ` && document.documentElement?.dataset.templstack === "ready"`
	for start := time.Now(); time.Since(start) < readyWait; time.Sleep(25 * time.Millisecond) {
		ready := false
		if c.try(check, &ready) == nil && ready {
			return true
		}
	}
	return false
}

// chrome returns the browser to run; CHROME names it when it is not in PATH.
func chrome(t *testing.T) string {
	t.Helper()
	for _, name := range []string{os.Getenv("CHROME"), "google-chrome-stable", "google-chrome", "chromium", "chromium-browser"} {
		if path, err := exec.LookPath(name); name != "" && err == nil {
			return path
		}
	}
	t.Fatal("the end-to-end test needs Google Chrome or Chromium; set CHROME to its path")
	return ""
}

// startChrome starts headless, muted Chrome on about:blank, attached over
// the DevTools Protocol, with script evaluated in every new document before
// its own scripts. Chrome ends with the test, or after limit.
func startChrome(t *testing.T, script string, limit time.Duration) *cdp {
	t.Helper()
	if err := os.MkdirAll(".templstack", 0o755); err != nil {
		t.Fatal(err)
	}
	profile, err := os.MkdirTemp(".templstack", "chrome")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(profile) })
	toChrome, in, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	out, fromChrome, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), limit)
	command := exec.CommandContext(ctx, chrome(t),
		"--headless=new", "--disable-gpu", "--no-first-run", "--disable-extensions", "--mute-audio",
		"--disable-dev-shm-usage", "--no-sandbox", "--window-size=1000,1400", "--user-data-dir="+profile,
		"--remote-debugging-pipe", "about:blank")
	command.ExtraFiles = []*os.File{toChrome, fromChrome} // descriptors 3 and 4
	if err := command.Start(); err != nil {
		cancel()
		t.Fatal(err)
	}
	toChrome.Close()
	fromChrome.Close()
	t.Cleanup(sync.OnceFunc(func() {
		in.Close() // Chrome exits when its pipe closes
		command.Wait()
		cancel()
	}))
	c := &cdp{t: t, in: in, out: bufio.NewReader(out)}
	var targets struct {
		TargetInfos []struct {
			TargetID string `json:"targetId"`
			Type     string `json:"type"`
		} `json:"targetInfos"`
	}
	if err := json.Unmarshal(c.call("Target.getTargets", map[string]any{}), &targets); err != nil {
		t.Fatal(err)
	}
	for _, target := range targets.TargetInfos {
		if target.Type == "page" {
			var attached struct {
				SessionID string `json:"sessionId"`
			}
			json.Unmarshal(c.call("Target.attachToTarget", map[string]any{"targetId": target.TargetID, "flatten": true}), &attached)
			c.session = attached.SessionID
			break
		}
	}
	if c.session == "" {
		t.Fatal("no page to attach to")
	}
	c.call("Page.enable", map[string]any{})
	c.call("Page.addScriptToEvaluateOnNewDocument", map[string]any{"source": script})
	return c
}

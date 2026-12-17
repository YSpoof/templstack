//go:build e2e

// Package gatenav_test drives headless Chrome against the gate pages
// (internal/gate): the measurement of gate 3 and the view navigation's
// tests. A package of its own: the gate's route tree, registered by its
// import, would make every other end-to-end test a program with trees.
package gatenav_test

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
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

// evaluate runs expression in the page, awaiting a promise, and returns its
// value as text.
func (c *cdp) evaluate(expression string) string {
	c.t.Helper()
	var result struct {
		Result struct {
			Value any `json:"value"`
		} `json:"result"`
		ExceptionDetails any `json:"exceptionDetails"`
	}
	raw := c.call("Runtime.evaluate", map[string]any{"expression": expression, "awaitPromise": true, "returnByValue": true})
	if err := json.Unmarshal(raw, &result); err != nil || result.ExceptionDetails != nil {
		c.t.Fatalf("evaluate %s: %v %v", expression, err, result.ExceptionDetails)
	}
	text, _ := json.Marshal(result.Result.Value)
	return string(text)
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

// openPage loads url in headless Chrome, attached over the DevTools
// Protocol, and waits for the runtime to start; stop ends Chrome, as the
// test's end does at the latest, or a minute.
func openPage(t *testing.T, url string) (c *cdp, stop func()) {
	return openPageFor(t, url, time.Minute)
}

// openPageFor is openPage with Chrome ended after limit.
func openPageFor(t *testing.T, url string, limit time.Duration) (c *cdp, stop func()) {
	profile, err := os.MkdirTemp("../../testdata", "tmp")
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
	t.Cleanup(cancel)
	command := exec.CommandContext(ctx, chrome(t),
		"--headless=new", "--disable-gpu", "--no-first-run", "--disable-extensions", "--mute-audio",
		"--disable-dev-shm-usage", "--no-sandbox", "--user-data-dir="+profile,
		"--remote-debugging-pipe", "about:blank")
	command.ExtraFiles = []*os.File{toChrome, fromChrome} // descriptors 3 and 4
	if err := command.Start(); err != nil {
		t.Fatal(err)
	}
	toChrome.Close()
	fromChrome.Close()
	stop = sync.OnceFunc(func() {
		in.Close() // Chrome exits when its pipe closes
		command.Wait()
	})
	t.Cleanup(stop)
	c = &cdp{t: t, in: in, out: bufio.NewReader(out)}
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
	perfOpen(t, c, url)
	return c, stop
}

// perfOpen loads url in c's page and waits for the runtime.
func perfOpen(t *testing.T, c *cdp, url string) {
	t.Helper()
	c.call("Page.navigate", map[string]any{"url": url})
	time.Sleep(50 * time.Millisecond) // the old page may still say ready
	for start := time.Now(); c.evaluate(`document.documentElement?.dataset.templstack === "ready" && location.href === `+strconv.Quote(url)) != "true"; {
		if time.Since(start) > 20*time.Second {
			t.Fatalf("%s: the runtime was not ready after 20 seconds: %s", url, c.evaluate(`[location.href, document.readyState, document.documentElement?.dataset.templstack, document.title]`))
		}
		time.Sleep(25 * time.Millisecond)
	}
}

// perfEnv returns the positive integer in the environment variable name,
// or fallback.
func perfEnv(name string, fallback int) int {
	if n, err := strconv.Atoi(os.Getenv(name)); err == nil && n > 0 {
		return n
	}
	return fallback
}

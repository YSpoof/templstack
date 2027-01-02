package differ

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"strconv"
	"testing"
	"time"

	"github.com/yspoof/templstack/internal/chrometest"
	"github.com/yspoof/templstack/internal/testscale"
)

// cdp is a page of headless Chrome, attached over the DevTools Protocol
// (internal/chrometest).
type cdp struct {
	t       *testing.T
	pipe    *chrometest.Pipe
	session string
}

// call sends method with params in the page's session and returns its
// result.
func (c *cdp) call(method string, params map[string]any) jsontext.Value {
	c.t.Helper()
	return c.pipe.Call(c.t, c.session, method, params)
}

// pipeError is what broke the pipe: no later question gets an answer.
type pipeError struct{ error }

// try runs expression in the page, awaiting a promise, and decodes its
// value into v. It returns what went wrong: a thrown expression, or a
// document that went away while it ran (a navigation that loaded a
// document), or a pipeError.
func (c *cdp) try(expression string, v any) error {
	c.t.Helper()
	raw, err := c.pipe.Ask(c.session, "Runtime.evaluate", map[string]any{"expression": expression, "awaitPromise": true, "returnByValue": true})
	var refused chrometest.Refused
	switch {
	case errors.As(err, &refused):
		return fmt.Errorf("evaluate %.120s: %s", expression, refused)
	case err != nil:
		return pipeError{err}
	}
	var result struct {
		Result struct {
			Value jsontext.Value `json:"value"`
		} `json:"result"`
		ExceptionDetails jsontext.Value `json:"exceptionDetails"`
	}
	if err := json.Unmarshal(raw, &result); err != nil {
		return err
	}
	switch {
	case result.ExceptionDetails != nil:
		return fmt.Errorf("evaluate %.120s: %.400s", expression, result.ExceptionDetails)
	case v == nil || result.Result.Value == nil:
		return nil
	}
	if err := json.Unmarshal(result.Result.Value, v); err != nil {
		return fmt.Errorf("evaluate %.120s: %v: %.200s", expression, err, result.Result.Value)
	}
	return nil
}

// readyWait is how long open waits for a page's runtime: a fresh server and
// Chrome's first load of it took more than 20 seconds once on a machine
// under sixteen other runs, and the wait costs nothing where the page comes.
// testscale lengthens it.
var readyWait = testscale.Limit(time.Minute)

// serverLife is how long the server of one run lives at most: the run may
// wait readyWait for its first page and then makes three navigations.
// testscale lengthens it.
var serverLife = testscale.Limit(3 * time.Minute)

// open loads url in the page and waits until the runtime is ready; false
// after readyWait. A broken pipe fails the test, with how Chrome ended.
func (c *cdp) open(url string) bool {
	c.t.Helper()
	c.call("Page.navigate", map[string]any{"url": url})
	check := `location.href === ` + strconv.Quote(url) + ` && document.documentElement?.dataset.templstack === "ready"`
	for start := time.Now(); time.Since(start) < readyWait; time.Sleep(25 * time.Millisecond) {
		ready := false
		err := c.try(check, &ready)
		var broken pipeError
		switch {
		case errors.As(err, &broken):
			c.t.Fatalf("open %s: %v", url, broken)
		case err == nil && ready:
			return true
		}
	}
	return false
}

// startChrome starts headless, muted Chrome on about:blank, attached over
// the DevTools Protocol, with script evaluated in every new document before
// its own scripts. Chrome ends with the test, or after limit.
func startChrome(t *testing.T, script string, limit time.Duration) *cdp {
	t.Helper()
	pipe, _ := chrometest.Start(t, limit, nil, "--window-size=1000,1400")
	c := &cdp{t: t, pipe: pipe, session: pipe.Page(t)}
	c.call("Page.enable", map[string]any{})
	c.call("Page.addScriptToEvaluateOnNewDocument", map[string]any{"source": script})
	return c
}

//go:build e2e

// Package gatenav_test drives headless Chrome against the gate pages
// (internal/gate): the measurement of gate 3 and the view navigation's
// tests. A package of its own: the gate's route tree, registered by its
// import, would make every other end-to-end test a program with trees.
package gatenav_test

import (
	"encoding/json/jsontext"
	"os"
	"strconv"
	"testing"
	"time"

	"github.com/yspoof/templstack/browser/e2e/uncaught"
	"github.com/yspoof/templstack/internal/chrometest"
	"github.com/yspoof/templstack/internal/testscale"
)

// cdp is a page of headless Chrome, attached over the DevTools Protocol
// (internal/chrometest), as browser/e2e's.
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

// evaluate runs expression in the page, awaiting a promise, and returns its
// value as text.
func (c *cdp) evaluate(expression string) string {
	c.t.Helper()
	return c.pipe.Evaluate(c.t, c.session, expression)
}

// openPage loads url in headless Chrome, attached over the DevTools
// Protocol, and waits for the runtime to start; stop ends Chrome, as the
// test's end does at the latest, or a minute.
func openPage(t *testing.T, url string) (c *cdp, stop func()) {
	return openPageFor(t, url, time.Minute)
}

// openPageFor is openPage with Chrome ended after limit. Before stop ends
// Chrome it fails the test for an uncaught error of any of the page's
// documents (package uncaught).
func openPageFor(t *testing.T, url string, limit time.Duration) (c *cdp, stop func()) {
	pipe, end := chrometest.Start(t, limit, nil)
	c = &cdp{t: t, pipe: pipe, session: pipe.Page(t)}
	stopped := false
	stop = func() {
		t.Helper()
		if stopped {
			return
		}
		stopped = true
		defer end()
		uncaught.CheckPage(t, c.pipe, c.session)
	}
	t.Cleanup(stop)
	uncaught.Record(t, c.pipe, c.session)
	perfOpen(t, c, url)
	return c, stop
}

// perfOpen loads url in c's page and waits for the runtime.
func perfOpen(t *testing.T, c *cdp, url string) {
	t.Helper()
	c.call("Page.navigate", map[string]any{"url": url})
	time.Sleep(50 * time.Millisecond) // the old page may still say ready
	limit := testscale.Limit(20 * time.Second)
	for start := time.Now(); c.evaluate(`document.documentElement?.dataset.templstack === "ready" && location.href === `+strconv.Quote(url)) != "true"; {
		if time.Since(start) > limit {
			t.Fatalf("%s: the runtime was not ready after %v: %s", url, limit, c.evaluate(`[location.href, document.readyState, document.documentElement?.dataset.templstack, document.title]`))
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

//go:build e2e

// Package uncaught fails an end-to-end test whose page threw an error or
// rejected a promise that nothing handled, or failed to load a resource,
// unless the test expects it (Expect). The page records them (Script); the
// function that loads the page reads the record at its end and gives it to
// Check.
//
// The record does not see: an error in a worker or a service worker, or in
// an iframe; what came before an answer with Clear-Site-Data, or on another
// origin the tab showed earlier (a test that changes port, as
// perfbind_e2e_test.go). A rejection handled later still counts.
package uncaught

import (
	"encoding/json/v2"
	"errors"
	"html"
	"regexp"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/yspoof/templstack/internal/chrometest"
	"github.com/yspoof/templstack/internal/testscale"
)

// Script is a classic script that runs before any other of its document. It
// records in globalThis.e2eUncaught each error nothing caught, with its
// place, each promise rejected with no handler, with its stack, and the
// address of each resource that failed to load, each message once. The
// record is the tab's: it is kept in sessionStorage and read from there each
// time, so an error of a document left counts in the next one, and in one
// the back-forward cache gives back. A document that has a record also holds
// it in <pre id="e2eUncaught">, for the tests that read a dump of the page;
// it is a child of the html element, which a navigation in place keeps. A
// second Script in the same document does nothing.
const Script = `if (!("e2eUncaught" in globalThis)) {
  const own = []; // what this document recorded, also where there is no storage (about:blank)
  const all = () => {
    let stored = [];
    try {
      stored = JSON.parse(sessionStorage.getItem("e2eUncaught") ?? "[]");
    } catch {}
    return [...new Set([...stored, ...own])];
  };
  Object.defineProperty(globalThis, "e2eUncaught", { get: all });
  const show = () => {
    let shown = document.querySelector("pre#e2eUncaught");
    if (shown === null) {
      shown = document.createElement("pre");
      shown.id = "e2eUncaught";
      shown.hidden = true;
      document.documentElement?.append(shown);
    }
    shown.textContent = JSON.stringify(all());
  };
  const record = (what) => {
    own.push(what);
    try {
      sessionStorage.setItem("e2eUncaught", JSON.stringify(all()));
    } catch {}
    show();
  };
  addEventListener("error", (e) => {
    const { target } = e;
    if (target === window) record(e.message + " (" + e.filename + ":" + e.lineno + ":" + e.colno + ")");
    else record("failed to load " + (target.src || target.href || target.localName));
  }, true);
  addEventListener("unhandledrejection", ({ reason }) => record("unhandled rejection: " + String(reason) + (reason?.stack ? " (" + reason.stack + ")" : "")));
  if (all().length > 0) addEventListener("DOMContentLoaded", show);
}
`

// expectations are the messages each test under way expects, by its name.
var (
	mu           sync.Mutex
	expectations = map[string][]*expectation{}
)

type expectation struct {
	parts []string
	met   bool
}

// Expect says that the pages t and its subtests load report an uncaught
// message that contains each of parts, because the test provokes it. One
// that never comes fails the test. Call it before the page is opened, with
// a comment that gives the reason.
func Expect(t testing.TB, parts ...string) {
	t.Helper()
	expected := &expectation{parts: parts}
	mu.Lock()
	defer mu.Unlock()
	expectations[t.Name()] = append(expectations[t.Name()], expected)
	t.Cleanup(func() {
		mu.Lock()
		defer mu.Unlock()
		expectations[t.Name()] = slices.DeleteFunc(expectations[t.Name()], func(e *expectation) bool { return e == expected })
		if !expected.met && !t.Failed() && !t.Skipped() {
			t.Errorf("no page reported the uncaught error expected: %q", parts)
		}
	})
}

// Check fails t for each message of found that neither t nor a test it is a
// subtest of expects.
func Check(t testing.TB, found []string) {
	t.Helper()
	mu.Lock()
	defer mu.Unlock()
	for _, message := range found {
		if !expected(t.Name(), message) {
			t.Errorf("the page reported an uncaught error: %s", message)
		}
	}
}

// expected reports whether the test name or one above it expects message,
// and marks every expectation it meets.
func expected(name, message string) (found bool) {
	for {
		for _, e := range expectations[name] {
			if !slices.ContainsFunc(e.parts, func(part string) bool { return !strings.Contains(message, part) }) {
				e.met = true
				found = true
			}
		}
		above := strings.LastIndexByte(name, '/')
		if above < 0 {
			return found
		}
		name = name[:above]
	}
}

var shown = regexp.MustCompile(`(?s)<pre id="e2eUncaught"[^>]*>(.*?)</pre>`)

// CheckDump is Check with the record of a dumped document. A document
// without Script fails t: it would pass whatever its page threw.
func CheckDump(t testing.TB, dom []byte) {
	t.Helper()
	if !strings.Contains(string(dom), "/e2e/recorder.js") && !strings.Contains(string(dom), `"e2eUncaught" in globalThis`) {
		t.Errorf("the page does not record its uncaught errors: it has no recorder")
	}
	record := shown.FindSubmatch(dom)
	if record == nil {
		return
	}
	var found []string
	if err := json.Unmarshal([]byte(html.UnescapeString(string(record[1]))), &found); err != nil {
		t.Errorf("the record of uncaught errors: %v", err)
	}
	Check(t, found)
}

// Record has every document the page of session loads from now on start
// with Script.
func Record(t testing.TB, pipe *chrometest.Pipe, session string) {
	t.Helper()
	pipe.Call(t, session, "Page.enable", map[string]any{})
	pipe.Call(t, session, "Page.addScriptToEvaluateOnNewDocument", map[string]any{"source": Script})
}

// read gives the record once the tasks waiting in the page have run, so a
// rejection of the last step is in it.
const read = `(() => {
  const { promise, resolve } = Promise.withResolvers();
  setTimeout(() => resolve(globalThis.e2eUncaught ?? null), 0);
  return promise;
})()`

// CheckPage is Check with the record of the page of session, after Record. A
// document replaced under the question is asked again.
func CheckPage(t testing.TB, pipe *chrometest.Pipe, session string) {
	t.Helper()
	var result struct {
		Result struct {
			Value []string `json:"value"`
		} `json:"result"`
	}
	for start := time.Now(); ; time.Sleep(50 * time.Millisecond) {
		raw, err := pipe.Ask(session, "Runtime.evaluate", map[string]any{"expression": read, "awaitPromise": true, "returnByValue": true})
		if err == nil {
			err = json.Unmarshal(raw, &result)
		}
		if err == nil && result.Result.Value != nil {
			Check(t, result.Result.Value)
			return
		}
		var refused chrometest.Refused
		if err != nil && !errors.As(err, &refused) || time.Since(start) > testscale.Limit(5*time.Second) {
			t.Errorf("the page's uncaught errors are unknown: %v", err)
			return
		}
	}
}

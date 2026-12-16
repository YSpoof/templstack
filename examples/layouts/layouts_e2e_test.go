//go:build e2e

package main

import (
	"bytes"
	"context"
	"encoding/json/v2"
	"html"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"testing"
	"time"
)

// visitor plays the visitor on /: it clicks the sidebar's button twice,
// opens its group, types in its search box and leaves the focus there,
// waits for the clock to tick, then follows the nav link to /posts/summary,
// a page of the same layouts, and to /posts, a page of other layouts. It
// writes what it saw into the html element's data-e2e attribute, which
// Chrome prints with the document.
const visitor = `<script type="module">
const pause = (ms = 20) => {
  const { promise, resolve } = Promise.withResolvers();
  setTimeout(resolve, ms);
  return promise;
};
const until = async (done) => {
  for (let tries = 0; tries < 500 && !done(); tries++) await pause();
};
const q = (selector) => document.querySelector(selector);
const clock = () => Number(/\d+/.exec(q("p.clock").textContent)[0]);
const navigated = (action) => {
  const { promise, resolve } = Promise.withResolvers();
  document.addEventListener("templstack:navigate", (event) => resolve(event.detail), { once: true });
  action();
  return promise;
};
const sidebar = () => ({
  clicks: q("button.clicks").textContent,
  open: q("details.group").open,
  search: q("input.search").value,
  focused: document.activeElement === q("input.search"),
  heading: q("main h1, main h2")?.textContent ?? "",
});
while (document.documentElement.getAttribute("data-templstack") !== "ready") await pause();
q("button.clicks").click();
q("button.clicks").click();
q("details.group").open = true;
const box = q("input.search");
box.value = "hello";
box.dispatchEvent(new Event("input", { bubbles: true }));
box.focus();
await until(() => clock() >= 1);
const body = document.body;
const aside = q("aside.sidebar");
const first = await navigated(() => q('nav a[href="/posts/summary"]').click());
await pause();
const ticked = clock();
const kept = {
  ...sidebar(),
  swap: first.swap,
  sameBody: document.body === body,
  sameAside: q("aside.sidebar") === aside,
  current: q('nav a[href="/posts/summary"]').getAttribute("aria-current"),
  homeCurrent: q('nav a[href="/"]').getAttribute("aria-current"),
};
await until(() => clock() > ticked);
kept.ticking = clock() > ticked;
const second = await navigated(() => q('nav a[href="/posts"]').click());
await pause();
const replaced = { ...sidebar(), swap: second.swap, sameBody: document.body === body, clock: clock() };
document.documentElement.setAttribute("data-e2e", JSON.stringify({ kept, replaced }));
</script>`

// historyDriver hides the Navigation API, so the runtime runs its History
// driver; it runs before the runtime's module.
const historyDriver = `<script>Object.defineProperty(window, "navigation", { value: undefined, configurable: true });</script>`

var seenAttr = regexp.MustCompile(`data-e2e="([^"]*)"`)

// TestLayoutStateSurvives navigates in headless Chrome, under each driver,
// between two pages of the root layout alone and then to a page of other
// layouts: the first navigation replaces the page region alone, so the
// sidebar keeps its count, open group, typed text, focus and running clock,
// and its links are marked for the new address; the second replaces the
// body, and the sidebar starts again.
func TestLayoutStateSurvives(t *testing.T) {
	for _, driver := range []string{"api", "history"} {
		t.Run(driver, func(t *testing.T) {
			script := visitor
			if driver == "history" {
				script = historyDriver + visitor
			}
			var seen struct {
				Kept struct {
					Clicks, Search, Heading, Swap, Current string
					HomeCurrent                            *string
					Open, Focused, SameBody, SameAside     bool
					Ticking                                bool
				}
				Replaced struct {
					Clicks, Search, Heading, Swap string
					Open, SameBody                bool
					Clock                         int
				}
			}
			visit(t, script, &seen)
			k, r := seen.Kept, seen.Replaced
			if k.Swap != "page" || !k.SameBody || !k.SameAside || k.Heading != "Summary" {
				t.Errorf("not a page swap: %+v", k)
			}
			if k.Clicks != "Clicked 2 times" || !k.Open || k.Search != "hello" || !k.Ticking {
				t.Errorf("the sidebar's state is lost: %+v", k)
			}
			if !k.Focused {
				t.Errorf("the focus left the sidebar's search box: %+v", k)
			}
			if k.Current != "page" || k.HomeCurrent != nil {
				t.Errorf("the nav links are not marked for /posts/summary: %+v", k)
			}
			if r.Swap != "body" || r.SameBody || r.Clicks != "Clicked 0 times" || r.Open || r.Search != "" || r.Clock > 1 {
				t.Errorf("a page of other layouts kept the sidebar: %+v", r)
			}
		})
	}
}

// visit serves the example with script added to the document of /, loads
// it in Chrome and decodes what the script wrote into seen.
func visit(t *testing.T, script string, seen any) {
	t.Helper()
	page := Handler()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" || r.Header.Get("X-Templstack-Navigate") != "" {
			page.ServeHTTP(w, r)
			return
		}
		answer := httptest.NewRecorder()
		page.ServeHTTP(answer, r)
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write([]byte(strings.Replace(answer.Body.String(), "</body>", script+"</body>", 1)))
	}))
	defer server.Close()
	m := seenAttr.FindStringSubmatch(dumpDOM(t, server.URL+"/"))
	if m == nil {
		t.Fatal("the visitor wrote nothing")
	}
	if err := json.Unmarshal([]byte(html.UnescapeString(m[1])), seen, json.MatchCaseInsensitiveNames(true)); err != nil {
		t.Fatal(err)
	}
}

// dumpDOM loads url in headless Chrome and returns the document after it
// settled. CHROME names the browser when it is not in PATH.
func dumpDOM(t *testing.T, url string) string {
	t.Helper()
	browser := ""
	for _, name := range []string{os.Getenv("CHROME"), "google-chrome-stable", "google-chrome", "chromium", "chromium-browser"} {
		if path, err := exec.LookPath(name); name != "" && err == nil {
			browser = path
			break
		}
	}
	if browser == "" {
		t.Fatal("this test needs Google Chrome or Chromium; set CHROME to its path")
	}
	// The profile stays inside the repository; nothing is written elsewhere.
	profile, err := os.MkdirTemp("testdata", "chrome")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(profile)
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	command := exec.CommandContext(ctx, browser,
		"--headless=new", "--disable-gpu", "--no-first-run", "--disable-extensions", "--mute-audio",
		"--disable-dev-shm-usage", "--no-sandbox", "--window-size=800,400", "--user-data-dir="+profile,
		"--virtual-time-budget=30000", "--dump-dom", url)
	var stderr bytes.Buffer
	command.Stderr = &stderr
	dom, err := command.Output()
	if err != nil {
		t.Fatalf("chrome: %v\n%s", err, stderr.String())
	}
	return string(dom)
}

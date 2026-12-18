//go:build e2e

package main

import (
	"encoding/json/v2"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/yspoof/templstack/ui"
)

// visitor reads the development list and the page's sentence after the
// document load, after a click on + 1, and after a navigation in place to
// /?again=1, through a link it adds. It posts what it saw to /e2e/result:
// development mode keeps an event stream open, so Chrome never goes idle
// and the test ends it once the result is in.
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
const lines = () => (q("pre.templstack-debug")?.textContent ?? "").split("\n").filter((l) => l !== "");
const sentence = () => [...document.querySelectorAll("p")].map((p) => p.textContent).find((t) => t.startsWith("Hello, ")) ?? "";
const seen = () => ({ lines: lines(), sentence: sentence() });
while (document.documentElement.getAttribute("data-templstack") !== "ready") await pause();
await until(() => lines().length >= 3);
const loaded = seen();
q("button.plus").click();
await until(() => lines().some((l) => l.endsWith(" i = 3")));
const clicked = seen();
const { promise, resolve } = Promise.withResolvers();
document.addEventListener("templstack:navigate", (event) => resolve(event.detail), { once: true });
const link = document.createElement("a");
link.href = "/?again=1";
document.body.append(link);
link.click();
const detail = await Promise.race([promise, pause(10000).then(() => ({ swap: "no templstack:navigate in 10 seconds" }))]);
await until(() => lines().some((l) => l.endsWith(" i = 2")));
await pause(1500);
await fetch("/e2e/result", { method: "POST", body: JSON.stringify({ loaded, clicked, navigated: { ...seen(), swap: detail.swap, render: detail.render ?? "" } }) });
</script>`

// navEnv, set in the child TestDebugListInChrome starts, names how the
// child's navigations render: "server" or "browser".
const navEnv = "DEV_SIGNALS_E2E_NAV"

// TestDebugListInChrome: in development mode the layout's list shows the
// page's signals and derived value, as the page shows them, after the
// document load, after a click and after a navigation in place, rendered by
// the server or by the browser. Development mode is read once at start, so
// the test runs itself again in a process with TEMPLSTACK_DEV=1.
func TestDebugListInChrome(t *testing.T) {
	nav := os.Getenv(navEnv)
	if nav == "" {
		for _, nav := range []string{"server", "browser"} {
			command := exec.Command(os.Args[0], "-test.run=^TestDebugListInChrome$", "-test.v", "-test.count=1")
			command.Env = append(os.Environ(), "TEMPLSTACK_DEV=1", navEnv+"="+nav)
			out, err := command.CombinedOutput()
			if err != nil || !strings.Contains(string(out), "--- PASS: TestDebugListInChrome") {
				t.Errorf("navigations by the %s: %v\n%s", nav, err, out)
			}
		}
		return
	}
	ui.ServerNavigation(nav == "server")
	page := Handler()
	results := make(chan []byte, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost && r.URL.Path == "/e2e/result" {
			body, _ := io.ReadAll(r.Body)
			select {
			case results <- body:
			default:
			}
			return
		}
		if r.URL.Path != "/" || r.URL.RawQuery != "" {
			page.ServeHTTP(w, r)
			return
		}
		answer := httptest.NewRecorder()
		page.ServeHTTP(answer, r)
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write([]byte(strings.Replace(answer.Body.String(), "</body>", visitor+"</body>", 1)))
	}))
	defer server.Close()
	type moment struct {
		Lines        []string
		Sentence     string
		Swap, Render string
	}
	var seen struct{ Loaded, Clicked, Navigated moment }
	if err := json.Unmarshal(runChrome(t, server.URL+"/", results), &seen, json.MatchCaseInsensitiveNames(true)); err != nil {
		t.Fatal(err)
	}
	t.Logf("saw %+v", seen)
	for _, c := range []struct {
		what  string
		at    moment
		count int
	}{{"after the document load", seen.Loaded, 2}, {"after the click", seen.Clicked, 3}, {"after the navigation", seen.Navigated, 2}} {
		want := []string{" i = " + fmt.Sprint(c.count), ` t = "Ada"`, " derived = " + fmt.Sprint(2*c.count)}
		if s := fmt.Sprintf("Hello, Ada: %d and %d.", c.count, 2*c.count); c.at.Sentence != s {
			t.Errorf("%s the page says %q, want %q", c.what, c.at.Sentence, s)
		}
		for _, w := range want {
			if !slices.ContainsFunc(c.at.Lines, func(l string) bool { return strings.HasSuffix(l, w) }) {
				t.Errorf("%s the list %q lacks a line ending in %q", c.what, c.at.Lines, w)
			}
		}
		if len(c.at.Lines) != len(want) {
			t.Errorf("%s the list has %d lines, want %d: %q", c.what, len(c.at.Lines), len(want), c.at.Lines)
		}
	}
	if seen.Navigated.Swap == "" || seen.Navigated.Swap == "none" {
		t.Errorf("the navigation was not in place: swap %q", seen.Navigated.Swap)
	}
}

// runChrome opens url in headless Chrome and returns what the visitor
// posted, within 60 seconds.
func runChrome(t *testing.T, url string, results chan []byte) []byte {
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
	if err := os.MkdirAll(".templstack", 0o755); err != nil {
		t.Fatal(err)
	}
	profile, err := os.MkdirTemp(".templstack", "chrome")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(profile)
	command := exec.Command(browser, "--headless=new", "--disable-gpu", "--no-first-run", "--disable-extensions", "--mute-audio",
		"--disable-dev-shm-usage", "--no-sandbox", "--window-size=800,600", "--user-data-dir="+profile, url)
	// Its own process group, so stopping it stops its helper processes too.
	command.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	if err := command.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		syscall.Kill(-command.Process.Pid, syscall.SIGKILL)
		command.Wait()
	}()
	select {
	case body := <-results:
		return body
	case <-time.After(60 * time.Second):
		t.Fatal("the visitor posted no result within 60 seconds")
		return nil
	}
}

//go:build e2e

package main

import (
	"bytes"
	"context"
	"encoding/json/v2"
	"fmt"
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

// visitor plays the visitor in the page. It types a name, edits the
// greeting, opens the details, ticks the newsletter and the second task, and
// switches to Portuguese; then it removes the first task. After each
// refresh in place it writes what it sees into the html element's data-e2e
// attribute, which Chrome prints with the document.
const visitor = `<script type="module">
const pause = () => {
  const { promise, resolve } = Promise.withResolvers();
  setTimeout(resolve, 20);
  return promise;
};
const swapped = async (body, done) => {
  for (let tries = 0; tries < 250 && (document.body === body || !done()); tries++) await pause();
  await pause();
};
const byId = (id) => document.getElementById(id);
const type = (id, text) => {
  byId(id).value = text;
  byId(id).dispatchEvent(new Event("input", { bubbles: true }));
};
while (document.documentElement.getAttribute("data-templstack") !== "ready") await pause();
const entries = history.length;
type("greeting", "Hi there");
type("name", "Ada");
byId("name").focus();
byId("name").setSelectionRange(1, 2);
byId("more").open = true;
byId("news").click();
byId("task-2").click();
await pause();
let body = document.body;
document.querySelector("button.pt").click();
await swapped(body, () => document.documentElement.lang === "pt");
const switched = {
  lang: document.documentElement.lang,
  title: document.title,
  heading: document.querySelector("h1").textContent,
  name: byId("name").value,
  greeting: byId("greeting").value,
  open: byId("more").open,
  news: byId("news").checked,
  focused: document.activeElement === byId("name"),
  selection: [byId("name").selectionStart, byId("name").selectionEnd],
  entries: history.length - entries,
  swapped: document.body !== body,
};
body = document.body;
byId("removeFirst").click();
await swapped(body, () => byId("task-1") === null);
const removed = {
  rows: [...document.querySelectorAll("li input")].map((box) => [box.id, box.checked]),
  name: byId("name").value,
  entries: history.length - entries,
};
document.documentElement.setAttribute("data-e2e", JSON.stringify({ switched, removed }));
</script>`

var seenAttr = regexp.MustCompile(`data-e2e="([^"]*)"`)

// TestSwitchKeepsTypedText switches the language in headless Chrome after
// typing: the page comes back in Portuguese, in place, with the typed name,
// the open details, the ticked box and the focus where they were, the
// greeting the server's, and no history entry. Removing the first task on
// the server keeps the tick on the second task, not on the third.
func TestSwitchKeepsTypedText(t *testing.T) {
	page := Handler()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// The visitor joins the first document only, not the page the
		// refresh fetches.
		if r.URL.Path != "/" || r.Header.Get("X-Templstack-Navigate") != "" {
			page.ServeHTTP(w, r)
			return
		}
		answer := httptest.NewRecorder()
		page.ServeHTTP(answer, r)
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write([]byte(strings.Replace(answer.Body.String(), "</body>", visitor+"</body>", 1)))
	}))
	defer server.Close()
	m := seenAttr.FindStringSubmatch(dumpDOM(t, server.URL+"/"))
	if m == nil {
		t.Fatal("the visitor wrote nothing")
	}
	var seen struct {
		Switched struct {
			Lang, Title, Heading, Name, Greeting string
			Open, News, Focused, Swapped         bool
			Selection                            []int
			Entries                              int
		}
		Removed struct {
			Rows    [][2]any
			Name    string
			Entries int
		}
	}
	if err := json.Unmarshal([]byte(html.UnescapeString(m[1])), &seen, json.MatchCaseInsensitiveNames(true)); err != nil {
		t.Fatal(err)
	}
	s := seen.Switched
	if s.Lang != "pt" || s.Title != "Seu perfil" || s.Heading != "Seu perfil" || !s.Swapped {
		t.Errorf("not in Portuguese in place: %+v", s)
	}
	if s.Name != "Ada" || !s.Open || !s.News {
		t.Errorf("what the visitor entered is lost: %+v", s)
	}
	if s.Greeting != "Olá" {
		t.Errorf("the greeting the server changed shows %q, want the server's %q", s.Greeting, "Olá")
	}
	if !s.Focused || len(s.Selection) != 2 || s.Selection[0] != 1 || s.Selection[1] != 2 || s.Entries != 0 {
		t.Errorf("focus, selection or history: %+v", s)
	}
	r := seen.Removed
	if fmt.Sprint(r.Rows) != "[[task-2 true] [task-3 false]]" || r.Name != "Ada" || r.Entries != 0 {
		t.Errorf("after the first task was removed: %+v", r)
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
		"--disable-dev-shm-usage", "--no-sandbox", "--user-data-dir="+profile,
		"--virtual-time-budget=30000", "--dump-dom", url)
	var stderr bytes.Buffer
	command.Stderr = &stderr
	dom, err := command.Output()
	if err != nil {
		t.Fatalf("chrome: %v\n%s", err, stderr.String())
	}
	return string(dom)
}

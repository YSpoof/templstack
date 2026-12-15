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
const visitor = helpers + `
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

// helpers opens the visitor scripts: it waits until the page reacts to
// input. swapped(body, done) waits until the body is another and done().
const helpers = `<script type="module">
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
`

// scroller makes the page taller than the window, scrolls it to 150 and
// refreshes it four times: with the focus in the field of the open modal
// dialog, in the name field near the top, in a task box far below, and
// nowhere. It
// writes scrollY before each refresh, when templstack:navigate fires and
// after. Chrome dispatches blur on the focused field while the swap removes
// the old body, the new one already above it; a listener that reads the
// layout there (the page's, an extension's) lets scroll anchoring move the
// scroll by the new body's height, and the removal then leaves it at the end
// of the page. The script's own listener reads it.
const scroller = helpers + `
const style = document.createElement("style");
style.textContent = "body { min-height: 3000px } h2 { margin-top: 1500px }";
document.head.append(style);
document.addEventListener("blur", () => document.documentElement.offsetHeight, true);
const seen = {};
const refresh = async (name, focus, button) => {
  scrollTo(0, 150);
  await pause();
  focus();
  const before = scrollY;
  let atNavigate = null;
  document.addEventListener("templstack:navigate", () => (atNavigate = scrollY), { once: true });
  const body = document.body;
  document.querySelector(button).click();
  await swapped(body, () => atNavigate !== null);
  seen[name] = [before, atNavigate, scrollY];
};
await refresh("dialog", () => {
  byId("openNote").click();
  byId("note").focus();
}, "button.pt");
await refresh("name", () => byId("name").focus({ preventScroll: true }), "button.en");
await refresh("farBelow", () => byId("task-3").focus({ preventScroll: true }), "button.pt");
await refresh("noFocus", () => document.activeElement.blur(), "button.en");
document.documentElement.setAttribute("data-e2e", JSON.stringify(seen));
</script>`

var seenAttr = regexp.MustCompile(`data-e2e="([^"]*)"`)

// TestSwitchKeepsTypedText switches the language in headless Chrome after
// typing: the page comes back in Portuguese, in place, with the typed name,
// the open details, the ticked box and the focus where they were, the
// greeting the server's, and no history entry. Removing the first task on
// the server keeps the tick on the second task, not on the third.
func TestSwitchKeepsTypedText(t *testing.T) {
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
	visit(t, visitor, &seen)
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

// TestRefreshKeepsScroll refreshes the page scrolled to 150 in headless
// Chrome (the scroller script): the scroll stays where it was, also when
// templstack:navigate fires, wherever the focus was.
func TestRefreshKeepsScroll(t *testing.T) {
	var seen map[string][]float64
	visit(t, scroller, &seen)
	want := []float64{150, 150, 150}
	for _, name := range []string{"dialog", "name", "farBelow", "noFocus"} {
		if fmt.Sprint(seen[name]) != fmt.Sprint(want) {
			t.Errorf("%s: scrollY before, at templstack:navigate and after %v, want %v", name, seen[name], want)
		}
	}
}

// keeper opens the note dialog on the page scrolled to 150, types into its
// field, selects and switches the language: the dialog is open again,
// modal, with the text, the focus and the selection, the scroll where it
// was and no close event. Then it saves, which refreshes the page while its
// handler closes the dialog: the dialog ends closed, the note saved.
const keeper = helpers + `
const style = document.createElement("style");
style.textContent = "body { min-height: 3000px }";
document.head.append(style);
scrollTo(0, 150);
await pause();
let closes = 0;
document.addEventListener("close", () => closes++, true);
byId("openNote").click();
type("note", "Milk");
byId("note").focus();
byId("note").setSelectionRange(1, 3);
let body = document.body;
document.querySelector("button.pt").click();
await swapped(body, () => document.documentElement.lang === "pt");
const kept = {
  open: byId("noteDialog").open,
  modal: byId("noteDialog").matches(":modal"),
  text: byId("note").value,
  focused: document.activeElement === byId("note"),
  selection: [byId("note").selectionStart, byId("note").selectionEnd],
  scrollY,
  closes,
};
body = document.body;
byId("saveNote").click();
await swapped(body, () => byId("savedNote").textContent === "Milk");
const saved = { open: byId("noteDialog").open, note: byId("savedNote").textContent, text: byId("note").value };
document.documentElement.setAttribute("data-e2e", JSON.stringify({ kept, saved }));
</script>`

// TestRefreshKeepsOpenDialog plays keeper in headless Chrome.
func TestRefreshKeepsOpenDialog(t *testing.T) {
	var seen map[string]map[string]any
	visit(t, keeper, &seen)
	want := map[string]map[string]any{
		"kept":  {"open": true, "modal": true, "text": "Milk", "focused": true, "selection": []any{1.0, 3.0}, "scrollY": 150.0, "closes": 0.0},
		"saved": {"open": false, "note": "Milk", "text": "Milk"},
	}
	if fmt.Sprint(seen) != fmt.Sprint(want) {
		t.Errorf("saw %v\nwant %v", seen, want)
	}
}

// visit serves the application with script joined to the first document,
// not to the pages refreshes fetch, loads it in headless Chrome and decodes
// what the script wrote into the html element's data-e2e attribute into
// seen.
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

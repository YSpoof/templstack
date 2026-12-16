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

// typist plays the visitor: it types each text of typed into the CPF and
// the phone fields, as a key would, waits for the masks the handlers apply,
// and writes the fields' values into the body's data-e2e attribute, which
// Chrome prints with the document.
const typist = `<script type="module">
const typed = ["1", "123", "1234", "12345678909", "123456789091234", "a1b2c3"];
const pause = () => {
  const { promise, resolve } = Promise.withResolvers();
  setTimeout(resolve, 20);
  return promise;
};
const type = (input, value) => {
  input.value = value;
  input.dispatchEvent(new Event("input", { bubbles: true }));
};
while (document.documentElement.getAttribute("data-templstack") !== "ready") await pause();
const cpf = document.querySelector(".cpf");
const phone = document.querySelector(".phone");
const seen = [];
for (const text of typed) {
  type(cpf, text);
  type(phone, text);
  await pause();
  seen.push([cpf.value, phone.value]);
}
document.body.setAttribute("data-e2e", JSON.stringify(seen));
</script>`

// masked is what the fields show after each text of the typist.
var masked = [][2]string{
	{"1", "(1"},
	{"123", "(12) 3"},
	{"123.4", "(12) 34"},
	{"123.456.789-09", "(12) 34567-8909"},
	{"123.456.789-09", "(12) 34567-8909"},
	{"123", "(12) 3"},
}

var seenAttr = regexp.MustCompile(`data-e2e="([^"]*)"`)

// TestTypedMasks types digits into both pages in headless Chrome: the
// handlers of two page packages mask them with the translated functions of
// internal/masks, alike.
func TestTypedMasks(t *testing.T) {
	app := Handler()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/signup" && r.URL.Path != "/profile" {
			app.ServeHTTP(w, r)
			return
		}
		answer := httptest.NewRecorder()
		app.ServeHTTP(answer, r)
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write([]byte(strings.Replace(answer.Body.String(), "</body>", typist+"</body>", 1)))
	}))
	defer server.Close()
	for _, path := range []string{"/signup", "/profile"} {
		m := seenAttr.FindStringSubmatch(dumpDOM(t, server.URL+path))
		if m == nil {
			t.Fatalf("%s: the typist wrote nothing", path)
		}
		var seen [][2]string
		if err := json.Unmarshal([]byte(html.UnescapeString(m[1])), &seen); err != nil {
			t.Fatal(err)
		}
		if len(seen) != len(masked) {
			t.Fatalf("%s: the typist saw %d texts of %d", path, len(seen), len(masked))
		}
		for i, want := range masked {
			if seen[i] != want {
				t.Errorf("%s, text %d: the fields show %q, want %q", path, i, seen[i], want)
			}
		}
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
		"--virtual-time-budget=60000", "--dump-dom", url)
	var stderr bytes.Buffer
	command.Stderr = &stderr
	dom, err := command.Output()
	if err != nil {
		t.Fatalf("chrome: %v\n%s", err, stderr.String())
	}
	return string(dom)
}

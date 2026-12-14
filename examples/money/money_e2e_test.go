//go:build e2e

package main

import (
	"bytes"
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"html"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"
)

// typist plays the visitor: for each order it types the price and the
// quantity into the fields, reads the total and the cents the browser
// computed, asks the server and waits for its answer, and writes all it
// saw into the body's data-e2e attribute, which Chrome prints with the
// document.
const typist = `<script type="module">
const orders = JSON.parse(document.getElementById("e2eOrders").textContent);
const pause = () => {
  const { promise, resolve } = Promise.withResolvers();
  setTimeout(resolve, 20);
  return promise;
};
const text = (selector) => document.querySelector(selector).textContent;
const type = (selector, value) => {
  const input = document.querySelector(selector);
  input.value = value;
  input.dispatchEvent(new Event("input", { bubbles: true }));
};
while (document.documentElement.getAttribute("data-templstack") !== "ready") await pause();
const seen = [];
for (const [i, order] of orders.entries()) {
  type(".price", order.price);
  type(".qty", order.qty);
  await pause();
  const total = text(".total");
  const cents = text(".cents");
  document.querySelector(".confirm").click();
  // The counter tells this answer from the last, which may read the same.
  for (let tries = 0; tries < 100 && text(".answers") !== String(i + 1); tries++) await pause();
  seen.push({ total, cents, answer: text(".answer") });
}
document.body.setAttribute("data-e2e", JSON.stringify(seen));
</script>`

// seenAttr is what the typist wrote.
var seenAttr = regexp.MustCompile(`data-e2e="([^"]*)"`)

// TestTypedOrders types every order of the table into the page in headless
// Chrome. The browser's total and cents, computed by the translated package
// functions after each edit, and the server's answer from the same Go
// functions, are the table's.
func TestTypedOrders(t *testing.T) {
	type typed struct {
		Price string `json:"price"`
		Qty   string `json:"qty"`
	}
	var list []typed
	for _, o := range orders {
		list = append(list, typed{o.price, o.qty})
	}
	// Escaped for HTML, the data cannot end the script element it goes in.
	data, err := json.Marshal(list, jsontext.EscapeForHTML(true))
	if err != nil {
		t.Fatal(err)
	}
	page := Handler()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			page.ServeHTTP(w, r)
			return
		}
		answer := httptest.NewRecorder()
		page.ServeHTTP(answer, r)
		driver := `<script type="application/json" id="e2eOrders">` + string(data) + `</script>` + typist + `</body>`
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write([]byte(strings.Replace(answer.Body.String(), "</body>", driver, 1)))
	}))
	defer server.Close()
	m := seenAttr.FindStringSubmatch(dumpDOM(t, server.URL+"/"))
	if m == nil {
		t.Fatal("the typist wrote nothing")
	}
	var seen []struct {
		Total  string `json:"total"`
		Cents  string `json:"cents"`
		Answer string `json:"answer"`
	}
	if err := json.Unmarshal([]byte(html.UnescapeString(m[1])), &seen); err != nil {
		t.Fatal(err)
	}
	if len(seen) != len(orders) {
		t.Fatalf("the typist saw %d orders of %d", len(seen), len(orders))
	}
	for i, o := range orders {
		if s := seen[i]; s.Total != o.total || s.Cents != strconv.Itoa(o.cents) || s.Answer != o.total {
			t.Errorf("%q × %q: browser %q, %s cents, server %q; want %q, %d cents", o.price, o.qty, s.Total, s.Cents, s.Answer, o.total, o.cents)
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

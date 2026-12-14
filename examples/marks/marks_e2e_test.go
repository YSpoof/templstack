//go:build e2e

package main

import (
	"bytes"
	"context"
	"net/http/httptest"
	"os"
	"os/exec"
	"regexp"
	"testing"
	"time"
)

// TestCurrentPageMark loads each page in headless Chrome and reads the
// document once it settled: the runtime marked the links to the page on
// screen, exactly, and the section link on every page below it. No test
// script runs in the page; Chrome prints the document as it is.
func TestCurrentPageMark(t *testing.T) {
	server := httptest.NewServer(Handler())
	defer server.Close()
	for _, c := range []struct {
		path   string
		marked map[string]bool // link text -> aria-current="page"
	}{
		{"/", map[string]bool{"Home": true, "A slow page": false, "A section": false}},
		{"/section", map[string]bool{"Home": false, "A slow page": false, "A section": true}},
		{"/section/inner", map[string]bool{"Home": false, "A slow page": false, "A section": true}},
	} {
		dom := dumpDOM(t, server.URL+c.path)
		for text, want := range c.marked {
			link := regexp.MustCompile(`<a [^>]*aria-current="page"[^>]*>` + text + `</a>`)
			if got := link.MatchString(dom); got != want {
				t.Errorf("%s: the link %q is marked: %v, want %v:\n%s", c.path, text, got, want, dom)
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
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	command := exec.CommandContext(ctx, browser,
		"--headless=new", "--disable-gpu", "--no-first-run", "--disable-extensions", "--mute-audio",
		"--disable-dev-shm-usage", "--no-sandbox", "--user-data-dir="+profile,
		"--virtual-time-budget=5000", "--dump-dom", url)
	var stderr bytes.Buffer
	command.Stderr = &stderr
	dom, err := command.Output()
	if err != nil {
		t.Fatalf("chrome: %v\n%s", err, stderr.String())
	}
	return string(dom)
}

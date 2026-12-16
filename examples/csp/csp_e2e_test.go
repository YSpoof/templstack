//go:build e2e

package main

import (
	"bytes"
	"context"
	"net/http/httptest"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
)

// TestRunsUnderThePolicy loads the page in headless Chrome, which enforces the
// policy, and reads the document once it settled: the runtime started (the
// script with the nonce ran, and the modules it imports under 'strict-dynamic')
// and the deferred shard arrived (fetch under connect-src 'self', its HTML
// through the runtime's Trusted Types policy). No test script runs in the
// page; Chrome prints the document as it is.
func TestRunsUnderThePolicy(t *testing.T) {
	server := httptest.NewServer(app())
	defer server.Close()
	dom := dumpDOM(t, server.URL+"/")
	for _, want := range []string{`data-templstack="ready"`, `<span class="loaded">Loaded by a script the policy trusts.</span>`} {
		if !strings.Contains(dom, want) {
			t.Errorf("the document lacks %s:\n%s", want, dom)
		}
	}
	if strings.Contains(dom, `class="loading"`) {
		t.Errorf("the fallback is still there:\n%s", dom)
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

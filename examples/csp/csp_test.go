package main

import (
	"net/http"
	"regexp"
	"strings"
	"testing"

	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/ui/uitest"
)

var (
	headerNonce = regexp.MustCompile(`'nonce-([A-Za-z0-9]+)'`)
	scriptNonce = regexp.MustCompile(render.RuntimeScriptPattern + ` nonce="([A-Za-z0-9]+)"`)
)

// TestNonce: the policy names a nonce, and the page's script element carries
// the same one. Another request gets another nonce.
func TestNonce(t *testing.T) {
	c := uitest.New(t, app())
	var seen []string
	for range 2 {
		response := c.Get("/")
		page := response.Body
		policy := response.Header.Get("Content-Security-Policy")
		inHeader, inScript := headerNonce.FindStringSubmatch(policy), scriptNonce.FindStringSubmatch(page)
		if response.Status != http.StatusOK || inHeader == nil || inScript == nil || inHeader[1] != inScript[1] {
			t.Fatalf("policy %q, script %v in:\n%s", policy, inScript, page)
		}
		// The runtime's and recover.js's, both with the nonce.
		if strings.Count(page, "<script") != 2 || !strings.Contains(page, `/recover.js" defer nonce="`+inHeader[1]+`"`) {
			t.Errorf("the page holds other scripts than the framework's two:\n%s", page)
		}
		seen = append(seen, inHeader[1])
	}
	if seen[0] == seen[1] || len(seen[0]) < 20 {
		t.Errorf("nonces %q: want a new, unguessable one for each request", seen)
	}
}

// TestPolicy: what the policy allows, and what it does not.
func TestPolicy(t *testing.T) {
	policy := uitest.New(t, app()).Get("/").Header.Get("Content-Security-Policy")
	for _, want := range []string{"default-src 'none'", "script-src 'nonce-", "'strict-dynamic'", "connect-src 'self'", "frame-ancestors 'none'", "require-trusted-types-for 'script'", "trusted-types templstack"} {
		if !strings.Contains(policy, want) {
			t.Errorf("the policy lacks %s: %s", want, policy)
		}
	}
	if strings.Contains(policy, "unsafe") {
		t.Errorf("the policy allows what a nonce is there to forbid: %s", policy)
	}
}

// TestEveryAnswerHasThePolicy: the wrapper covers the shard's request, the
// browser files and a path that names no page, not only the page.
func TestEveryAnswerHasThePolicy(t *testing.T) {
	c := uitest.New(t, app())
	for _, a := range []struct {
		what   string
		answer *uitest.Answer
		status int
	}{
		{"POST the greeting shard", c.Refresh(c.Get("/").Shard(greeting, 1)), http.StatusOK},
		{"GET /_templstack/runtime.js", c.Get("/_templstack/runtime.js"), http.StatusOK},
		{"GET /nowhere", c.Get("/nowhere"), http.StatusNotFound},
	} {
		if a.answer.Status != a.status || a.answer.Header.Get("Content-Security-Policy") == "" {
			t.Errorf("%s: %d, policy %q", a.what, a.answer.Status, a.answer.Header.Get("Content-Security-Policy"))
		}
	}
}

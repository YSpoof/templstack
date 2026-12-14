package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/yspoof/templstack/ui/uitest"
)

// TestGreet calls the procedure as the browser does and reads its result.
func TestGreet(t *testing.T) {
	c := uitest.New(t, Handler())
	for name, want := range map[string]string{
		"Ada":                   "Hello, Ada, from the server.",
		"  ":                    "Write a name first.",
		strings.Repeat("a", 41): "That name is too long.",
	} {
		answer := c.Call(greet, name)
		if got := uitest.Value[string](answer); answer.Status != http.StatusOK || got != want {
			t.Errorf("%q: %d %s, want 200 %s", name, answer.Status, got, want)
		}
	}
}

// TestRefused shows what the framework checks before greet runs. Both
// requests are forged, so they go through Do.
func TestRefused(t *testing.T) {
	c := uitest.New(t, Handler())
	if answer := forged(c, `["Ada"]`, false); answer.Status != http.StatusForbidden {
		t.Errorf("without X-Templstack-Request: status %d, want 403", answer.Status)
	}
	if answer := forged(c, `[42]`, true); answer.Status != http.StatusBadRequest {
		t.Errorf("a number for a string: status %d, want 400", answer.Status)
	}
}

// forged posts body to the procedure greet as no call site can: a number
// for a string, or without the header that marks a call of the runtime.
func forged(c *uitest.Client, body string, fromRuntime bool) *uitest.Answer {
	request := httptest.NewRequest(http.MethodPost, "/_templstack/call/procedures.greet", strings.NewReader(body))
	request.Header.Set("Content-Type", "application/json")
	if fromRuntime {
		request.Header.Set("X-Templstack-Request", "1")
	}
	return c.Do(request)
}

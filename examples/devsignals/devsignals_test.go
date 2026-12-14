package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"strings"
	"testing"

	"github.com/yspoof/templstack/ui/uitest"
)

// TestModes runs TestPage twice in a process of its own: development mode
// is read from TEMPLSTACK_DEV=1 once, when the program starts, so a test
// cannot switch it, but it can start the test binary again with the variable.
func TestModes(t *testing.T) {
	for _, value := range []string{"1", "0"} {
		command := exec.Command(os.Args[0], "-test.run=^TestPage$", "-test.v", "-test.count=1")
		command.Env = append(os.Environ(), "TEMPLSTACK_DEV="+value)
		out, err := command.CombinedOutput()
		if err != nil || !strings.Contains(string(out), "--- PASS: TestPage") {
			t.Errorf("TEMPLSTACK_DEV=%s: %v\n%s", value, err, out)
		}
	}
}

// TestPage checks the page in the mode this process runs in. In development
// the page holds the list, which the browser fills, and tells the runtime it
// is in development; otherwise no trace of either is there.
func TestPage(t *testing.T) {
	development := os.Getenv("TEMPLSTACK_DEV") == "1"
	answer := uitest.New(t, Handler()).Get("/")
	if answer.Status != http.StatusOK {
		t.Fatalf("GET /: status %d", answer.Status)
	}
	page := answer.Body
	hasList := strings.Contains(page, `<pre class="templstack-debug" data-ts-debug="`) && strings.Contains(page, ` signals"></pre>`)
	hasMarker := strings.Contains(page, "data-templstack-dev=")
	if hasList != development || hasMarker != development {
		t.Errorf("development %v: list %v, runtime marker %v in\n%s", development, hasList, hasMarker, page)
	}
	if !development && strings.Contains(page, "debug") {
		t.Errorf("without development the page mentions debug:\n%s", page)
	}
	// The page itself is the same in both modes.
	if !strings.Contains(page, "Hello, ") {
		t.Errorf("the page lacks its content:\n%s", page)
	}
}

// TestNoStreamWithoutDevelopment checks that the development stream, which
// the list shares the mode with, is not served in production.
func TestNoStreamWithoutDevelopment(t *testing.T) {
	if os.Getenv("TEMPLSTACK_DEV") == "1" {
		t.Skip("the stream exists in development")
	}
	c := uitest.New(t, Handler())
	answer := c.Do(httptest.NewRequest(http.MethodGet, "/_templstack/dev/events", nil))
	if answer.Status != http.StatusNotFound {
		t.Errorf("GET /_templstack/dev/events: status %d, want 404", answer.Status)
	}
}

package main

import (
	"net/http"
	"regexp"
	"strings"
	"testing"

	"github.com/yspoof/templstack/ui/uitest"
)

// TestCopy checks the page the server renders: the command, the button
// that copies it, with its click handler, and the refusal's text hidden.
func TestCopy(t *testing.T) {
	answer := uitest.New(t, Handler()).Get("/")
	if answer.Status != http.StatusOK {
		t.Fatalf("GET /: status %d", answer.Status)
	}
	page := answer.Body
	if !strings.Contains(page, "<code>go run ./cmd/templstack dev</code>") {
		t.Errorf("no command in the page:\n%s", page)
	}
	if !regexp.MustCompile(`class="copy"[^>]* data-ts-[^=]+="\S+ e click `).MatchString(page) {
		t.Errorf("the button has no click handler:\n%s", page)
	}
	if !regexp.MustCompile(`class="failed" hidden`).MatchString(page) {
		t.Errorf("the refusal is not hidden:\n%s", page)
	}
}

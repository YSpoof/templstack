package main

import (
	"net/http"
	"strings"
	"testing"

	"github.com/yspoof/templstack/ui/uitest"
)

// TestCounter renders the page and checks the state it starts from; the
// browser takes over from these values.
func TestCounter(t *testing.T) {
	answer := uitest.New(t, Handler()).Get("/")
	if answer.Status != http.StatusOK {
		t.Fatalf("GET /: status %d", answer.Status)
	}
	page := answer.Clean()
	for _, want := range []string{
		`<p class="count">0</p>`,
		`Twice that is 0, an even number.`,
		`<input type="number" class="step" value="1">`,
		`<button class="reset" disabled>`,
	} {
		if !strings.Contains(page, want) {
			t.Errorf("the page lacks %s:\n%s", want, page)
		}
	}
}

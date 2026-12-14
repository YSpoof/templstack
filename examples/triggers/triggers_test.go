package main

import (
	"html"
	"net/http"
	"regexp"
	"strings"
	"testing"

	"github.com/yspoof/templstack/ui/uitest"
)

// TestMarkers checks what each element carries on the wire: the trigger
// ("t"), its kind and its options. The runtime starts it when it binds the
// page, so the server writes no result.
func TestMarkers(t *testing.T) {
	answer := uitest.New(t, Handler()).Get("/")
	if answer.Status != http.StatusOK {
		t.Fatalf("GET /: status %d", answer.Status)
	}
	// Character references resolved, so a marker reads as the runtime reads it.
	page := html.UnescapeString(answer.Body)
	for class, want := range map[string]string{
		"clock":    "t interval/every:1000",
		"box":      "t size",
		"sentinel": "t visible/once",
		"name":     "t mount",
	} {
		pattern := regexp.MustCompile(`class="` + class + `"[^>]* data-ts-[^=]+="\S+ (t \S+) `)
		match := pattern.FindStringSubmatch(page)
		if match == nil || match[1] != want {
			t.Errorf("class %s: marker %q, want %q", class, match, want)
		}
	}
}

// comments are the framework's markers between the text.
var comments = regexp.MustCompile(`<!--.*?-->`)

// TestStartingState checks the page before any trigger ran: the server
// cannot know the time on the page, the box's size or what is in view.
func TestStartingState(t *testing.T) {
	answer := uitest.New(t, Handler()).Get("/")
	if answer.Status != http.StatusOK {
		t.Fatalf("GET /: status %d", answer.Status)
	}
	page := comments.ReplaceAllString(answer.Body, "")
	for _, want := range []string{
		`<span class="ticks">0</span>`,
		`<span class="size">0 × 0</span>`,
		`<span class="seen">0</span>`,
	} {
		if !strings.Contains(page, want) {
			t.Errorf("the page lacks %s:\n%s", want, page)
		}
	}
}

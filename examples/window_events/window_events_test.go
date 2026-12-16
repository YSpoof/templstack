package main

import (
	"net/http"
	"regexp"
	"strings"
	"testing"

	"github.com/yspoof/templstack/ui/uitest"
)

// TestStart renders the page and checks the state it starts from: no key
// yet, online (the server cannot know otherwise), and no change of the tab.
func TestStart(t *testing.T) {
	home := uitest.New(t, Handler()).Get("/")
	if home.Status != http.StatusOK {
		t.Fatalf("GET /: status %d", home.Status)
	}
	page := home.Clean()
	for _, want := range []string{
		`<kbd class="lastKey">none yet</kbd>`,
		`<strong class="network">online</strong>`,
		`<span class="changes">0</span> times`,
	} {
		if !strings.Contains(page, want) {
			t.Errorf("the page lacks %s:\n%s", want, page)
		}
	}
}

// opening is the section's start tag, which holds the markers of the
// handlers, and binding finds one: the target it listens on (w, the window,
// d, the document, e, the element itself) and the event's name.
var (
	opening = regexp.MustCompile(`<section[^>]*>`)
	binding = regexp.MustCompile(`data-ts-[^=\s]+="\S+ ([wde]) ([a-z]+) `)
)

// TestTargets: the section carries one marker per handler, three on the
// window and one on the document, and none on the section itself.
func TestTargets(t *testing.T) {
	home := uitest.New(t, Handler()).Get("/")
	if home.Status != http.StatusOK {
		t.Fatalf("GET /: status %d", home.Status)
	}
	var bound []string
	for _, m := range binding.FindAllStringSubmatch(opening.FindString(home.Body), -1) {
		bound = append(bound, m[1]+" "+m[2])
	}
	if got, want := strings.Join(bound, ", "), "w keydown, w offline, w online, d visibilitychange"; got != want {
		t.Errorf("handlers of the section: %s, want %s", got, want)
	}
}

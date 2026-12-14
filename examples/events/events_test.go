package main

import (
	"net/http"
	"regexp"
	"strings"
	"testing"

	"github.com/yspoof/templstack/ui/uitest"
)

// TestStart renders the page and checks the state it starts from; the
// handlers never run on the server.
func TestStart(t *testing.T) {
	answer := uitest.New(t, Handler()).Get("/")
	if answer.Status != http.StatusOK {
		t.Fatalf("GET /: status %d", answer.Status)
	}
	page := answer.Clean()
	for _, want := range []string{
		`<span class="clicks">0</span> clicks`,
		`<q class="typed"></q>`,
		`<kbd class="key">none</kbd>`,
		`<input type="checkbox" class="check"> Check me</label>`,
		`<b class="checked">not checked</b>`,
		`<span class="added">0</span> item-added events`,
	} {
		if !strings.Contains(page, want) {
			t.Errorf("the page lacks %s:\n%s", want, page)
		}
	}
}

// handler finds the marker of a handler on an element: the kind of the
// marker (e, an event of the element) and the event's name.
var handler = regexp.MustCompile(` data-ts-[^=\s]+="\S+ e (\S+) `)

// TestHandlers checks what the page writes for the browser: one marker per
// handler, each naming its event. The custom event is bound as written.
func TestHandlers(t *testing.T) {
	answer := uitest.New(t, Handler()).Get("/")
	if answer.Status != http.StatusOK {
		t.Fatalf("GET /: status %d", answer.Status)
	}
	var events []string
	for _, m := range handler.FindAllStringSubmatch(answer.Body, -1) {
		events = append(events, m[1])
	}
	if got, want := strings.Join(events, " "), "click input keydown change item-added"; got != want {
		t.Errorf("handlers of the page: %q, want %q", got, want)
	}
}

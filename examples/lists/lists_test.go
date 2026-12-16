package main

import (
	"net/http"
	"regexp"
	"strings"
	"testing"

	"github.com/yspoof/templstack/ui/uitest"
)

// TestStart renders the page and checks the list it starts from: the count
// and a row per item of the slice of structs.
func TestStart(t *testing.T) {
	answer := uitest.New(t, Handler()).Get("/")
	if answer.Status != http.StatusOK {
		t.Fatalf("GET /: status %d", answer.Status)
	}
	page := answer.Clean()
	for _, want := range []string{
		`<span class="count">2</span> todos`,
		`<ul class="todos"><li class="done">write</li><li>test</li></ul>`,
		`<button class="removeFirst">`,
		`<button class="toggleFirst">`,
	} {
		if !strings.Contains(page, want) {
			t.Errorf("the page lacks %s:\n%s", want, page)
		}
	}
}

// handler finds the marker of a handler on an element: the kind of the
// marker (e, an event of the element) and the event's name.
var handler = regexp.MustCompile(` data-ts-[^=\s]+="\S+ e (\S+) `)

// TestHandlers: the three buttons carry a handler that the browser runs; none
// of them runs on the server.
func TestHandlers(t *testing.T) {
	answer := uitest.New(t, Handler()).Get("/")
	if answer.Status != http.StatusOK {
		t.Fatalf("GET /: status %d", answer.Status)
	}
	if n := len(handler.FindAllString(answer.Body, -1)); n != 3 {
		t.Errorf("%d handlers, want 3", n)
	}
}

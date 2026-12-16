package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/yspoof/templstack/ui/uitest"
)

// TestGuard checks that the note's form carries the guard's marker with
// its message, rendered once on the server, and that the other page has
// none.
func TestGuard(t *testing.T) {
	c := uitest.New(t, Handler())
	answer := c.Get("/")
	status, page := answer.Status, answer.Body
	for _, want := range []string{
		`<form class="note" data-ts-`,
		` g leave [`,
		`&#34;Discard your unsaved note?&#34;]"`,
		`<span class="state">`,
	} {
		if status != http.StatusOK || !strings.Contains(page, want) {
			t.Errorf("GET /: status %d, lacks %s:\n%s", status, want, page)
		}
	}
	answer = c.Get("/other")
	status, page = answer.Status, answer.Body
	if status != http.StatusOK || strings.Contains(page, " g leave ") {
		t.Errorf("GET /other: status %d, guarded or missing:\n%s", status, page)
	}
}

// TestPages: both pages are followed in place, so leaving the note for the
// other page is a navigation the guard asks about.
func TestPages(t *testing.T) {
	list := uitest.New(t, Handler()).Do(httptest.NewRequest(http.MethodGet, "/_templstack/pages.js", nil)).Body
	if !strings.Contains(list, `"/"`) || !strings.Contains(list, `"/other"`) {
		t.Errorf("pages.js does not list both pages: %s", list)
	}
}

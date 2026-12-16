package main

import (
	"html"
	"net/http"
	"strings"
	"testing"

	"github.com/yspoof/templstack/ui/uitest"
)

// TestDraft checks that the page renders the server's value, an empty
// draft, and that the draft's entries carry the binding of a snapshot,
// which the browser stores with the history entry.
func TestDraft(t *testing.T) {
	c := uitest.New(t, Handler())
	home := c.Get("/")
	page := html.UnescapeString(home.Body)
	for _, want := range []string{`<textarea class="draft" placeholder="Write a comment"`, `["0:0","t","",["s","draft"]]`} {
		if home.Status != http.StatusOK || !strings.Contains(page, want) {
			t.Errorf("GET /: status %d, lacks %s:\n%s", home.Status, want, page)
		}
	}
	if list := c.Get("/_templstack/pages.js").Body; !strings.Contains(list, `"/"`) || !strings.Contains(list, `"/other"`) {
		t.Errorf("pages.js does not list both pages: %s", list)
	}
}

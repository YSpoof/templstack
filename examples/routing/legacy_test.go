package main

import (
	"net/http"
	"strings"
	"testing"

	"github.com/yspoof/templstack/ui/uitest"
)

// TestLegacy sends a request to the tree when it serves the path, for a
// book that does not exist as well, and to the old interface otherwise.
func TestLegacy(t *testing.T) {
	client := uitest.New(t, app(http.HandlerFunc(oldInterface)))
	for _, c := range []struct {
		path, want string
	}{
		{"/books", "<h1>Books</h1>"},
		{"/books/7", "Not found"},
		{"/_templstack/pages.js", "/books"},
		{"/reports/2024", "the old interface answers /reports/2024"},
		{"/nowhere", "the old interface answers /nowhere"},
	} {
		if answer := client.Get(c.path); !strings.Contains(answer.Body, c.want) {
			t.Errorf("GET %s: %d\n%s\nwant %s", c.path, answer.Status, answer.Body, c.want)
		}
	}
}

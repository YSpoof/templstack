package main

import (
	"strings"
	"testing"

	"github.com/yspoof/templstack/ui/uitest"
)

// TestRoutes requests each kind of path: a page, a page with a parameter,
// a parameter that names no book, one that is not an integer, and a path
// with no page. Every answer is inside the layout.
func TestRoutes(t *testing.T) {
	client := uitest.New(t, Handler())
	for _, c := range []struct {
		path   string
		status int
		want   string
	}{
		{"/", 200, "<h1>Home</h1>"},
		{"/books", 200, `<a href="/books/2">Middlemarch</a>`},
		{"/books/2", 200, `<h1 class="title">Middlemarch</h1>`},
		{"/books/7", 404, `<h1 class="notFound">Not found</h1>`},
		{"/books/two", 404, `<p>Nothing lives at this address.</p>`},
		{"/nowhere", 404, `<p>Nothing lives at this address.</p>`},
	} {
		answer := client.Get(c.path)
		if answer.Status != c.status || !strings.Contains(answer.Body, c.want) || !strings.Contains(answer.Body, "<nav>") {
			t.Errorf("GET %s: status %d, want %d with %s and the layout:\n%s", c.path, answer.Status, c.status, c.want, answer.Body)
		}
	}
}

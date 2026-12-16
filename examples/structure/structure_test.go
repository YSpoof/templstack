package main

import (
	"net/http"
	"strings"
	"testing"

	"github.com/yspoof/templstack/ui/uitest"
)

// TestStart renders the page as the server does: every block is there with
// its first values, and Clean leaves templ's markup, the block comments
// stripped.
func TestStart(t *testing.T) {
	answer := uitest.New(t, Handler()).Get("/")
	if answer.Status != http.StatusOK {
		t.Fatalf("GET /: status %d", answer.Status)
	}
	// The page's nine and the layout's Trail.
	if n := strings.Count(answer.Body, "<!--ts% "); n != 10 {
		t.Errorf("%d blocks, want 10", n)
	}
	page := answer.Clean()
	for _, want := range []string{
		`<li>apple <input class="note" aria-label="Note"> <button type="button">pick</button></li>`,
		`<p id="saved">Saved 0 times</p></section>`,
		`<ul id="favs"></ul>`,
		`<li id="row-b">b: <span class="n">0</span> <button type="button">+1</button></li>`,
		`<p id="size">Size 1</p>`,
	} {
		if !strings.Contains(page, want) {
			t.Errorf("the page lacks %s:\n%s", want, page)
		}
	}
	if strings.Contains(page, "ts%") || strings.Contains(page, "Made in the browser") {
		t.Errorf("Clean left a block comment, or the closed panel's content:\n%s", page)
	}
}

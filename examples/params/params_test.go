package main

import (
	"strings"
	"testing"

	"github.com/yspoof/templstack/ui/uitest"
)

// TestParameters requests each kind of parameter with a value it takes and
// with values it does not: a value that does not parse names no page, and
// the error page answers 404. Every answer is inside the layout.
func TestParameters(t *testing.T) {
	client := uitest.New(t, Handler())
	for _, c := range []struct {
		path   string
		status int
		want   string
	}{
		// string: the value arrives decoded.
		{"/tags/go", 200, `<h1 class="tag">go</h1>`},
		{"/tags/a%20b", 200, `<h1 class="tag">a b</h1>`},
		{"/tags/a%2Fb", 404, `<h1 class="missing">`},
		{"/tags/%2E%2E", 404, `<h1 class="missing">`},
		{"/tags", 404, `<h1 class="missing">`},
		// typed: the type's UnmarshalText decides.
		{"/colors/e8590c", 200, `<h1 class="color">#e8590c</h1>`},
		{"/colors/E8590C", 404, `<h1 class="missing">`},
		{"/colors/e859", 404, `<h1 class="missing">`},
		// rest: one element for each segment, none for /files.
		{"/files", 200, `<ol class="segments"></ol><p class="count">0 segments</p>`},
		{"/files/guides/routing", 200, `<li>guides</li><li>routing</li></ol><p class="count">2 segments</p>`},
		{"/files/a/b%20c/d", 200, `<li>a</li><li>b c</li><li>d</li>`},
		{"/files/a%2Fb", 404, `<h1 class="missing">`},
		// optional: nil without the value, one value at most.
		{"/docs", 200, `<h1 class="docs">Hello</h1><p>Language: <code>en</code></p>`},
		{"/docs/en", 200, `<h1 class="docs">Hello</h1>`},
		{"/docs/pt", 200, `<h1 class="docs">Olá</h1><p>Language: <code>pt</code></p>`},
		{"/docs/xx", 404, `<h1 class="missing">`},
		{"/docs/pt/more", 404, `<h1 class="missing">`},
		// directory: the directory's name is the parameter of every page below.
		{"/users/ada", 200, `<h1 class="profile">ada</h1><a href="/users/ada/likes">Likes of ada</a>`},
		{"/users/ada/likes", 200, `<h1 class="likes">Likes of ada</h1>`},
		{"/users/a%20b/likes", 200, `<h1 class="likes">Likes of a b</h1>`},
		{"/users", 404, `<p>No page answers this address.</p>`},
	} {
		answer := client.Get(c.path)
		if answer.Status != c.status || !strings.Contains(answer.Body, c.want) || !strings.Contains(answer.Body, "<nav>") {
			t.Errorf("GET %s: status %d, want %d with %s and the layout:\n%s", c.path, answer.Status, c.status, c.want, answer.Body)
		}
	}
	// /files/ is the other form of the page /files (docs/routing.md,
	// Trailing slash).
	if answer := client.Get("/files/"); answer.Status != 308 || answer.Redirect() != "/files" {
		t.Errorf("GET /files/: status %d to %q, want 308 to /files", answer.Status, answer.Redirect())
	}
}

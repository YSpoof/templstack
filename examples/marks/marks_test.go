package main

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/yspoof/templstack/ui/uitest"
)

// TestPagesWriteNoMarks: the marks are the browser's. The server writes the
// CSS that shows them in the head, and the attribute that sets the section
// link's mode, but in the body no data-templstack-pending and no
// aria-current: the HTML is the same for every visitor.
func TestPagesWriteNoMarks(t *testing.T) {
	c := uitest.New(t, Handler())
	for _, path := range []string{"/", "/section", "/section/inner", "/slow"} {
		answer := c.Get(path)
		status, page := answer.Status, answer.Body
		head, body, _ := strings.Cut(page, "<body>")
		if status != http.StatusOK {
			t.Errorf("GET %s: status %d", path, status)
		}
		for _, want := range []string{
			`html[data-templstack-pending]::before`,
			`a[data-templstack-pending]`,
			`nav a[aria-current="page"]`,
		} {
			if !strings.Contains(head, want) {
				t.Errorf("GET %s: the style lacks %s", path, want)
			}
		}
		for _, mark := range []string{"data-templstack-pending", "aria-current"} {
			if strings.Contains(body, mark) {
				t.Errorf("GET %s: the server wrote %s:\n%s", path, mark, body)
			}
		}
		if !strings.Contains(body, `<a href="/section" data-templstack-current="prefix">`) {
			t.Errorf("GET %s: the section link lacks its mode:\n%s", path, body)
		}
	}
}

// TestSlowPage: the page the loading marks are for takes slowRender to
// answer.
func TestSlowPage(t *testing.T) {
	c := uitest.New(t, Handler())
	start := time.Now()
	answer := c.Get("/slow")
	status, page := answer.Status, answer.Body
	if took := time.Since(start); status != http.StatusOK || took < slowRender || !strings.Contains(page, `<h1 class="slow">`) {
		t.Errorf("GET /slow: status %d after %v, want 200 after %v with the page:\n%s", status, took, slowRender, page)
	}
}

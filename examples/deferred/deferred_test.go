package main

import (
	"net/http"
	"strings"
	"testing"

	"github.com/yspoof/templstack/ui/uitest"
)

// TestPageHoldsTheFallback checks that the page does not wait for the
// report: it carries the fallback, and the report's rows are not there.
func TestPageHoldsTheFallback(t *testing.T) {
	page := uitest.New(t, Handler()).Get("/")
	if page.Status != http.StatusOK || !strings.Contains(page.Body, `<p class="loading">`) || strings.Contains(page.Body, "January") {
		t.Errorf("GET /: status %d, want 200 with the fallback and no report:\n%s", page.Status, page.Body)
	}
}

// TestReport asks for the shard as the browser does once the page is
// bound: instance 1, no arguments, no signals.
func TestReport(t *testing.T) {
	c := uitest.New(t, Handler())
	content := c.Refresh(c.Get("/").Shard(report, 1))
	if content.Status != http.StatusOK || !strings.Contains(content.Body, "<td>January</td><td>120</td>") {
		t.Errorf("the shard's request: status %d, want 200 with the report:\n%s", content.Status, content.Body)
	}
}

package main

import (
	"net/http"
	"strings"
	"testing"

	"github.com/yspoof/templstack/ui/uitest"
)

// TestPagesOptIn checks that both pages opt in on html, the results shard
// sits in the element that opts in, and the style animates each type. The
// attribute and the marker are the point, so they are read from Body.
func TestPagesOptIn(t *testing.T) {
	c := uitest.New(t, Handler())
	for path, wants := range map[string][]string{
		"/":      {`<html lang="en" data-templstack-transition>`, "<section data-templstack-transition><!--ts# ", `<ul class="results">`, ":active-view-transition-type(shard)", ":active-view-transition-type(same)"},
		"/about": {`<html lang="en" data-templstack-transition>`, "<h1>About</h1>", ":active-view-transition-type(back)", ":active-view-transition-type(same)"},
	} {
		page := c.Get(path)
		for _, want := range wants {
			if page.Status != http.StatusOK || !strings.Contains(page.Body, want) {
				t.Errorf("GET %s: status %d, the page lacks %s:\n%s", path, page.Status, want, page.Body)
			}
		}
	}
}

// TestResults asks for the shard as the browser does after a change of
// the query.
func TestResults(t *testing.T) {
	c := uitest.New(t, Handler())
	content := c.Refresh(c.Get("/").Shard(results, 1), "gop")
	if content.Status != http.StatusOK || !strings.Contains(content.Body, "<li>gopher</li>") || strings.Contains(content.Body, "router") {
		t.Errorf("status %d, want 200 with gopher only:\n%s", content.Status, content.Body)
	}
}

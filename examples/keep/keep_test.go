package main

import (
	"net/http"
	"regexp"
	"strings"
	"testing"

	"github.com/yspoof/templstack/ui/uitest"
)

// The marks Keep() and Keep("class") write: the render's token (26
// characters of base32), then the names of the list form. The browser keeps
// an element only with the token of the render it came with.
var (
	notes = regexp.MustCompile(`<div id="notes" data-templstack-keep="([A-Z2-7]{26})">`)
	badge = regexp.MustCompile(`<p id="badge" class="badge" data-templstack-keep="([A-Z2-7]{26}) class">`)
	token = regexp.MustCompile(`data-templstack-token="([A-Z2-7]{26})"`)
)

// TestPageMarksTheKeptElements checks the marks the browser reads: the
// notes kept whole, the badge's class kept, both with the page's token. The
// marks are the point, so they are read from Body.
func TestPageMarksTheKeptElements(t *testing.T) {
	answer := uitest.New(t, Handler()).Get("/")
	page := answer.Body
	own := token.FindStringSubmatch(page)
	if answer.Status != http.StatusOK || own == nil || !strings.Contains(page, `<!--ts# `) { // the panel is a shard
		t.Fatalf("GET /: status %d, no token or no shard:\n%s", answer.Status, page)
	}
	for _, mark := range []*regexp.Regexp{notes, badge} {
		if m := mark.FindStringSubmatch(page); m == nil || m[1] != own[1] {
			t.Errorf("GET /: no mark %s with the page's token:\n%s", mark, page)
		}
	}
}

// TestPanelRendersAgain asks for the panel as the browser does after the
// button: the answer carries the same marks, with a new count; the browser
// keeps its own notes and class.
func TestPanelRendersAgain(t *testing.T) {
	c := uitest.New(t, Handler())
	placed := c.Get("/").Shard(panel, 1)
	first := c.Refresh(placed).Body
	answer := c.Refresh(placed)
	second := answer.Body
	if answer.Status != http.StatusOK || first == second {
		t.Errorf("status %d; two renders gave the same answer:\n%s", answer.Status, second)
	}
	for _, mark := range []*regexp.Regexp{notes, badge} {
		if !mark.MatchString(second) {
			t.Errorf("the answer lacks the mark %s:\n%s", mark, second)
		}
	}
}

package main

import (
	"net/http"
	"regexp"
	"strings"
	"testing"

	"github.com/yspoof/templstack/ui/uitest"
)

// region matches the page region of a document: its start comment, what
// it holds, its end comment.
var region = regexp.MustCompile(`(?s)<!--ts& \w+ page-->(.*?)<!--/ts& \w+-->`)

// The default page renders the list of the page its URL names and the
// island's fallback; the plain page loads no script; the tool page's
// document holds the layout and an empty region, without reading its data.
func TestModesOnTheServer(t *testing.T) {
	c := uitest.New(t, Handler())
	home := c.Get("/?page=2")
	if home.Status != http.StatusOK || !strings.Contains(home.Body, `<li id="Item 4">Item 4</li>`) || !strings.Contains(home.Body, `<p id="loading">`) {
		t.Errorf("GET /?page=2: %d\n%s", home.Status, home.Body)
	}
	if !strings.Contains(home.Body, "<title>Home · Page modes</title>") {
		t.Errorf("GET /: no title\n%s", home.Body)
	}
	plain := c.Get("/plain?q=go")
	if plain.Status != http.StatusOK || strings.Contains(plain.Body, "<script") || !strings.Contains(plain.Clean(), `<p id="echo">go</p>`) {
		t.Errorf("GET /plain?q=go: %d\n%s", plain.Status, plain.Body)
	}
	before := tipReads.Load()
	tool := c.Get("/tool")
	m := region.FindStringSubmatch(tool.Body)
	if tool.Status != http.StatusOK || m == nil || m[1] != "" {
		t.Errorf("GET /tool: %d, region %q\n%s", tool.Status, m, tool.Body)
	}
	if n := tipReads.Load() - before; n != 0 {
		t.Errorf("the document load of /tool read its data %d times", n)
	}
}

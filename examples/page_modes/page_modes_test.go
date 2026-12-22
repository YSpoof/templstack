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

// filterValue matches the layout's search box and its value.
var filterValue = regexp.MustCompile(`<input id="filter"[^>]*value="([^"]*)"`)

// The layout's search box and the list page share ?q= through one handle:
// both show the address's value, the list holds the fruits with that
// text, and the csr=false page's box and echo show it too.
func TestSharedQueryOnTheServer(t *testing.T) {
	c := uitest.New(t, Handler())
	list := c.Get("/list?q=an")
	m := filterValue.FindStringSubmatch(list.Body)
	if list.Status != http.StatusOK || m == nil || m[1] != "an" {
		t.Errorf("GET /list?q=an: %d, box %q\n%s", list.Status, m, list.Body)
	}
	if got := regexp.MustCompile(`<li>(\w+)</li>`).FindAllStringSubmatch(list.Clean(), -1); len(got) != 2 || got[0][1] != "banana" || got[1][1] != "mango" {
		t.Errorf("GET /list?q=an: items %q", got)
	}
	plain := c.Get("/plain?q=go")
	if m := filterValue.FindStringSubmatch(plain.Body); m == nil || m[1] != "go" {
		t.Errorf("GET /plain?q=go: box %q", m)
	}
}

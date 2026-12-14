package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/yspoof/templstack/ui/uitest"
)

// TestSearch checks what the server renders for the form's addresses: the
// form, followed in place, asks for /?q=...; the pager's links keep the
// scroll position and the tabs replace the entry. The query decides the
// results, so a reload or a shared address shows the same page.
func TestSearch(t *testing.T) {
	client := uitest.New(t, Handler())
	for _, c := range []struct {
		path string
		want []string
	}{
		{"/", []string{
			`<nav class="tabs" data-templstack-replace>`,
			`<form class="search"><input type="search" name="q" value="" placeholder="A fruit">`,
			`<li>apple</li>`,
			`<nav class="pager" data-templstack-noscroll><a href="/?page=1&amp;q=">1</a>`,
		}},
		{"/?q=berry", []string{`value="berry"`, `<li>blackberry</li><li>blueberry</li>`}},
		{"/?q=r&page=2", []string{`<ul class="found"><li>jackfruit</li>`, `<a href="/?page=3&amp;q=r">3</a>`}},
		{"/?q=r&page=x", []string{`<ul class="found"><li>apricot</li>`}},
		{"/?q=zzz", []string{`<ul class="found"></ul>`}},
	} {
		answer := client.Get(c.path)
		status, page := answer.Status, answer.Body
		for _, want := range c.want {
			if status != http.StatusOK || !strings.Contains(page, want) {
				t.Errorf("GET %s: status %d, lacks %s:\n%s", c.path, status, want, page)
			}
		}
	}
}

// TestPages: both tabs are pages, followed in place; the form's action,
// the page itself, is one too.
func TestPages(t *testing.T) {
	list := uitest.New(t, Handler()).Do(httptest.NewRequest(http.MethodGet, "/_templstack/pages.js", nil)).Body
	if !strings.Contains(list, `"/"`) || !strings.Contains(list, `"/about"`) {
		t.Errorf("pages.js does not list both pages: %s", list)
	}
}

package main

import (
	"html"
	"net/http"
	"strings"
	"testing"

	"github.com/yspoof/templstack/ui/uitest"
)

// TestStateFromTheURL checks that the server renders the state the URL
// names, so a reload, a shared link and a client without JavaScript get it;
// a value not of its form gives the initial value, never an error.
func TestStateFromTheURL(t *testing.T) {
	client := uitest.New(t, Handler())
	for _, c := range []struct {
		path string
		want []string
	}{
		{"/", []string{`placeholder="A fruit" value=""`, `<li>apple</li>`, `<b>1</b><a href="/?page=2">2</a>`}},
		{"/?q=a&page=2", []string{`value="a"`, `<li>cranberry</li>`, `<a href="/?q=a">1</a><b>2</b>`}},
		{"/?q=berry", []string{`value="berry"`, `<li>blackberry</li>`}},
		{"/?page=x", []string{`<li>apple</li>`, `<b>1</b>`}},
		{"/?page=02", []string{`<b>1</b>`}},
		{"/?q=a&q=b", []string{`value=""`}},
	} {
		answer := client.Get(c.path)
		for _, want := range c.want {
			if answer.Status != http.StatusOK || !strings.Contains(answer.Body, want) {
				t.Errorf("GET %s: status %d, lacks %s:\n%s", c.path, answer.Status, want, answer.Body)
			}
		}
	}
}

// TestBinding: the page's signals carry their binding to the URL, the key
// and the initial value, inside the markers the browser reads.
func TestBinding(t *testing.T) {
	page := html.UnescapeString(uitest.New(t, Handler()).Get("/?q=a&page=2").Body)
	for _, want := range []string{`[0,"t","a",["q","q",""]]`, `[1,"i","2",["q","page","1"]]`} {
		if !strings.Contains(page, want) {
			t.Errorf("the page lacks %s:\n%s", want, page)
		}
	}
}

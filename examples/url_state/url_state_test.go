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
// and the initial value, inside the markers the browser reads; the flag's
// binding ends with "flag", and its value is the presence of add.
func TestBinding(t *testing.T) {
	client := uitest.New(t, Handler())
	for path, wants := range map[string][]string{
		"/?q=a&page=2": {`["0:0","t","a",["q","q",""]]`, `["0:1","i","2",["q","page","1"]]`, `["0:2","b",false,["q","add",false,"flag"]]`},
		"/?add=":       {`["0:2","b",true,["q","add",false,"flag"]]`},
		"/?add=no":     {`["0:2","b",true,["q","add",false,"flag"]]`},
	} {
		page := html.UnescapeString(client.Get(path).Body)
		for _, want := range wants {
			if !strings.Contains(page, want) {
				t.Errorf("%s lacks %s:\n%s", path, want, page)
			}
		}
	}
}

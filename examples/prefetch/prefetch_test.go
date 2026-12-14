package main

import (
	"net/http"
	"strings"
	"testing"

	"github.com/yspoof/templstack/ui/uitest"
)

// TestHome checks the attribute each link carries: the server writes the
// value and the browser acts on it. The plain link has none.
func TestHome(t *testing.T) {
	home := uitest.New(t, Handler()).Get("/")
	for _, want := range []string{
		`<a class="hover" href="/pages/hover" data-templstack-preload="hover">`,
		`<section data-templstack-preload="visible"><p><a class="visible" href="/pages/visible">`,
		`<a class="off" href="/pages/off" data-templstack-preload="off">`,
		`<a class="plain" href="/pages/plain">`,
	} {
		if home.Status != http.StatusOK || !strings.Contains(home.Body, want) {
			t.Errorf("GET /: status %d, lacks %s:\n%s", home.Status, want, home.Body)
		}
	}
}

// TestDestinations: every destination is a page, so the browser may fetch
// it ahead, and a fetch is a plain GET that changes nothing.
func TestDestinations(t *testing.T) {
	c := uitest.New(t, Handler())
	for _, name := range []string{"hover", "visible", "off", "plain"} {
		page := c.Get("/pages/" + name)
		if want := `<h1 class="page">` + name + `</h1>`; page.Status != http.StatusOK || !strings.Contains(page.Body, want) {
			t.Errorf("GET /pages/%s: status %d, lacks %s:\n%s", name, page.Status, want, page.Body)
		}
	}
	if list := c.Get("/_templstack/pages.js").Body; !strings.Contains(list, `"/pages/{}"`) {
		t.Errorf("pages.js does not list the destinations: %s", list)
	}
}

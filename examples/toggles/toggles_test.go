package main

import (
	"net/http"
	"regexp"
	"strings"
	"testing"

	"github.com/yspoof/templstack/ui/uitest"
)

// TestStart renders the page and checks the attributes it starts from: the
// class and the style of the highlighted text, the bar, whose width is the
// percentage and whose class "full" is left out below 100, and the details
// element, open because its signal starts true.
func TestStart(t *testing.T) {
	home := uitest.New(t, Handler()).Get("/")
	if home.Status != http.StatusOK {
		t.Fatalf("GET /: status %d", home.Status)
	}
	page := home.Clean()
	for _, want := range []string{
		`<input type="checkbox" class="highlight" checked>`,
		`<span class="toggled on" style="font-weight:bold;">toggled</span>`,
		`<span class="label">40%</span>`,
		`<div class="bar" style="height:1em;background:teal;width:40%;"></div>`,
		`<details class="more" open>`,
		`<p class="state">open: true</p>`,
	} {
		if !strings.Contains(page, want) {
			t.Errorf("the page lacks %s:\n%s", want, page)
		}
	}
}

// toggle finds the marker of a class (c) or of a style property (y) with the
// name it toggles: the browser adds or removes only that name.
var toggle = regexp.MustCompile(` data-ts-[^=\s]+="\S+ ([cy]) (\S+) `)

// TestToggles: each condition of a Class and each pair of a Style is a
// marker that names what it toggles.
func TestToggles(t *testing.T) {
	home := uitest.New(t, Handler()).Get("/")
	if home.Status != http.StatusOK {
		t.Fatalf("GET /: status %d", home.Status)
	}
	var toggles []string
	for _, m := range toggle.FindAllStringSubmatch(home.Body, -1) {
		toggles = append(toggles, m[1]+" "+m[2])
	}
	if got, want := strings.Join(toggles, ", "), "c on, y font-weight, c full, y width"; got != want {
		t.Errorf("toggles of the page: %s, want %s", got, want)
	}
}

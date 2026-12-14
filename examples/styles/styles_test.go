package main

import (
	"net/http"
	"regexp"
	"strings"
	"testing"

	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/ui/uitest"
)

// stylesLink finds the link to the built stylesheet: its name holds a hash of
// the content.
var stylesLink = regexp.MustCompile(`<link rel="stylesheet" href="(/_templstack/styles-[0-9a-f]{24}\.css)">`)

// TestPage: the page links the built stylesheet before the runtime, and
// renders its utility classes and the toggled class with an arbitrary value.
func TestPage(t *testing.T) {
	page := uitest.New(t, Handler()).Get("/").Body
	link := stylesLink.FindStringSubmatchIndex(page)
	if link == nil || !regexp.MustCompile(render.RuntimeScriptPattern).MatchString(page[link[1]:]) {
		t.Fatalf("no stylesheet link before the runtime in\n%s", page)
	}
	for _, want := range []string{
		`<section id="styled" class="rounded-lg bg-sky-100 p-4 text-sky-900">`,
		`<p id="box" class="mt-2 border-4 p-2" data-ts-`,
		` c border-[#e8590c] [[`,
	} {
		if !strings.Contains(page, want) {
			t.Errorf("the page lacks %s", want)
		}
	}
}

// TestStylesheet: the linked file is embedded at build time (no compiler is
// needed here), holds the rules of the classes the page uses, and is cached
// for good, since its name changes with its content.
func TestStylesheet(t *testing.T) {
	c := uitest.New(t, Handler())
	page := c.Get("/").Body
	href := stylesLink.FindStringSubmatch(page)[1]
	response := c.Get(href)
	css := response.Body
	if response.Status != http.StatusOK || response.Header.Get("Content-Type") != "text/css; charset=utf-8" ||
		response.Header.Get("Cache-Control") != "public, max-age=31536000, immutable" {
		t.Errorf("%s: status %d, headers %v", href, response.Status, response.Header)
	}
	// The class names of the page, and the one the signal toggles.
	for _, rule := range []string{`.border-\[\#e8590c\]{border-color:#e8590c}`, `.p-4{`, `.bg-sky-100{`, `.rounded-lg{`} {
		if !strings.Contains(css, rule) {
			t.Errorf("the stylesheet lacks %s", rule)
		}
	}
	// The same file by its fixed name, which is never cached; another hash is
	// no stylesheet.
	if response := c.Get("/_templstack/styles.css"); response.Status != http.StatusOK || response.Body != css || response.Header.Get("Cache-Control") != "no-cache" {
		t.Errorf("/_templstack/styles.css: status %d, headers %v", response.Status, response.Header)
	}
	if response := c.Get("/_templstack/styles-000000000000000000000000.css"); response.Status != http.StatusNotFound {
		t.Errorf("another hash: status %d, want 404", response.Status)
	}
}

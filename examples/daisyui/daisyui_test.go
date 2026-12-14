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
// renders the class names of daisyUI's components.
func TestPage(t *testing.T) {
	page := uitest.New(t, Handler()).Get("/").Body
	link := stylesLink.FindStringSubmatchIndex(page)
	if link == nil || !regexp.MustCompile(render.RuntimeScriptPattern).MatchString(page[link[1]:]) {
		t.Fatalf("no stylesheet link before the runtime in\n%s", page)
	}
	for _, want := range []string{
		`<div id="card" class="card bg-base-200 shadow-sm">`,
		`<span class="badge badge-primary">components</span>`,
		`<button class="btn btn-primary">Primary</button>`,
	} {
		if !strings.Contains(page, want) {
			t.Errorf("the page lacks %s", want)
		}
	}
}

// TestStylesheet: the linked file is embedded at build time (no compiler is
// needed here), holds the rules of the components the page uses and of both
// themes, and is cached for good.
func TestStylesheet(t *testing.T) {
	c := uitest.New(t, Handler())
	href := stylesLink.FindStringSubmatch(c.Get("/").Body)[1]
	response := c.Get(href)
	css := response.Body
	if response.Status != http.StatusOK || response.Header.Get("Content-Type") != "text/css; charset=utf-8" ||
		response.Header.Get("Cache-Control") != "public, max-age=31536000, immutable" {
		t.Errorf("%s: status %d, headers %v", href, response.Status, response.Header)
	}
	for _, rule := range []string{
		// The components of the page, and a Tailwind utility beside them.
		`.card{`, `.card-title{`, `.badge{`, `.btn-primary{`, `.shadow-sm{`,
		// The themes of the entry: light by default, dark for a system that asks.
		`[data-theme=light]`, `@media (prefers-color-scheme:dark)`, `[data-theme=dark]`,
	} {
		if !strings.Contains(css, rule) {
			t.Errorf("the stylesheet lacks %s", rule)
		}
	}
	// A component the page does not use is not there: the stylesheet holds
	// the classes found in the sources only.
	if strings.Contains(css, `.carousel{`) {
		t.Error("the stylesheet holds a component no page uses")
	}
}

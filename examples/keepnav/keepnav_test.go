package main

import (
	"net/http"
	"regexp"
	"strings"
	"testing"

	"github.com/yspoof/templstack/ui/uitest"
)

// headDigest finds the digest of a page's head, which the browser compares
// to decide whether it shows the next page in place.
var headDigest = regexp.MustCompile(`data-templstack-head="([0-9a-f]+)"`)

// panel finds the kept panel in a page; menu the kept menu. Keep() writes
// the render's token (26 characters of base32), Keep("open") the token and
// the name: the browser keeps an element only with the token of the render
// it came with.
var (
	panel = regexp.MustCompile(`(?s)<aside id="panel" data-templstack-keep="[A-Z2-7]{26}">.*?</aside>`)
	menu  = regexp.MustCompile(`<details id="menu" data-templstack-keep="[A-Z2-7]{26} open">`)
	mark  = regexp.MustCompile(`data-templstack-keep="[A-Z2-7]{26}`)
)

// TestBothPagesRenderTheKeptElements: what the browser needs to keep the
// panel and the menu's open state across a navigation in place. Both pages
// carry the same elements with the same keys and the attribute, the panel
// holds no binding (nothing inside a kept element is ever bound), and the
// panel stands before the content on one page and after it on the other, so
// the kept node moves.
func TestBothPagesRenderTheKeptElements(t *testing.T) {
	c := uitest.New(t, Handler())
	panels := map[string]bool{}
	for path, panelFirst := range map[string]bool{"/": true, "/two": false} {
		response := c.Get(path)
		page := response.Body
		if response.Status != http.StatusOK || response.Header.Get("X-Templstack-Page") == "" {
			t.Fatalf("GET %s: status %d, page header %q", path, response.Status, response.Header.Get("X-Templstack-Page"))
		}
		if !menu.MatchString(page) {
			t.Errorf("GET %s: no kept menu:\n%s", path, page)
		}
		found := panel.FindString(page)
		if found == "" || strings.Count(page, `id="panel"`) != 1 {
			t.Fatalf("GET %s: not exactly one kept panel:\n%s", path, page)
		}
		if strings.Contains(found, "data-ts-") || strings.Contains(found, "<!--ts") {
			t.Errorf("GET %s: the kept panel holds binding markers:\n%s", path, found)
		}
		for _, want := range []string{`<textarea id="note"`, `<ul id="list"`, `<iframe id="frame"`, `srcdoc="`} {
			if !strings.Contains(found, want) {
				t.Errorf("GET %s: the panel lacks %s", path, want)
			}
		}
		if got := strings.Index(page, `id="panel"`) < strings.Index(page, "<main>"); got != panelFirst {
			t.Errorf("GET %s: panel before the content %v, want %v", path, got, panelFirst)
		}
		panels[mark.ReplaceAllString(found, `data-templstack-keep="TOKEN`)] = true // each render has its token
	}
	if len(panels) != 1 {
		t.Errorf("the pages render different panels: %v", panels)
	}
}

// TestPagesAreShownInPlace checks what lets the browser show a page in place,
// which keeping needs: the page list holds both pages and both heads have
// one digest.
func TestPagesAreShownInPlace(t *testing.T) {
	c := uitest.New(t, Handler())
	list := c.Get("/_templstack/pages.js").Body
	if !strings.Contains(list, `["/","/two"]`) {
		t.Errorf("pages.js: %s", list)
	}
	digests := map[string]bool{}
	for _, path := range []string{"/", "/two"} {
		page := c.Get(path).Body
		m := headDigest.FindStringSubmatch(page)
		if m == nil {
			t.Fatalf("GET %s: no head digest:\n%s", path, page)
		}
		digests[m[1]] = true
	}
	if len(digests) != 1 {
		t.Errorf("the pages have different heads: %v", digests)
	}
}

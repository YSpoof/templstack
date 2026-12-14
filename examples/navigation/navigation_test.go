package main

import (
	"net/http"
	"regexp"
	"strings"
	"testing"

	"github.com/yspoof/templstack/ui"
	"github.com/yspoof/templstack/ui/uitest"
)

// headDigest finds the digest of a page's head, which the browser compares
// to decide whether it shows the next page in place.
var headDigest = regexp.MustCompile(`data-templstack-head="([0-9a-f]+)"`)

// TestHome checks what the home page writes for each way to reach /about: a
// plain link, a link under data-templstack-reload, and the two buttons, whose
// handlers run in the browser.
func TestHome(t *testing.T) {
	response := uitest.New(t, Handler()).Get("/")
	page := response.Body
	for _, want := range []string{
		`<a class="inPlace" href="/about">`,
		`<li data-templstack-reload><a class="reload" href="/about">`,
		`<button class="go" data-ts-`,
		`<button class="replace" data-ts-`,
	} {
		if response.Status != http.StatusOK || !strings.Contains(page, want) {
			t.Errorf("GET /: status %d, lacks %s:\n%s", response.Status, want, page)
		}
	}
	// A link followed in place carries nothing of its own.
	if strings.Contains(page, `class="inPlace" href="/about" data-`) {
		t.Errorf("the plain link has an attribute of the runtime:\n%s", page)
	}
}

// TestAbout: the page with the back button, and a link back.
func TestAbout(t *testing.T) {
	page := uitest.New(t, Handler()).Get("/about").Body
	for _, want := range []string{`<button class="back" data-ts-`, `<a class="home" href="/">`} {
		if !strings.Contains(page, want) {
			t.Errorf("GET /about lacks %s:\n%s", want, page)
		}
	}
}

// TestPagesAreShownInPlace checks what lets the browser show a page in place:
// the page list holds both pages, each answer is marked as a page of this
// build, and both heads have one digest.
func TestPagesAreShownInPlace(t *testing.T) {
	c := uitest.New(t, Handler())
	list := c.Get("/_templstack/pages.js").Body
	if !strings.Contains(list, `["/","/about"]`) {
		t.Errorf("pages.js: %s", list)
	}
	digests := map[string]bool{}
	for _, path := range []string{"/", "/about"} {
		response := c.Get(path)
		page := response.Body
		if response.Header.Get("X-Templstack-Page") == "" {
			t.Errorf("GET %s: the answer is not marked as a page", path)
		}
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

// TestNavigatingOnTheServer: ui.Go, ui.Replace and ui.Back run in the browser,
// from a handler; on the server they panic.
func TestNavigatingOnTheServer(t *testing.T) {
	for name, navigate := range map[string]func(){
		"ui.Go":      func() { ui.Go("/about") },
		"ui.Replace": func() { ui.Replace("/about") },
		"ui.Back":    ui.Back,
	} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("%s did not panic on the server", name)
				}
			}()
			navigate()
		}()
	}
}

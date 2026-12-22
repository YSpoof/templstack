package main

import (
	"regexp"
	"strings"
	"testing"

	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/ui/uitest"
)

// The element each layout writes around its page.
const (
	root  = `<main class="root">`
	posts = `<section class="posts">`
	help  = `<section class="help">`
	admin = `<main class="admin">`
	info  = `<section class="info">`
)

// TestLayouts requests a page of each kind and checks which layouts wrap it,
// and which page or error page answers.
func TestLayouts(t *testing.T) {
	client := uitest.New(t, Handler())
	for _, c := range []struct {
		path    string
		status  int
		want    string   // the page or the error page
		wrapped []string // the layouts around it
	}{
		{"/", 200, `<h1>Layouts</h1>`, []string{root}},
		// Nested: the posts layout inside the root layout.
		{"/posts", 200, `<a href="/posts/2">Shards</a>`, []string{root, posts}},
		{"/posts/2", 200, `<h3 class="post">Shards</h3>`, []string{root, posts}},
		// The error page of the posts, for a path no page answers and for a
		// page that failed with 404, inside the same layouts.
		{"/posts/abc", 404, `<h3 class="postsMissing">`, []string{root, posts}},
		{"/posts/7", 404, `<h3 class="postsMissing">`, []string{root, posts}},
		// The root's error page for any other path.
		{"/nowhere", 404, `<p>Nothing lives at this address.</p>`, []string{root}},
		// A page marked root leaves out the posts layout; a layout marked root
		// leaves it out for its own pages.
		{"/posts/summary", 200, `<h2 class="summary">`, []string{root}},
		{"/posts/help", 200, `<h2>Help</h2>`, []string{root, help}},
		// A group adds no segment to the URL, but its layout wraps its pages.
		{"/about", 200, `<h1>About</h1>`, []string{root, info}},
		{"/credits", 200, `<h1>Credits</h1>`, []string{root, info}},
		{"/info", 404, `<h1 class="missing">`, []string{root}},
		{"/info/about", 404, `<h1 class="missing">`, []string{root}},
		// A bare page, and a bare layout, have no root layout around them.
		{"/print", 200, `<div class="print">`, nil},
		{"/admin", 200, `<h1>Admin</h1>`, []string{admin}},
	} {
		answer := client.Get(c.path)
		status, page := answer.Status, answer.Body
		if status != c.status || !strings.Contains(answer.Clean(), c.want) {
			t.Errorf("GET %s: status %d, want %d with %s:\n%s", c.path, status, c.status, c.want, page)
		}
		for _, layout := range []string{root, posts, help, admin, info} {
			wrapped := strings.Contains(page, layout)
			want := false
			for _, w := range c.wrapped {
				want = want || w == layout
			}
			if wrapped != want {
				t.Errorf("GET %s: layout %s is there: %v, want %v", c.path, layout, wrapped, want)
			}
		}
	}
}

// TestBarePage checks that /print, with no layout, is rendered in the default
// document, with the runtime in its head, and holds no navigation.
func TestBarePage(t *testing.T) {
	page := uitest.New(t, Handler()).Get("/print").Body
	if !strings.Contains(page, "<!DOCTYPE html>") || !regexp.MustCompile(render.RuntimeScriptPattern).MatchString(page) {
		t.Errorf("GET /print lacks the doctype or the runtime's script element:\n%s", page)
	}
	if strings.Contains(page, "<nav>") {
		t.Errorf("GET /print holds the navigation of the root layout:\n%s", page)
	}
}

// frame finds the frame digest a page announces: everything outside its
// page region. Equal digests let the browser replace the page alone.
var frame = regexp.MustCompile(`data-templstack-frame="([0-9a-f]{32})"`)

// TestFrames: the pages inside the root layout alone share a frame, which
// the browser keeps on screen between them with the sidebar's state;
// /posts, inside the posts layout too, has another; /print, without
// layouts, has the default document's, the root's own it does not share.
func TestFrames(t *testing.T) {
	client := uitest.New(t, Handler())
	digest := func(path string) string {
		m := frame.FindStringSubmatch(client.Get(path).Body)
		if m == nil {
			return ""
		}
		return m[1]
	}
	home := digest("/")
	if home == "" || digest("/posts/summary") != home || digest("/nowhere") != home {
		t.Errorf("the pages of the root layout alone do not share a frame")
	}
	if other := digest("/posts"); other == "" || other == home || digest("/posts/2") != other {
		t.Errorf("/posts: frame %q, the root's %q", other, home)
	}
	if bare := digest("/print"); bare == "" || bare == home {
		t.Errorf("/print: frame %q, the root's %q", bare, home)
	}
}

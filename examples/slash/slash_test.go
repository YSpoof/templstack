package main

import (
	"strings"
	"testing"

	"github.com/yspoof/templstack/examples/slash/links"
	"github.com/yspoof/templstack/ui/uitest"
)

// TestPages: each page answers at its address with the final slash, and
// renders the address as sent; the typed links of the navigation end in a
// slash, but the root's and the file-like one's.
func TestPages(t *testing.T) {
	c := uitest.New(t, Handler())
	for _, path := range []string{"/", "/about/", "/posts/", "/posts/2/"} {
		if a := c.Get(path); a.Status != 200 {
			t.Errorf("GET %s: %d, want 200", path, a.Status)
		}
	}
	if page := c.Get("/about/").Body; !strings.Contains(page, `<code class="path">/about/</code>`) {
		t.Errorf("GET /about/ does not render its address:\n%s", page)
	}
	page := c.Get("/").Body
	for _, want := range []string{`href="/"`, `href="/about/"`, `href="/posts/"`, `href="/robots.txt"`} {
		if !strings.Contains(page, want) {
			t.Errorf("GET / lacks %s:\n%s", want, page)
		}
	}
	if got := string(links.PostsPost(2)); got != "/posts/2/" {
		t.Errorf("links.PostsPost(2) = %q, want /posts/2/", got)
	}
}

// TestOtherForm: an address without the final slash answers 308 to the one
// with it, the query kept; the runtime's navigation in place gets the
// framework's redirect answer, which it follows in place.
func TestOtherForm(t *testing.T) {
	c := uitest.New(t, Handler())
	for path, to := range map[string]string{"/about": "/about/", "/posts?page=2": "/posts/?page=2", "/posts/2": "/posts/2/"} {
		if a := c.Get(path); a.Status != 308 || a.Redirect() != to {
			t.Errorf("GET %s: %d to %q, want 308 to %q", path, a.Status, a.Redirect(), to)
		}
	}
	if a := c.Navigate("/about"); a.Status != 204 || a.Redirect() != "/about/" {
		t.Errorf("navigate /about: %d to %q, want 204 to /about/", a.Status, a.Redirect())
	}
	if a := c.Get("/nothing/"); a.Status != 404 {
		t.Errorf("GET /nothing/: %d, want 404", a.Status)
	}
}

// TestFilesAndEndpoints: robots.txt keeps its address without a slash; an
// endpoint answers both forms of its address.
func TestFilesAndEndpoints(t *testing.T) {
	c := uitest.New(t, Handler())
	if a := c.Get("/robots.txt"); a.Status != 200 || !strings.HasPrefix(a.Body, "User-agent: *") {
		t.Errorf("GET /robots.txt: %d %q", a.Status, a.Body)
	}
	if a := c.Get("/robots.txt/"); a.Status != 404 {
		t.Errorf("GET /robots.txt/: %d, want 404", a.Status)
	}
	for _, path := range []string{"/api/hello", "/api/hello/"} {
		if a := c.Get(path); a.Status != 200 || a.Body != "hello from "+path+"\n" {
			t.Errorf("GET %s: %d %q", path, a.Status, a.Body)
		}
	}
}

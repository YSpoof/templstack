package main

import (
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"github.com/yspoof/templstack/ui"
	"github.com/yspoof/templstack/ui/uitest"
)

// withViews turns views on (ui.ServerNavigation(false)) for the rest of
// the test.
func withViews(t *testing.T) {
	ui.ServerNavigation(false)
	t.Cleanup(func() { ui.ServerNavigation(true) })
}

// pagesFile returns the text of the pages.js the home page loads.
func pagesFile(t *testing.T, c *uitest.Client) string {
	t.Helper()
	m := regexp.MustCompile(`src="(/_templstack/runtime-[0-9a-f]+/)runtime\.js"[^>]* data-templstack-pages="(pages-[0-9a-f]+\.js)"`).FindStringSubmatch(c.Get("/").Body)
	if m == nil {
		t.Fatal("no pages.js")
	}
	return c.Get(m[1] + m[2]).Body
}

// frame matches the frame digest a page announces.
var frame = regexp.MustCompile(`data-templstack-frame="([^"]+)"`)

// viewNavigation sends the runtime's view navigation of path, from the
// page of frame on screen.
func viewNavigation(c *uitest.Client, path, frame string) *uitest.Answer {
	r := httptest.NewRequest(http.MethodPost, path, strings.NewReader("[]"))
	for name, value := range map[string]string{"X-Templstack-Navigate": "1", "X-Templstack-Request": "1", "X-Templstack-Data": "1", "X-Templstack-Frame": frame, "X-Templstack-Visitor": "", "Content-Type": "application/json", "Sec-Fetch-Site": "same-origin"} {
		r.Header.Set(name, value)
	}
	return c.Do(r)
}

// Once views are on, pages.js names the views of the tree's pages and says
// that its addresses end in a slash; with the default it names none.
func TestViewsNamed(t *testing.T) {
	c := uitest.New(t, Handler())
	if list := pagesFile(t, c); strings.Contains(list, "views") || strings.Contains(list, "slash") {
		t.Fatalf("with the default:\n%s", list)
	}
	withViews(t)
	list := pagesFile(t, c)
	for _, want := range []string{`"/posts":"view-`, `"/posts/{}":"view-`, `"/":"view-`, "\nexport const slash = true;\n"} {
		if !strings.Contains(list, want) {
			t.Errorf("pages.js lacks %s:\n%s", want, list)
		}
	}
	for _, pattern := range []string{"/{$}", "/posts", "/posts/{id}"} {
		if !c.RendersInBrowser(pattern) {
			t.Errorf("%s is not rendered in the browser", pattern)
		}
	}
}

// A view navigation to a page's address, with its final slash, is answered
// with the frame document; one to the address without it gets the tree's
// redirect, 308 to the address with it, as a submission would: the
// browser sends it to the address with the slash (navigateView.js). The
// page data request alike: the route's checks answer at the slash form
// (an empty list of reads is refused), the redirect at the other.
func TestViewNavigationAtTheSlashForm(t *testing.T) {
	withViews(t)
	c := uitest.New(t, Handler())
	m := frame.FindStringSubmatch(c.Navigate("/posts/2/").Body)
	if m == nil {
		t.Fatal("no frame digest")
	}
	a := viewNavigation(c, "/posts/2/", m[1])
	if a.Status != http.StatusOK || a.Header.Get("X-Templstack-View") != "1" || strings.Contains(a.Body, "<h1>Post 2</h1>") {
		t.Errorf("POST /posts/2/: %d %v\n%s", a.Status, a.Header, a.Body)
	}
	if a := viewNavigation(c, "/posts/2", m[1]); a.Status != http.StatusPermanentRedirect || a.Redirect() != "/posts/2/" {
		t.Errorf("POST /posts/2: %d to %q", a.Status, a.Redirect())
	}
	if a := c.PageData("/posts/2/"); a.Status != http.StatusBadRequest || !strings.Contains(a.Body, "the array of reads is empty") {
		t.Errorf("page data /posts/2/: %d %q", a.Status, a.Body)
	}
	if a := c.PageData("/posts/2"); a.Status != http.StatusPermanentRedirect || a.Redirect() != "/posts/2/" {
		t.Errorf("page data /posts/2: %d to %q", a.Status, a.Redirect())
	}
}

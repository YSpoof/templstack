package uitest

import (
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"regexp"
	"testing"

	"github.com/yspoof/templstack/ui/gen"
	"github.com/yspoof/templstack/ui/uitest/internal/fixture"
)

// HasView reads the views of the route trees: a page of the fixture's
// tree has none; a pattern of no page fails the test.
func TestHasView(t *testing.T) {
	c := New(t, fixture.App())
	if c.HasView("/") {
		t.Error("the fixture's home page has a view")
	}
	mustFail(t, func(ft testing.TB) { c.With(ft).HasView("/nowhere") }, "uitest.HasView", `no route tree has a page "/nowhere"`)
}

// Scenario "Production unchanged": outside development mode a registered
// view changes no byte of the fixture's pages, nor the names of exprs.js
// and pages.js they load, and its module is not served.
func TestViewProductionUnchanged(t *testing.T) {
	c := New(t, fixture.App())
	paths := []string{"/", "/members", "/signin", "/signup", "/steps", "/theme", "/welcome", "/posts?page=1", "/posts/both"}
	pages := func() []string {
		var out []string
		for _, path := range paths {
			out = append(out, withoutPageToken(c.Get(path).Body))
		}
		return out
	}
	before := pages()
	source := `[(c0) => (b) => "<p>" + b.esc(c0) + "</p>", ["t"]]`
	gen.RegisterView("github.com/yspoof/templstack/ui/uitest/internal/fixture.PostsBoth", source, "(c0) => {\nreturn [];\n}", nil, nil)
	for i, page := range pages() {
		if page != before[i] {
			t.Errorf("%s changed:\n%s\nbefore:\n%s", paths[i], page, before[i])
		}
	}
	dir := regexp.MustCompile(`/_templstack/runtime-[0-9a-f]+/`).FindString(before[0])
	if dir == "" {
		t.Fatalf("no runtime directory in %s", before[0])
	}
	sum := sha256.Sum256([]byte("import * as $ from \"./expr.js\";\nexport default " + source + ";\n"))
	module := c.Get(dir + "view-" + hex.EncodeToString(sum[:12]) + ".js")
	if module.Status != http.StatusNotFound || module.Header.Get("Cache-Control") != "no-store" {
		t.Errorf("the view's module: %d %v", module.Status, module.Header)
	}
}

// A pattern that is no address of a page fails the test as a pattern of no
// page does, before any request: the client never panics on it.
func TestViewMalformedPattern(t *testing.T) {
	s := newSpy()
	c := New(t, s)
	for _, pattern := range []string{"/a b", "/a\nb", "/%zz", "posts", "//host/x", ""} {
		mustFail(t, func(ft testing.TB) { c.With(ft).HasView(pattern) }, "uitest.HasView", "no route tree has a page")
		mustFail(t, func(ft testing.TB) { c.With(ft).RendersInBrowser(pattern) }, "uitest.RendersInBrowser", "no route tree has a page")
	}
	if n := s.count(); n != 0 {
		t.Errorf("%d requests reached the handler", n)
	}
}

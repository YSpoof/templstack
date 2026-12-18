package uitest

import (
	"encoding/json/v2"
	"net/http"
	"regexp"
	"strings"
	"testing"

	"github.com/yspoof/templstack/ui"
	"github.com/yspoof/templstack/ui/uitest/internal/fixture"
	"github.com/yspoof/templstack/ui/uitest/internal/other"
)

// pagesList matches the runtime's script element and the page list it
// names.
var pagesList = regexp.MustCompile(`src="(/_templstack/runtime-[0-9a-f]+/)runtime\.js"[^>]* data-templstack-pages="(pages-[0-9a-f]+\.js)"`)

// pagesFile returns the runtime directory and the text of the pages.js
// that the page at path loads.
func pagesFile(t *testing.T, c *Client, path string) (dir, text string) {
	t.Helper()
	page := c.Get(path).Body
	m := pagesList.FindStringSubmatch(page)
	if m == nil {
		t.Fatalf("%s: no pages.js in %s", path, page)
	}
	a := c.Get(m[1] + m[2])
	if a.Status != http.StatusOK {
		t.Fatalf("%s: %d", m[2], a.Status)
	}
	return m[1], a.Body
}

// Scenario "Views served for navigation": once ui.ServerNavigation(false)
// turned views on, the fixture's pages.js names the view of each of its
// pages that has one, after the list it holds with the default, byte for
// byte; its tree's handler serves each module as a code module, public or
// behind the guard of its package; another tree's answers 404; and
// RendersInBrowser follows pages.js.
func TestViewsServedForNavigation(t *testing.T) {
	c := New(t, fixture.App())
	_, list := pagesFile(t, c, "/")
	if c.RendersInBrowser("/data") || strings.Contains(list, "views") {
		t.Fatalf("views with the default: %s", list)
	}
	withPageData(t)
	dir, text := pagesFile(t, c, "/")
	rest, ok := strings.CutPrefix(text, list)
	body, end := strings.CutSuffix(strings.TrimPrefix(rest, "export const views = "), ";\n")
	var views map[string]string
	if !ok || !end || json.Unmarshal([]byte(body), &views) != nil {
		t.Fatalf("pages.js:\n%s\nthe list:\n%s", text, list)
	}
	for _, pattern := range []string{"/data", "/data/guarded", "/data/guarded/login", "/data/shares/{}", "/signin", "/signup", "/steps"} {
		if !regexp.MustCompile(`^view-[0-9a-f]{24}\.js$`).MatchString(views[pattern]) {
			t.Errorf("%s: %q", pattern, views[pattern])
		}
	}
	if len(views) != 7 || !c.RendersInBrowser("/data/shares/{token}") || c.RendersInBrowser("/members") {
		t.Errorf("views %v", views)
	}
	public := c.Get(dir + views["/data"])
	if public.Status != http.StatusOK || public.Header.Get("Cache-Control") != "public, max-age=31536000, immutable" ||
		!strings.Contains(public.Body, "\nexport const handles = [\"data.posts\"];\nexport const code = null;\n") {
		t.Errorf("public: %d %v\n%s", public.Status, public.Header, public.Body)
	}
	if a := c.Get(dir + views["/data/guarded"]); a.Status != http.StatusForbidden || strings.Contains(a.Body, "export") {
		t.Errorf("guarded, refused: %d %q", a.Status, a.Body)
	}
	c.SetCookie("member", "1")
	guarded := c.Get(dir + views["/data/guarded"])
	if guarded.Status != http.StatusOK || guarded.Header.Get("Cache-Control") != "private, no-cache" ||
		!regexp.MustCompile(`\nexport const code = "code-[0-9a-f]{24}\.js";\nexport const reads = \(\$q\) => \{\nreturn \[[^\n]*\];\n\};\n$`).MatchString(guarded.Body) {
		t.Errorf("guarded: %d %v\n%s", guarded.Status, guarded.Header, guarded.Body)
	}
	if a := New(t, other.Handler()).Get(dir + views["/data"]); a.Status != http.StatusNotFound {
		t.Errorf("another tree: %d", a.Status)
	}
	ui.ServerNavigation(true)
	if _, again := pagesFile(t, c, "/"); again != list || c.RendersInBrowser("/data") {
		t.Errorf("with the default again:\n%s", again)
	}
	if a := c.Get(dir + views["/data"]); a.Status != http.StatusNotFound {
		t.Errorf("the module with the default: %d", a.Status)
	}
}

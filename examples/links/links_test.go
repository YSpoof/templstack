package main

import (
	"encoding/json/v2"
	"html"
	"maps"
	"net/http"
	"net/http/httptest"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/yspoof/templstack/examples/links/colors"
	"github.com/yspoof/templstack/examples/links/links"
	"github.com/yspoof/templstack/ui/uitest"
)

// linkTargets finds the address of every link of a page.
var linkTargets = regexp.MustCompile(`<a [^>]*?href="([^"]*)"`)

// TestLinksAreServed follows every link the pages render, from /, and checks
// that each one is served: typed links name pages that exist.
func TestLinksAreServed(t *testing.T) {
	c := uitest.New(t, Handler())
	seen := map[string]bool{}
	for queue := []string{"/"}; len(queue) > 0; queue = queue[1:] {
		target := queue[0]
		if seen[target] {
			continue
		}
		seen[target] = true
		page := c.Get(target)
		if page.Status != http.StatusOK {
			t.Errorf("GET %s: status %d", target, page.Status)
		}
		for _, m := range linkTargets.FindAllStringSubmatch(page.Body, -1) {
			queue = append(queue, html.UnescapeString(m[1]))
		}
	}
	// The page list the browser reads holds the patterns of the tree: the
	// links reach every one of them.
	list := c.Do(httptest.NewRequest(http.MethodGet, "/_templstack/pages.js", nil)).Body
	var patterns []string
	if err := json.Unmarshal([]byte(strings.TrimSuffix(strings.TrimPrefix(list, "export default "), ";\n")), &patterns); err != nil {
		t.Fatalf("pages.js: %v: %s", err, list)
	}
	for _, pattern := range patterns {
		match := regexp.MustCompile("^" + strings.NewReplacer("{...}", ".+", "{}", "[^/]+").Replace(pattern) + "$")
		if !slices.ContainsFunc(slices.Collect(maps.Keys(seen)), match.MatchString) {
			t.Errorf("no link leads to %s", pattern)
		}
	}
}

// TestLinksEscapeTheirValues: a value that is not plain text is escaped, and
// the page receives it as it was.
func TestLinksEscapeTheirValues(t *testing.T) {
	c := uitest.New(t, Handler())
	link := string(links.TagsTag("a b?#%é"))
	if want := "/tags/a%20b%3F%23%25%C3%A9"; link != want {
		t.Fatalf("TagsTag: %s, want %s", link, want)
	}
	if body := c.Get(link).Body; !strings.Contains(body, `<h1 class="tag">a b?#%é</h1>`) {
		t.Errorf("GET %s does not give the page the value:\n%s", link, body)
	}
}

// TestLinksPanicOnAnotherRoute: a link returns only a URL that the tree
// serves with the page it names and the same value; any other value panics.
func TestLinksPanicOnAnotherRoute(t *testing.T) {
	for name, link := range map[string]func(){
		"a value another route serves": func() { links.TagsTag("new") }, // /tags/new is the page TagsNew
		"a value with a slash":         func() { links.TagsTag("a/b") },
		"an empty value":               func() { links.TagsTag("") },
		"a value the type refuses":     func() { links.ColorsColor(colors.Hex("E8590C")) },
	} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("%s: no panic", name)
				}
			}()
			link()
		}()
	}
}

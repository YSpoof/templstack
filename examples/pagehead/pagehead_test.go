package main

import (
	"net/http"
	"regexp"
	"strings"
	"testing"

	"github.com/yspoof/templstack/ui/uitest"
)

const description = `<meta name="description" content="The title and the description of each page.">`

// TestHeadRegion: the layout's title and description, and a page's own
// over them, are in the head region at the end of the head, between two
// markers that carry the page's token. A block replaces only the elements it
// holds: the team page keeps the layout's description.
func TestHeadRegion(t *testing.T) {
	c := uitest.New(t, Handler())
	for path, want := range map[string]string{
		"/":      "<title>Page head</title>" + description,
		"/about": `<title>About · Page head</title><meta name="description" content="A page with a title and a description of its own.">`,
		"/team":  description + "<title>Team · Page head</title>",
	} {
		page := c.Get(path)
		if page.Status != http.StatusOK {
			t.Fatalf("GET %s: status %d", path, page.Status)
		}
		body := page.Body
		token := regexp.MustCompile(`data-templstack-token="([A-Z2-7]{26})"`).FindStringSubmatch(body)
		if token == nil {
			t.Fatalf("%s: no token in %s", path, body)
		}
		region := "<!--ts^ " + token[1] + "-->" + want + "<!--/ts^ " + token[1] + "--></head>"
		if !strings.Contains(body, region) || strings.Count(body, "<title>") != 1 || strings.Count(body, `name="description"`) != 1 {
			t.Errorf("%s: no region %s in\n%s", path, region, body)
		}
	}
}

// headDigest is the digest of the head that the page writes on the
// framework's script element.
var headDigest = regexp.MustCompile(`data-templstack-head="([0-9a-f]{24})"`)

// TestSameHead: ui.Head changes the title and the description, which are
// not part of the head's digest, so every page has the digest of the layout
// and the browser shows one page in place of another, with the new title.
func TestSameHead(t *testing.T) {
	c := uitest.New(t, Handler())
	var digests []string
	for _, path := range []string{"/", "/about", "/team"} {
		page := c.Get(path)
		if page.Status != http.StatusOK {
			t.Fatalf("GET %s: status %d", path, page.Status)
		}
		m := headDigest.FindStringSubmatch(page.Body)
		if m == nil {
			t.Fatalf("%s: no head digest on the script element", path)
		}
		digests = append(digests, m[1])
	}
	if digests[0] != digests[1] || digests[0] != digests[2] {
		t.Errorf("head digests %q, want one for the three pages", digests)
	}
}

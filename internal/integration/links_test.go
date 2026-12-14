package integration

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
)

// linkTargets finds the address of every link and image of a page.
var linkTargets = regexp.MustCompile(`<(?:a|img) [^>]*?(?:href|src)="([^"]*)"`)

// crawl follows every link and image of the application's own pages from
// /, signed out, and returns the status each address answered with, after
// redirects. An address outside the application is not followed.
func crawl(t *testing.T, server *httptest.Server) map[string]int {
	t.Helper()
	seen := map[string]int{}
	queue := []string{"/"}
	for len(queue) > 0 && len(seen) < 500 {
		target := queue[0]
		queue = queue[1:]
		if _, ok := seen[target]; ok {
			continue
		}
		status, body := request(t, server, http.MethodGet, target)
		seen[target] = status
		for _, m := range linkTargets.FindAllStringSubmatch(body, -1) {
			next := html.UnescapeString(m[1])
			if strings.HasPrefix(next, "/") && !strings.HasPrefix(next, "//") {
				queue = append(queue, next)
			}
		}
	}
	return seen
}

// TestLinksAreServed checks that every link the pages render, most of them
// written with the typed links of package links, is served: 200, except
// the links that show an error page on purpose.
func TestLinksAreServed(t *testing.T) {
	t.Parallel()
	server := httptest.NewServer(app())
	defer server.Close()

	expected := map[string]int{
		"/posts/missing": http.StatusNotFound,     // the navigation's missing page
		"/staff/admin":   http.StatusUnauthorized, // guarded, and the crawl is signed out
	}
	for target, status := range crawl(t, server) {
		want, ok := expected[target]
		if !ok {
			want = http.StatusOK
		}
		if status != want {
			t.Errorf("%s: status %d, want %d", target, status, want)
		}
	}
}

// TestHomeLinksEveryPage checks that the home page, with its navigation,
// links every page of the page list without a parameter, and that
// following links from it reaches every page with parameters.
func TestHomeLinksEveryPage(t *testing.T) {
	t.Parallel()
	server := httptest.NewServer(app())
	defer server.Close()

	_, list := request(t, server, http.MethodGet, "/_templstack/pages.js")
	var patterns []string
	text := strings.TrimSuffix(strings.TrimPrefix(list, "export default "), ";\n")
	if err := json.Unmarshal([]byte(text), &patterns); err != nil {
		t.Fatalf("pages.js: %v: %s", err, list)
	}
	_, home := request(t, server, http.MethodGet, "/")
	linked := map[string]bool{}
	for _, m := range linkTargets.FindAllStringSubmatch(home, -1) {
		linked[html.UnescapeString(m[1])] = true
	}
	seen := slices.Collect(maps.Keys(crawl(t, server)))
	for _, pattern := range patterns {
		if strings.HasPrefix(pattern, "!") {
			continue // an endpoint, not a page
		}
		if !strings.Contains(pattern, "{") {
			if !linked[pattern] {
				t.Errorf("the home page does not link %s", pattern)
			}
			continue
		}
		match := regexp.MustCompile("^" + strings.NewReplacer("{...}", ".+", "{}", "[^/]+").Replace(pattern) + "$")
		if !slices.ContainsFunc(seen, match.MatchString) {
			t.Errorf("no link from the home page leads to %s", pattern)
		}
	}
}

// TestLeaveGuardOnlyOnTheNotePage checks that of every page the home page
// leads to, only the note's edit page carries a leave guard: a guard on
// another page would ask before every navigation away from it.
func TestLeaveGuardOnlyOnTheNotePage(t *testing.T) {
	t.Parallel()
	server := httptest.NewServer(app())
	defer server.Close()
	for target := range crawl(t, server) {
		_, body := request(t, server, http.MethodGet, target)
		if guarded := strings.Contains(body, " g leave "); guarded != (target == "/notes/edit") {
			t.Errorf("%s: guarded %v", target, guarded)
		}
	}
}

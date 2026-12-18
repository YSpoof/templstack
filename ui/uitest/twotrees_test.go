package uitest

import (
	"net/http"
	"regexp"
	"strings"
	"testing"

	"github.com/yspoof/templstack/ui/uitest/internal/fixture"
	"github.com/yspoof/templstack/ui/uitest/internal/slashed"
	"github.com/yspoof/templstack/ui/uitest/internal/slashed/members"
	"github.com/yspoof/templstack/ui/uitest/internal/slashed/pub"
)

// viewModules matches the view module names a pages.js names.
var viewModules = regexp.MustCompile(`view-[0-9a-f]{24}\.js`)

// Two route trees of one binary, the fixture's and slashed, both have the
// pages / and /members, with a view in slashed alone and other
// middleware: HasView and RendersInBrowser answer for the tree the
// client's handler hands the page's address to, each tree's page data
// request and view navigation answer with its own view and reads behind
// its own middleware, and neither tree's pages.js names a view of the
// other.
func TestTwoTreesOnePattern(t *testing.T) {
	withPageData(t)
	fix, sl := New(t, fixture.App()), New(t, slashed.Handler())
	for _, pattern := range []string{"/", "/members"} {
		if fix.HasView(pattern) || fix.RendersInBrowser(pattern) {
			t.Errorf("fixture %s: view %t, rendered in the browser %t", pattern, fix.HasView(pattern), fix.RendersInBrowser(pattern))
		}
		if !sl.HasView(pattern) || !sl.RendersInBrowser(pattern) {
			t.Errorf("slashed %s: view %t, rendered in the browser %t", pattern, sl.HasView(pattern), sl.RendersInBrowser(pattern))
		}
	}

	_, fixList := pagesFile(t, fix, "/")
	_, slList := pagesFile(t, sl, "/")
	for _, name := range viewModules.FindAllString(slList, -1) {
		if strings.Contains(fixList, name) {
			t.Errorf("the fixture's pages.js names slashed's %s:\n%s", name, fixList)
		}
	}
	for _, name := range viewModules.FindAllString(fixList, -1) {
		if strings.Contains(slList, name) {
			t.Errorf("slashed's pages.js names the fixture's %s:\n%s", name, slList)
		}
	}
	for _, want := range []string{`"/":"view-`, `"/members":"view-`} {
		if !strings.Contains(slList, want) || strings.Contains(fixList, want) {
			t.Errorf("%s: slashed's pages.js\n%s\nthe fixture's\n%s", want, slList, fixList)
		}
	}

	// Slashed's /members/: its view and reads, behind its guard.
	reads := []PageRead{Read(members.Secret), Read(pub.Notes)}
	if a := sl.PageData("/members/", reads...); a.Status != http.StatusForbidden {
		t.Errorf("slashed page data /members/ without the role: %d %q", a.Status, a.Body)
	}
	member := New(t, slashed.Handler())
	member.SetCookie("role", "member")
	if a := member.PageData("/members/", reads...); a.Status != http.StatusOK || Value[string](a.Item(0)) != "the slashed members' secret" {
		t.Errorf("slashed page data /members/: %d %q", a.Status, a.Body)
	}
	if nav := member.ViewNavigate(member.Navigate("/pub/"), "/members/", reads...); nav.Status != http.StatusOK || !nav.Viewed() || !strings.Contains(nav.Body, "the slashed members' secret") {
		t.Errorf("slashed view navigation /members/: %d %v\n%s", nav.Status, nav.Header, nav.Body)
	}

	// The fixture's / and /members have no view: no page data, no view
	// navigation, slashed's views and reads least of all.
	for _, path := range []string{"/", "/members"} {
		if a := fix.PageData(path); a.Status == http.StatusOK || a.Header.Get("X-Templstack-View") != "" {
			t.Errorf("fixture page data %s: %d %v %q", path, a.Status, a.Header, a.Body)
		}
		if a := fix.PageData(path, reads...); a.Status == http.StatusOK || strings.Contains(a.Body, "secret") {
			t.Errorf("fixture page data %s with slashed's reads: %d %q", path, a.Status, a.Body)
		}
	}
}

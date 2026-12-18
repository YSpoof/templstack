package ui

import (
	"net/http"
	"strings"
	"testing"

	"github.com/yspoof/templstack/ui/internal/link"
)

// regionContent returns what stands between the region's comments of page,
// and whether it has both.
func regionContent(page string) (inside string, ok bool) {
	start, end := regionStarts.FindStringIndex(page), regionEnds.FindStringIndex(page)
	if start == nil || end == nil || end[0] < start[1] {
		return "", false
	}
	return page[start[1]:end[0]], true
}

// preloadOf returns the modulepreload link of the module name, "" if none.
func preloadOf(page, name string) string {
	link := `<link rel="modulepreload" href="` + AssetsPath + runtimeDir() + "/" + name + `"`
	if i := strings.Index(page, link); i >= 0 {
		return page[i : i+len(link)]
	}
	return ""
}

// Scenario "A document load of an ssr=false page": the layouts, the head
// with the preload link of the view's module, and the page region with its
// comments and nothing inside; the page component never runs. The frame
// digest, the head digest and the status are the default page's; HEAD is
// answered as GET.
func TestSSRFalseDocumentLoad(t *testing.T) {
	withRouteView(t, viewIndex)
	plain := getPage(modePage(), "/x", nil).Body.String()
	withRouteMode(t, link.SSROff)
	before := modeRuns.Load()
	rw := getPage(modePage(), "/x", nil)
	page := rw.Body.String()
	if rw.Code != http.StatusOK || modeRuns.Load() != before {
		t.Fatalf("%d, the page ran %d times", rw.Code, modeRuns.Load()-before)
	}
	if inside, ok := regionContent(page); !ok || inside != "" {
		t.Errorf("the region holds %q (%v):\n%s", inside, ok, page)
	}
	for _, kept := range []string{`<link rel="stylesheet" href="/a.css">`, `<nav><a href="/a">A</a></nav>`, "</html>", "<script type=\"module\""} {
		if !strings.Contains(page, kept) {
			t.Errorf("no %q in\n%s", kept, page)
		}
	}
	if strings.Contains(page, "<p>page</p>") {
		t.Errorf("the page is in\n%s", page)
	}
	if preloadOf(page, viewName(viewIndex)) == "" {
		t.Errorf("no preload link of the view in\n%s", page)
	}
	if frameOf(page) == "" || frameOf(page) != frameOf(plain) {
		t.Errorf("frame %q, the default page's %q", frameOf(page), frameOf(plain))
	}
	if headDigestAttr.FindString(page) == "" || headDigestAttr.FindString(page) != headDigestAttr.FindString(plain) {
		t.Errorf("head digest %q, the default page's %q", headDigestAttr.FindString(page), headDigestAttr.FindString(plain))
	}

	head := getPage(modePage(), "/x", func(r *http.Request) { r.Method = http.MethodHead })
	// The server, not the handler, drops a HEAD answer's body.
	if head.Code != http.StatusOK || withoutToken(head) != withoutToken(rw) || head.Header().Get("Content-Type") != rw.Header().Get("Content-Type") || modeRuns.Load() != before {
		t.Errorf("HEAD: %d %v\n%s", head.Code, head.Header(), head.Body)
	}
}

// Scenario "A navigation to an ssr=false page": the runtime's navigation,
// server or view, gets the page as for a default page, whole, without the
// preload links the runtime has loaded; nothing renders an empty region
// there, so the page never loads itself in a loop.
func TestSSRFalseNavigationIsADefaultPage(t *testing.T) {
	withRouteView(t, viewIndex)
	plain, _ := navigation(modePage(), "/x", nil)
	withRouteMode(t, link.SSROff)
	before := modeRuns.Load()
	rw, _ := navigation(modePage(), "/x", nil)
	if withoutToken(rw) != withoutToken(plain) || modeRuns.Load()-before != 1 {
		t.Errorf("navigation:\n%s\ndefault:\n%s", rw.Body, plain.Body)
	}
	if strings.Contains(rw.Body.String(), "modulepreload") {
		t.Errorf("preload links in a navigation:\n%s", rw.Body)
	}
}

// A route marked ssr=false whose view is not registered, or whose reads
// are not known before rendering, is rendered whole: never an empty region
// that nothing fills.
func TestSSRFalseWithoutAViewRendersWhole(t *testing.T) {
	withRouteMode(t, link.SSROff)
	for _, key := range []string{"", "uiViewTest.none"} {
		withRouteView(t, key)
		before := modeRuns.Load()
		page := getPage(modePage(), "/x", nil).Body.String()
		if modeRuns.Load()-before != 1 || !strings.Contains(page, "<p>page</p>") || strings.Contains(page, "view-") {
			t.Errorf("view %q:\n%s", key, page)
		}
	}
	registerView("uiViewTest.NoReads", viewSource, "null", nil)
	withRouteView(t, "uiViewTest.NoReads")
	before := modeRuns.Load()
	if page := getPage(modePage(), "/x", nil).Body.String(); modeRuns.Load()-before != 1 || !strings.Contains(page, "<p>page</p>") {
		t.Errorf("a view that navigates through the server:\n%s", page)
	}
}

// A guarded view is private: its preload link is written only for a visitor
// whose request passed the whole chain of the view's group.
func TestSSRFalsePreloadsWhatTheChainMayFetch(t *testing.T) {
	withRouteView(t, viewIndex)
	withRouteMode(t, link.SSROff)
	m := withGuardedView(t, viewIndex)
	name := viewName(viewIndex)
	if page := getPage(modePage(), "/x", nil).Body.String(); preloadOf(page, name) != "" {
		t.Errorf("a preload of a guarded view for a request that did not pass its chain:\n%s", page)
	}
	if page := getPage(behind(m, modePage()), "/x", nil).Body.String(); preloadOf(page, name) == "" {
		t.Errorf("no preload of the guarded view for a request that passed its chain:\n%s", page)
	}
}

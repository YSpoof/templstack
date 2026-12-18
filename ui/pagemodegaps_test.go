package ui

import (
	"strings"
	"testing"

	"github.com/yspoof/templstack/ui/internal/link"
)

// CheckModes refuses an ssr=false page when int is narrower than 64 bits:
// the browser could not read the parameters of its view. The same tree
// passes once int is 64 bits wide.
func TestCheckModesNarrowInts(t *testing.T) {
	spec := treeSpec(webRoot)
	spec.Pages, spec.Views = []string{"/tool"}, map[string]string{"/tool": viewIndex}
	spec.Modes = map[string]link.PageMode{"/tool": link.SSROff}
	var s treeSet
	tree := s.addTree(spec)
	wideInts = false
	t.Cleanup(func() { wideInts = true })
	mustPanic(t, "narrow ints", func() { checkModes(tree) }, "route /tool", webRoot, "ssr=false", "int is narrower than 64 bits", "nothing would fill its page region")
	wideInts = true
	checkModes(tree)
}

// A document load of an ssr=false page whose view reaches a form the
// page's chain did not place renders the page whole, as the server fails
// it today: never an empty region. With the form placed, the region is
// empty.
func TestSSRFalseUnplacedFormRendersWhole(t *testing.T) {
	withRouteView(t, viewIndex)
	withRouteMode(t, link.SSROff)
	withViewForms(t, viewIndex, formRenderPlain)
	before := modeRuns.Load()
	page := getPage(modePage(), "/x", nil).Body.String()
	if inside, ok := regionContent(page); !ok || inside != "" || modeRuns.Load() != before {
		t.Fatalf("placed: the region holds %q (%v), the page ran %d times:\n%s", inside, ok, modeRuns.Load()-before, page)
	}
	withFormChain(t, "uiFormRender.plain")
	before = modeRuns.Load()
	page = getPage(modePage(), "/x", nil).Body.String()
	if modeRuns.Load()-before != 1 || !strings.Contains(page, "<p>page</p>") {
		t.Errorf("a form not placed: the page ran %d times:\n%s", modeRuns.Load()-before, page)
	}
	if preloadOf(page, viewName(viewIndex)) != "" {
		t.Errorf("a whole page with the view's preload link:\n%s", page)
	}
}

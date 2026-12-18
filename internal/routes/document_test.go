package routes_test

import (
	"maps"
	"regexp"
	"strings"
	"testing"
)

// A route with no layout, a bare page, a page of a tree without a root
// layout, or an error page without layouts, renders its page region in the
// framework's default document; so every page has a region, and with
// Config.Views a view.
func TestDocument(t *testing.T) {
	for root, wants := range map[string][]string{
		"testdata/golden/modes":       {`return templstackui.Document(templstackui.PageRegion(Print()))`, `return templstackui.Document(templstackui.PageRegion(Docs(nil)))`, `return templstackui.Document(templstackui.PageRegion(Docs(&templstackP1)))`},
		"testdata/golden/dotted":      {`return templstackui.Document(templstackui.PageRegion(Home()))`},
		"testdata/golden/brokenerror": {`return templstackui.Document(templstackui.PageRegion(Oops(templstackStatus)))`},
	} {
		src := string(generate(t, root))
		for _, want := range wants {
			if !strings.Contains(src, want) {
				t.Errorf("%s: no %s in the handler", root, want)
			}
		}
	}
	out := generateViews(t, "testdata/golden/modes")
	if !regexp.MustCompile(`\n\t\t"/print": +"`).Match(out.Source) {
		t.Errorf("no bare page in TreeSpec.Views:\n%s", out.Source)
	}
	// Each page carries its mode, which templstack generate -explain shows.
	modes := map[string]string{}
	for _, p := range out.Pages() {
		modes[p.Pattern] = p.Mode
	}
	want := map[string]string{"/{$}": "", "/docs/{section}": "ssr=false", "/plain": "csr=false", "/print": "csr=false", "/report": "ssr=false", "/users/{id}/profile": "csr=false"}
	if !maps.Equal(modes, want) {
		t.Errorf("modes %v, want %v", modes, want)
	}
}

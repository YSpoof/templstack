package routes_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/yspoof/templstack/internal/routes"
	"github.com/yspoof/templstack/internal/templgen"
)

// These tests run the route generation where internal/routes receives its
// files: templgen, which walks the tree, leaves directories out and maps
// the positions of a template's Go back to the template.

// TestIgnoredDirectories: pages in directories starting with _ or ., in
// testdata and in a nested module are not routes; the page of an ordinary
// directory beside them is.
func TestIgnoredDirectories(t *testing.T) {
	files, _, err := templgen.NewRun().RootPackage("testdata/fromtempl/skip")
	if err != nil {
		t.Fatal(err)
	}
	src := string(files[routes.FileName])
	if !strings.Contains(src, `"GET /kept/page"`) || !strings.Contains(src, "KeptPage()") {
		t.Errorf("the page of kept is missing:\n%s", src)
	}
	for _, name := range []string{"Ignoredhidden", "Ignoreddot", "Ignoredtestdata", "InnerPage", "skip/inner", "skip/testdata", "skip/_hidden", "skip/.dot", "GET /inner"} {
		if strings.Contains(src, name) {
			t.Errorf("%s reached the routes:\n%s", name, src)
		}
	}
}

// TestTwoPagesInTemplate: the second page of a template is reported at its
// place in the .templ file.
func TestTwoPagesInTemplate(t *testing.T) {
	_, _, err := templgen.NewRun().RootPackage("testdata/fromtempl/twopages")
	list, ok := errors.AsType[templgen.ErrorList](err)
	if !ok || len(list) != 1 {
		t.Fatalf("error %v, want one", err)
	}
	e := list[0]
	if !strings.HasSuffix(e.File, "testdata/fromtempl/twopages/app.templ") || e.Line != 9 ||
		e.Msg != "a second page in app.templ, which already has page Home: a file holds at most one page" {
		t.Errorf("error %s:%d:%d: %s", e.File, e.Line, e.Column, e.Msg)
	}
	t.Logf("%s:%d:%d: %s", e.File, e.Line, e.Column, e.Msg)
}

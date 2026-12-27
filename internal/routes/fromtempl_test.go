package routes_test

import (
	"errors"
	"path/filepath"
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

// TestSkippedDirectoryBelowGuard generates the tree testdata/fromtempl/skipguard,
// whose directory admin is behind middleware that guards code: admin/_kit,
// which the tree's walk leaves out, is below it, and behind that middleware
// at run time. The block of public that calls its component stays rendered
// on the server, with a warning that names the middleware: the block would
// hold the component's markup, public.
func TestSkippedDirectoryBelowGuard(t *testing.T) {
	const dir = "testdata/fromtempl/skipguard"
	g := templgen.NewRun()
	var files map[string][]byte
	var warnings templgen.ErrorList
	for _, d := range []string{dir + "/admin/_kit", dir + "/public"} {
		var err error
		if files, warnings, err = g.Package(d); err != nil {
			t.Fatal(err)
		}
		abs, _ := filepath.Abs(d)
		if err := g.Provide(abs, files); err != nil {
			t.Fatal(err)
		}
	}
	const want = "whose code is behind the middleware of github.com/yspoof/templstack/internal/routes/testdata/fromtempl/skipguard/admin"
	if len(warnings) != 1 || !strings.Contains(warnings[0].Msg, want) {
		t.Errorf("public: warnings %q, want one that holds %q", warnings, want)
	}
	if src := string(files["public_templ.go"]); strings.Contains(src, "BlockOpen(") {
		t.Errorf("public: its block renders the component of admin/_kit in the browser:\n%s", src)
	}
}

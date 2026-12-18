package templgen

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/a-h/templ/parser/v2"
)

// universalPkg is the import path of testdata/universal, a route tree with
// a page for each case of the universal rule.
const universalPkg = "github.com/yspoof/templstack/internal/templgen/testdata/universal"

// universalTree generates testdata/universal with g and returns its tree
// and the warnings of its packages.
func universalTree(t *testing.T, g *Generator) (Tree, ErrorList) {
	t.Helper()
	const root = "testdata/universal"
	files, warnings, err := g.Package(root + "/pkgmark")
	if err != nil {
		t.Fatal(err)
	}
	abs, _ := filepath.Abs(root)
	if err := g.Provide(filepath.Join(abs, "pkgmark"), files); err != nil {
		t.Fatal(err)
	}
	_, more, err := g.RootPackage(root)
	if err != nil {
		t.Fatal(err)
	}
	trees := g.Trees()
	if len(trees) != 1 {
		t.Fatalf("%d trees", len(trees))
	}
	return trees[0], append(warnings, more...)
}

// Without CollectStops, the generator collects the stops of the files of
// a stopped or marked page, for the universal rule: a stopped page lists
// its own, a marked page the mark and what it holds; a universal page has
// none.
func TestStopsOfStoppedPages(t *testing.T) {
	g := NewRun()
	universalTree(t, g)
	var got []string
	for _, name := range []string{"Stops", "Marked", "StaleTodo", "Home"} {
		var classes []string
		for _, s := range g.Stops(universalPkg + "." + name) {
			classes = append(classes, s.Class)
		}
		got = append(got, name+": "+strings.Join(classes, " "))
	}
	want := []string{
		"Stops: stmt ctxRead packageVar classItem fail callee serverComponent",
		"Marked: server ctxRead callee",
		"StaleTodo: server",
		"Home: ",
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("got\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

// A page's verdict carries the place of its template and, for a page
// marked //templstack:server on itself or above its package clause, the
// words after the mark; the route tree's pages carry the same for pages
// written in Go.
func TestVerdictPlacesAndReasons(t *testing.T) {
	g := NewRun()
	tree, _ := universalTree(t, g)
	abs, _ := filepath.Abs("testdata/universal")
	verdicts := g.Verdicts()
	var got []string
	for _, name := range []string{"Stops", "StaleTodo", "StaleBare", "Reasoned", "Home", "pkgmark.Page"} {
		component := universalPkg + "." + name
		if strings.HasPrefix(name, "pkgmark.") {
			component = universalPkg + "/" + name
		}
		v := verdicts[component]
		rel, _ := filepath.Rel(abs, v.File)
		got = append(got, fmt.Sprintf("%s %s:%d:%d server=%v reason=%q", name, filepath.ToSlash(rel), v.Line, v.Col, v.Stop == StopServer, v.Reason))
	}
	for _, p := range tree.Pages {
		if strings.HasSuffix(p.Component, ".GoMarked") || strings.HasSuffix(p.Component, ".GoPage") {
			rel, _ := filepath.Rel(abs, p.File)
			got = append(got, fmt.Sprintf("%s %s:%d:%d server=%v reason=%q", p.Component[len(universalPkg)+1:], rel, p.Line, p.Col, p.Server, p.Reason))
		}
	}
	want := []string{
		`Stops stops.templ:10:1 server=false reason=""`,
		`StaleTodo staletodo.templ:7:1 server=true reason="todo: ctxRead"`,
		`StaleBare stalebare.templ:7:1 server=true reason=""`,
		`Reasoned reasoned.templ:7:1 server=true reason="its view would publish what it renders"`,
		`Home app.templ:34:1 server=false reason=""`,
		`pkgmark.Page pkgmark/page.templ:6:1 server=true reason="todo: ctxRead"`,
		`GoMarked gomarked.go:9:6 server=true reason="answers in Go"`,
		`GoPage gopage.go:8:6 server=false reason=""`,
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("got\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

// Rule "the universal rule": the pages of a tree that are not universal
// and carry no //templstack:server are its violations, in the order of the
// tree's pages: a page whose view stops, with its own stops in source
// order (a call of a component that stops and one of a marked component
// among them), and a page written in Go. Marked pages (on themselves or by
// their package), universal pages, csr=false and ssr=false pages are none.
func TestViolations(t *testing.T) {
	g := NewRun()
	tree, _ := universalTree(t, g)
	abs, _ := filepath.Abs("testdata/universal")
	var got []string
	for _, v := range g.Violations(tree) {
		rel, _ := filepath.Rel(abs, v.File)
		got = append(got, fmt.Sprintf("%s go=%v %s:%d:%d", PageName(v.Page), v.Go, filepath.ToSlash(rel), v.Line, v.Col))
		for _, s := range v.Stops {
			rel, _ := filepath.Rel(abs, s.File)
			got = append(got, fmt.Sprintf("  %s %s:%d:%d %s", s.Class, rel, s.Line, s.Col, s.Text[:min(len(s.Text), 24)]))
		}
	}
	want := []string{
		"universal.Few go=false few.templ:6:1",
		"  packageVar few.templ:7:7 reads greeting, a packag",
		"universal.GoPage go=true gopage.go:8:6",
		"universal.Stops go=false stops.templ:10:1",
		"  stmt stops.templ:11:5 has a {{ }} statement th",
		"  ctxRead stops.templ:12:7 viewer(ctx) reads the re",
		"  packageVar stops.templ:13:7 reads greeting, a packag",
		"  classItem stops.templ:14:13 writes class item map[st",
		"  fail stops.templ:15:3 calls ui.Fail: decide in",
		"  callee stops.templ:16:3 calls Widget, whose body",
		"  serverComponent stops.templ:17:3 calls Secret, which is m",
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("got\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

// A page whose only stops are defects of the view builder is no
// violation: the framework is at fault; with the rule's warnings on, it is
// a warning at the page. A page whose view builder failed where collecting
// finds a construct is a violation of that construct; a verdict's stop
// reads as a Stop where collecting found none.
func TestDefectIsNoViolation(t *testing.T) {
	old := buildPage
	buildPage = func(bb *blockBuilder, h *parser.HTMLTemplate) *blockStop {
		if name := templateName(h); name == "Home" || name == "Few" {
			panic("templgen: a defect")
		}
		return old(bb, h)
	}
	t.Cleanup(func() { buildPage = old })
	g := NewRun()
	g.UniversalRule()
	tree, warns := universalTree(t, g)
	var pages []string
	for _, v := range g.Violations(tree) {
		pages = append(pages, PageName(v.Page))
	}
	if want := "universal.Few universal.GoPage universal.Stops"; strings.Join(pages, " ") != want {
		t.Errorf("violations %q, want %q", pages, want)
	}
	const defect = "the view builder failed here (a defect: please report): templgen: a defect; the page stays on the server until it is fixed"
	var got []string
	for _, w := range warns {
		if strings.Contains(w.Msg, "a defect") {
			got = append(got, fmt.Sprintf("%s:%d:%d %s", filepath.Base(w.File), w.Line, w.Column, w.Msg))
		}
	}
	want := []string{"app.templ:34:1 " + defect}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("warnings\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	v := Verdict{Stop: "reads x, a package variable: the browser has no value for it; use a constant, a parameter or a resource (at few.templ:7:6)", File: "/m/universal/few.templ"}
	if s := verdictStop(v); s.Class != "packageVar" || s.File != "/m/universal/few.templ" || s.Line != 7 || s.Col != 6 {
		t.Errorf("the verdict's stop %+v", s)
	}
}

// Rule "stale marks": with the rule's warnings on, a //templstack:server
// on a page the browser renders as the server does warns at the mark:
// todo: as stale, no reason as one to remove or explain; another reason is
// a choice and does not warn; a package mark warns once over its pages. A
// marked page that still stops does not warn, and the warnings of blocks
// that stop in a layout and an error page stay as they were.
func TestStaleMarks(t *testing.T) {
	_, plain := universalTree(t, NewRun())
	g := NewRun()
	g.UniversalRule()
	_, warns := universalTree(t, g)
	abs, _ := filepath.Abs("testdata/universal")
	var got, blocks []string
	for _, w := range warns {
		rel, _ := filepath.Rel(abs, w.File)
		line := fmt.Sprintf("%s:%d:%d %s", filepath.ToSlash(rel), w.Line, w.Column, w.Msg)
		if strings.HasPrefix(w.Msg, "//templstack:server") {
			got = append(got, line)
		} else {
			blocks = append(blocks, line)
		}
	}
	want := []string{
		"pkgmark/doc.go:4:1 //templstack:server todo: above package pkgmark is stale: the browser renders its pages as the server does; remove the mark",
		"stalebare.templ:6:1 //templstack:server on page universal.StaleBare keeps on the server a page the browser renders as the server does: remove the mark, or write the reason after it",
		"staletodo.templ:6:1 //templstack:server todo: on page universal.StaleTodo is stale: the browser renders the page as the server does; remove the mark",
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("got\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	if len(blocks) != 2 || len(plain) != 2 || blocks[0] != fmt.Sprintf("app.templ:%d:%d %s", plain[0].Line, plain[0].Column, plain[0].Msg) {
		t.Errorf("block warnings %q, without the rule %v", blocks, plain)
	}
}

// A template marked //templstack:server registers no fingerprint of its
// forms, as a page that stops registers none: no block or view copies
// either, and a copy made before the mark is caught at start-up, as of a
// component that is not generated. So marking a page that stops changes no
// generated byte but the comment.
func TestMarkedFormsNotRegistered(t *testing.T) {
	g := NewRun()
	universalTree(t, g)
	files, _, err := g.RootPackage("testdata/universal")
	if err != nil {
		t.Fatal(err)
	}
	forms := string(files[FormsFile])
	for _, name := range []string{"Home", "Browser"} {
		if !strings.Contains(forms, "universal."+name+`"`) {
			t.Errorf("no fingerprint of %s:\n%s", name, forms)
		}
	}
	for _, name := range []string{"Few", "Stops", "StaleTodo", "Marked", "Secret"} {
		if strings.Contains(forms, "universal."+name+`"`) {
			t.Errorf("a fingerprint of %s:\n%s", name, forms)
		}
	}
}

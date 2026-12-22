package templgen

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// A page and its layouts render as one: a key of URL state (Query and
// QueryFlag share it) or of a snapshot that a page declares where a layout
// around it declares it too, each exactly once, is refused at the page's
// declaration, whatever the types, naming the layout's by its package's
// name, also through a component and across packages; so is an error
// page's, which renders in place of a page inside its layouts, also under
// an inner layout, and an inner layout's that the outer one declares, once
// for all its pages. Not refused: URL state and a snapshot of one text,
// storage signals, a declaration that may not run in either (also after a
// return that may run), one key in two sibling pages, a layout a layout
// marked root leaves out, a page marked bare, a layout written in Go, and a
// key a layout declares after its children where the page ends the render;
// an ssr=false page is refused like any other: testdata/keytree.
func TestKeyDeclaredByLayoutAndPage(t *testing.T) {
	g := NewRun()
	for _, sub := range []string{"admin-area", "admin-area/deep", "golayout"} {
		files, _, err := g.Package("testdata/keytree/" + sub)
		if err != nil {
			t.Fatal(err)
		}
		abs, _ := filepath.Abs("testdata/keytree/" + sub)
		if err := g.Provide(abs, files); err != nil {
			t.Fatal(err)
		}
	}
	_, _, err := g.RootPackage("testdata/keytree")
	const (
		at    = " around it declares too (by "
		app   = "internal/templgen/testdata/keytree/app.templ:"
		admin = "internal/templgen/testdata/keytree/admin-area/admin.templ:"
		tail  = "): one render, where the server panics: use another key, or share it through one handle: var H = rx.NewQueryState(KEY, INITIAL) at package level, and H.Use(ctx) in each template"
	)
	flagTail, snapTail := strings.Replace(tail, "NewQueryState(KEY, INITIAL)", "NewQueryFlagState(KEY)", 1), strings.Replace(tail, "NewQueryState", "NewSnapshotState", 1)
	want := []string{
		`admin.templ:16:13: QueryFlag declares the key "page" that the layout keytree.Layout` + at + "Query at " + app + "16:13" + flagTail,
		`dash.templ:11:9: Snapshot declares the key "draft" that the layout keytree.Layout` + at + "Snapshot at " + app + "17:14" + snapTail,
		`dash.templ:12:9: Query declares the key "filter" that the layout admin.Layout` + at + "Query at " + admin + "17:15" + tail,
		`deep.templ:11:14: Snapshot declares the key "draft" that the layout keytree.Layout` + at + "Snapshot at " + app + "17:14" + snapTail,
		`failed.templ:10:9: Query declares the key "filter" that the layout admin.Layout` + at + "Query at " + admin + "17:15" + tail,
		`ends.templ:14:9: Query declares the key "page" that the layout keytree.Layout` + at + "Query at " + app + "16:13" + tail,
		`failed.templ:10:9: Query declares the key "page" that the layout keytree.Layout` + at + "Query at " + app + "16:13" + tail,
		`flag.templ:13:13: QueryFlag declares the key "page" that the layout keytree.Layout` + at + "Query at " + app + "16:13" + flagTail,
		`home.templ:9:9: Query declares the key "page" that the layout keytree.Layout` + at + "Query at " + app + "16:13" + tail,
		`late.templ:9:9: Query declares the key "late" that the layout keytree.Layout` + at + "Query at " + app + "31:11" + tail,
		`off.templ:11:9: Query declares the key "page" that the layout keytree.Layout` + at + "Query at " + app + "16:13" + tail,
		`sorted.templ:7:3: @sorter (its Query) declares the key "sort" that the layout keytree.Layout` + at + "@sorter (its Query) at " + app + "26:5" + tail,
		`typed.templ:9:13: Query declares the key "page" that the layout keytree.Layout` + at + "Query at " + app + "16:13" + tail,
	}
	if err == nil {
		t.Fatalf("no error, want\n%s", strings.Join(want, "\n"))
	}
	if got := listErrors(t, err); strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("got\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

// Two declarations of one key after the same return that may run are
// refused in one body as before: both run, or neither (testdata/keyreturn).
func TestKeyTwiceAfterAReturn(t *testing.T) {
	const want = `page.templ:15:9: Query declares the key "k" a second time in this render (first by Query at 14:9), where the server panics: declare it once and pass the signal, or share it through one handle: var H = rx.NewQueryState(KEY, INITIAL) at package level, and H.Use(ctx) in each template` + "\n"
	if got := errorLines(t, "testdata/keyreturn"); got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
}

// keyTree generates the subdirectories of root, in the order given, then
// root, as `templstack generate` does (the check of a tree is RootPackage's
// alone), and returns the generator, which keeps the keys of each template,
// and the error of root.
func keyTree(t *testing.T, root string, subs ...string) (*Generator, error) {
	t.Helper()
	g := NewRun()
	for _, sub := range subs {
		files, _, err := g.Package(root + "/" + sub)
		if err != nil {
			t.Fatal(err)
		}
		abs, _ := filepath.Abs(root + "/" + sub)
		if err := g.Provide(abs, files); err != nil {
			t.Fatal(err)
		}
	}
	_, _, err := g.RootPackage(root)
	return g, err
}

// treeErrors returns the errors of a tree's check, each "FILE:L:C: MSG"
// with the file from the module's root, without the end of the message that
// all of them share.
func treeErrors(t *testing.T, errs ErrorList) []string {
	t.Helper()
	var out []string
	for _, e := range errs {
		msg, hint, ok := strings.Cut(e.Msg, ": one render, where the server panics: use another key, or ")
		if !ok || !strings.HasPrefix(hint, "share it through one handle: var H = rx.New") {
			t.Fatalf("an error that is not a clash: %v", e)
		}
		out = append(out, fromModuleRoot(e)+": "+msg)
	}
	return out
}

// What the check of a route tree leaves out and what it takes in beyond
// the first fixtures (testdata/keyedge, a root layout that declares "k"
// before its children): a page that declares "k" after a return that may
// run, a page written in Go and one that declares it through a component of
// another package are not refused (the render decides); a csr=false page is
// refused like any; an inner layout's declaration after its children is
// not refused under a page that ends the render, which never reaches it
// (testdata/keyedge/ends); and where three layouts declare "k" each of the
// later two, and the page, is refused, naming the first, the root's, alone.
func TestKeyTreeEdges(t *testing.T) {
	_, err := keyTree(t, "testdata/keyedge", "shared", "ends", "three/deep", "three")
	list, ok := err.(ErrorList)
	if !ok {
		t.Fatalf("error %v is not an ErrorList", err)
	}
	const (
		root = "internal/templgen/testdata/keyedge/"
		then = `" that the layout keyedge.Layout around it declares too (by Query at ` + root + "app.templ:15:10)"
	)
	want := []string{
		root + `csroff.templ:9:9: Query declares the key "k` + then,
		root + `three/deep/layout.templ:13:10: Query declares the key "k` + then,
		root + `three/deep/page.templ:13:10: Query declares the key "k` + then,
		root + `three/layout.templ:13:10: Query declares the key "k` + then,
	}
	if got := treeErrors(t, list); !slices.Equal(got, want) {
		t.Errorf("got\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

// One component that declares three keys is one place: three errors there,
// in one order each time the check runs (the errors of one place are
// sorted by their text). One declaration cannot clash
// with the layouts of two chains: the template that declares it is in one
// chain, and a layout's chain of layouts is the same for all its pages
// (testdata/keyoneplace).
func TestKeyTreeOnePlaceKeepsItsOrder(t *testing.T) {
	g, err := keyTree(t, "testdata/keyoneplace", "inner")
	if _, ok := err.(ErrorList); !ok {
		t.Fatalf("error %v is not an ErrorList", err)
	}
	out, err := routesSource("testdata/keyoneplace")
	if err != nil {
		t.Fatal(err)
	}
	const (
		root = "internal/templgen/testdata/keyoneplace/"
	)
	want := []string{
		root + `inner/page.templ:15:3: @all (its Query) declares the key "a` + `" that the layout keyoneplace.Layout around it declares too (by Query at ` + root + "app.templ:14:10)",
		root + `inner/page.templ:15:3: @all (its Query) declares the key "b` + `" that the layout inner.Layout around it declares too (by Query at ` + root + "inner/layout.templ:13:10)",
		root + `inner/page.templ:15:3: @all (its Query) declares the key "c` + `" that the layout keyoneplace.Layout around it declares too (by Query at ` + root + "app.templ:15:10)",
	}
	for run := range 20 {
		got := treeErrors(t, g.layoutKeys(out.Chains()))
		if !slices.Equal(got, want) {
			t.Fatalf("run %d: got\n%s\nwant\n%s", run, strings.Join(got, "\n"), strings.Join(want, "\n"))
		}
	}
}

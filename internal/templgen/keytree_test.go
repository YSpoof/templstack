package templgen

import (
	"path/filepath"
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
		tail  = "): one render, where the server panics: use another key, or declare it in one of the two"
	)
	want := []string{
		`admin.templ:16:13: QueryFlag declares the key "page" that the layout keytree.Layout` + at + "Query at " + app + "16:13" + tail,
		`dash.templ:11:9: Snapshot declares the key "draft" that the layout keytree.Layout` + at + "Snapshot at " + app + "17:14" + tail,
		`dash.templ:12:9: Query declares the key "filter" that the layout admin.Layout` + at + "Query at " + admin + "17:15" + tail,
		`deep.templ:11:14: Snapshot declares the key "draft" that the layout keytree.Layout` + at + "Snapshot at " + app + "17:14" + tail,
		`failed.templ:10:9: Query declares the key "filter" that the layout admin.Layout` + at + "Query at " + admin + "17:15" + tail,
		`ends.templ:14:9: Query declares the key "page" that the layout keytree.Layout` + at + "Query at " + app + "16:13" + tail,
		`failed.templ:10:9: Query declares the key "page" that the layout keytree.Layout` + at + "Query at " + app + "16:13" + tail,
		`flag.templ:13:13: QueryFlag declares the key "page" that the layout keytree.Layout` + at + "Query at " + app + "16:13" + tail,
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
	const want = `page.templ:15:9: Query declares the key "k" a second time in this render (first by Query at 14:9), where the server panics: declare it once and pass the signal` + "\n"
	if got := errorLines(t, "testdata/keyreturn"); got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
}

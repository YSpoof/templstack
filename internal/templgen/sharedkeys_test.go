package templgen

import (
	"strings"
	"testing"
)

// generateTree generates the package kit, then the route tree root, by one
// run, and returns the root's files, or its error.
func generateTree(t *testing.T, kit, root string) (map[string][]byte, error) {
	t.Helper()
	g := NewRun()
	if _, _, err := g.Package(kit); err != nil {
		t.Fatalf("%s: %v", kit, err)
	}
	files, _, err := g.RootPackage(root)
	return files, err
}

// A layout and its page share a key of URL state (Query and QueryFlag) or
// of a snapshot through one handle of a package of the module (rx.NewQueryState,
// NewQueryFlagState, NewSnapshotState), its Use in each, twice in one body
// too: no error. The server writes a Use the page reads in a statement as
// a render key, templstackref.RenderKey(...); the page's view declares each
// Use from the handle's declaration, with shared true; an error page and an
// ssr=false page under the layout share them alike (testdata/sharedkeys).
func TestSharedKeyThroughOneHandle(t *testing.T) {
	files, err := generateTree(t, "testdata/sharedkit", "testdata/sharedkeys")
	if err != nil {
		t.Fatal(err)
	}
	src := strings.ReplaceAll(string(files["app_templ.go"]), `\"`, `"`)
	for _, want := range []string{
		"templstackref.RenderKey(sharedkit.Q.Use(ctx))",
		`const v_q = $.query(b, ("q"), "t", (""), true, true);`,
		`const v_open = $.queryFlag(b, ("open"), false, true);`,
		`const v_draft = b.snapshot(("draft"), "t", (""), true);`,
		`const v_f1 = $.query(b, ("filter"), "t", (""), false, true);`,
		`const v_f2 = $.query(b, ("filter"), "t", (""), false, true);`,
	} {
		if !strings.Contains(src, want) {
			t.Errorf("no %s in\n%s", want, src)
		}
	}
	if n := strings.Count(src, "RenderKey("); n != 1 {
		t.Errorf("%d RenderKey calls", n)
	}
	// The error page and the ssr=false page share them too: no refusal, and
	// the ssr=false page's view binds its Use as shared.
	for name, want := range map[string]string{
		"failed_templ.go": "sharedkit.Draft.Use(ctx)",
		"tool_templ.go":   `$.query(b, ("q"), "t", (""), false, true)`,
	} {
		if src := strings.ReplaceAll(string(files[name]), `\"`, `"`); !strings.Contains(src, want) {
			t.Errorf("%s: no %s in\n%s", name, want, src)
		}
	}
}

// A handle shares a key only with itself: a layout's handle against a
// page's direct call and a layout's direct call against a page's handle
// are refused as two direct calls are, on an ssr=false page too, the error
// naming the handle as the way to share (testdata/sharedclash; in one body:
// testdata/errors/sharedmixed).
func TestSharedKeyRefusals(t *testing.T) {
	_, err := generateTree(t, "testdata/sharedkit", "testdata/sharedclash")
	const (
		layout = "internal/templgen/testdata/sharedclash/app.templ:"
		tree   = "): one render, where the server panics: use another key, or share it through one handle: var H = rx.%s at package level, and H.Use(ctx) in each template"
	)
	query, snapshot := strings.Replace(tree, "%s", "NewQueryState(KEY, INITIAL)", 1), strings.Replace(tree, "%s", "NewSnapshotState(KEY, INITIAL)", 1)
	want := []string{
		`direct.templ:9:10: Query declares the key "q" that the layout sharedclash.Layout around it declares too (by sharedkit.Q.Use at ` + layout + "13:10" + query,
		`direct.templ:10:14: Snapshot declares the key "draft" that the layout sharedclash.Layout around it declares too (by sharedkit.Draft.Use at ` + layout + "14:14" + snapshot,
		`handle.templ:9:13: sharedkit.Sort.Use declares the key "sort" that the layout sharedclash.Layout around it declares too (by Query at ` + layout + "15:13" + query,
		`tool.templ:10:10: Query declares the key "q" that the layout sharedclash.Layout around it declares too (by sharedkit.Q.Use at ` + layout + "13:10" + query,
	}
	if err == nil {
		t.Fatalf("no error, want\n%s", strings.Join(want, "\n"))
	}
	if got := listErrors(t, err); strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("got\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

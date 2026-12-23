package templgen

import (
	"fmt"
	"maps"
	"path/filepath"
	"slices"
	"testing"
)

// A layout that binds a handle's key to a field, or Sets it, writes the key
// of each template inside it that reads it where the browser does not
// follow it (a render key): the page is rendered again for each change, so
// the write is listed under that template's key (RenderKey.Writes). A page
// that reads the key in markup, and one that does not use the handle, have
// no render key; an inner layout's Set is a write of the page inside it.
// The layouts follow the key, so their frames do not count it. Nothing
// warns, and the writes come in one order (testdata/sharedwarn).
func TestSharedKeyLayoutWrites(t *testing.T) {
	const root = "testdata/sharedwarn"
	g := NewRun()
	if _, _, err := g.Package("testdata/sharedkit"); err != nil {
		t.Fatal(err)
	}
	files, warnings, err := g.Package(root + "/inner")
	if err != nil {
		t.Fatal(err)
	}
	abs, _ := filepath.Abs(root + "/inner")
	if err := g.Provide(abs, files); err != nil {
		t.Fatal(err)
	}
	_, more, err := g.RootPackage(root)
	if err != nil {
		t.Fatal(err)
	}
	for _, w := range append(warnings, more...) {
		t.Errorf("warns: %s", w.Error())
	}
	const pkg = "github.com/yspoof/templstack/internal/templgen/testdata/sharedwarn"
	want := map[string][]string{
		pkg + ".A":          {"app.templ:20:27: Bind(q)"},
		pkg + "/inner.Page": {"app.templ:20:27: Bind(q)", "inner/layout.templ:14:31: q.Set"},
	}
	for run := range 20 {
		got := map[string][]string{}
		for component, keys := range g.RenderKeys() {
			for _, k := range keys {
				if k.InLayout {
					t.Errorf("%s: key %s: no layout's frame counts it", component, k.Key)
				}
				got[component] = append(got[component], writesText(root, k)...)
			}
		}
		if !maps.EqualFunc(got, want, slices.Equal) {
			t.Fatalf("run %d: got %v, want %v", run, got, want)
		}
	}
}

// A page's write of a handle's key that only its layout reads where the
// browser does not follow it renders the page too: it is listed under the
// layout's key, the only render key there is (testdata/layoutread).
func TestPageWritesLayoutKey(t *testing.T) {
	const root = "testdata/layoutread"
	g := NewRun()
	if _, _, err := g.Package("testdata/sharedkit"); err != nil {
		t.Fatal(err)
	}
	if _, _, err := g.RootPackage(root); err != nil {
		t.Fatal(err)
	}
	const pkg = "github.com/yspoof/templstack/internal/templgen/testdata/layoutread"
	keys := g.RenderKeys()
	if len(keys) != 1 || len(keys[pkg+".Layout"]) != 1 || !keys[pkg+".Layout"][0].InLayout {
		t.Fatalf("render keys %v, want the layout's one, which its frame counts", keys)
	}
	if got, want := writesText(root, keys[pkg+".Layout"][0]), []string{"app.templ:35:11: Bind(q)", "app.templ:36:30: q.Set"}; !slices.Equal(got, want) {
		t.Errorf("writes %q, want %q", got, want)
	}
}

// writesText returns the writes of k as FILE:L:C: WRITE, FILE below dir.
func writesText(dir string, k RenderKey) []string {
	abs, _ := filepath.Abs(dir)
	var out []string
	for _, w := range k.Writes {
		file, _ := filepath.Rel(abs, w.File)
		out = append(out, fmt.Sprintf("%s:%d:%d: %s", file, w.Line, w.Col, w.Write))
	}
	return out
}

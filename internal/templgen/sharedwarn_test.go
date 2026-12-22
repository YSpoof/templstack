package templgen

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// A layout that binds a handle's key to a field, or Sets it, warns once for
// each template inside it that reads the key where the browser does not
// follow it (a render key): the address changes, that template is not
// rendered again. A page that reads the key in markup, and one that does
// not use the handle, warn of nothing; an inner layout's Set warns for the
// page inside it. The warnings come in one order each time the tree is
// checked (testdata/sharedwarn).
func TestSharedKeyLayoutEditWarns(t *testing.T) {
	const root = "testdata/sharedwarn"
	g := NewRun()
	if _, _, err := g.Package("testdata/sharedkit"); err != nil {
		t.Fatal(err)
	}
	files, _, err := g.Package(root + "/inner")
	if err != nil {
		t.Fatal(err)
	}
	abs, _ := filepath.Abs(root + "/inner")
	if err := g.Provide(abs, files); err != nil {
		t.Fatal(err)
	}
	_, warnings, err := g.RootPackage(root)
	if err != nil {
		t.Fatal(err)
	}
	const (
		dir  = "internal/templgen/testdata/sharedwarn/"
		bind = `q is bound to a field, and URL state "q" is read by %s, inside this layout, where the browser does not follow it (q.Get(), an argument of helper %s, at %s): typing changes the address but %[1]s is not rendered again, so that read keeps the old value; read it there where the browser follows it (in markup, or inside a block that builds), or submit the field in a GET form (name="q"), which renders the page again`
		set  = `q.Set changes URL state "q", which %s, inside this layout, reads where the browser does not follow it (q.Get(), an argument of helper %s, at %s): the address changes but %[1]s is not rendered again; read it there where the browser follows it (in markup, or inside a block that builds), or link to the address instead (a link, a GET form or ui.Go render the page for it)`
	)
	text := func(format, template, helper, at string) string {
		for _, part := range []string{template, helper, dir + at} {
			format = strings.Replace(format, "%s", part, 1)
		}
		return strings.ReplaceAll(format, "%[1]s", template)
	}
	want := []string{
		dir + "app.templ:20:27: " + text(bind, "inner.Page", "len", "inner/page.templ:14:32"),
		dir + "app.templ:20:27: " + text(bind, "sharedwarn.A", "strings.ToUpper", "a.templ:14:30"),
		dir + "inner/layout.templ:14:31: " + text(set, "inner.Page", "len", "inner/page.templ:14:32"),
	}
	got := func(list ErrorList) []string {
		var out []string
		for _, w := range list {
			if strings.Contains(w.Msg, "inside this layout") {
				out = append(out, fromModuleRoot(w)+": "+w.Msg)
			}
		}
		return out
	}
	if list := got(warnings); !slices.Equal(list, want) {
		t.Fatalf("got\n%s\nwant\n%s", strings.Join(list, "\n"), strings.Join(want, "\n"))
	}
	out, err := routesSource(root)
	if err != nil {
		t.Fatal(err)
	}
	for run := range 20 {
		if list := got(g.handleWarnings(out.Chains())); !slices.Equal(list, want) {
			t.Fatalf("run %d: got\n%s", run, strings.Join(list, "\n"))
		}
	}
}

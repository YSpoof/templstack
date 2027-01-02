package templgen

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// A csr=false page follows its calls into other packages of the module:
// a component that needs the runtime, itself, through a component of its
// own package or of a third package, is an error at the call, naming the
// construct and its place; a component written in Go is refused; one that
// needs nothing, and templ.Raw, pass. The packages of
// testdata/nojsforeign: page calls kit, which calls deep.
func TestNoRuntimeAcrossPackages(t *testing.T) {
	const dir = "testdata/nojsforeign"
	want := []string{
		"page.templ:11:3: csr=false page: calls kit.Counter, which uses State (at internal/templgen/testdata/nojsforeign/kit/kit.templ:18:10): it needs the browser runtime, which this page does not load",
		"page.templ:12:3: csr=false page: calls kit.Card, which uses State (at internal/templgen/testdata/nojsforeign/kit/kit.templ:18:10): it needs the browser runtime, which this page does not load",
		"page.templ:13:3: csr=false page: calls kit.Framed, which calls Badge, which is written in Go and returns templ.Component (at internal/templgen/testdata/nojsforeign/kit/kit.templ:32:4): a page without the runtime cannot check it: write it in the template, or remove csr=false",
		"page.templ:14:3: csr=false page: calls kit.Mounted, which uses on.Mount (at internal/templgen/testdata/nojsforeign/deep/deep.templ:7:7): it needs the browser runtime, which this page does not load",
		"page.templ:15:3: csr=false page: kit.Badge is written in Go and returns templ.Component, which a page without the runtime cannot check: write it in the template, or remove csr=false",
	}
	for _, dirs := range [][]string{{dir + "/page"}, {dir + "/deep", dir + "/kit", dir + "/page"}} {
		g := NewRun()
		var err error
		for _, d := range dirs {
			var files map[string][]byte
			if files, _, err = g.Package(d); err == nil {
				abs, _ := filepath.Abs(d)
				if perr := g.Provide(abs, files); perr != nil {
					t.Fatal(perr)
				}
			}
		}
		got := listErrors(t, err)
		if strings.Join(got, "\n") != strings.Join(want, "\n") {
			t.Errorf("%v: errors\n%s\nwant\n%s", dirs, strings.Join(got, "\n"), strings.Join(want, "\n"))
		}
	}
}

// On a csr=false page a shard whose declaration the generator cannot read
// (built by a call, its options spread) is refused, never passed; a call
// of a Go function that returns a signal, attributes, a handler or a
// component is refused at the call; one that returns a plain value passes.
// The package testdata/nojshidden.
func TestNoRuntimeHiddenConstructs(t *testing.T) {
	_, _, err := New().Package("testdata/nojshidden")
	got := listErrors(t, err)
	want := []string{
		"built.templ:7:3: csr=false page: the options of the shard built cannot be read here: declare it as var built = ui.NewShardN(NAME, fn, options…) so a page without the runtime can be checked",
		"clicker.templ:7:26: csr=false page: clicker is written in Go and returns templ.Attributer, which a page without the runtime cannot check: write it in the template, or remove csr=false",
		"counter.templ:7:10: csr=false page: counter is written in Go and returns rx.Signal[int], which a page without the runtime cannot check: write it in the template, or remove csr=false",
		"gofuncs.templ:9:31: csr=false page: attrs is written in Go and returns templ.Attributes, which a page without the runtime cannot check: write it in the template, or remove csr=false",
		"gofuncs.templ:10:3: csr=false page: badge is written in Go and returns templ.Component, which a page without the runtime cannot check: write it in the template, or remove csr=false",
		"gofuncs.templ:11:26: csr=false page: made is written in Go and returns templ.Attributer, which a page without the runtime cannot check: write it in the template, or remove csr=false",
		"options.templ:7:3: csr=false page: the options of the shard options cannot be read here: declare it as var options = ui.NewShardN(NAME, fn, options…) so a page without the runtime can be checked",
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("errors\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

// A csr=false page is checked for what needs the runtime whatever marks
// it: also in a package marked //templstack:server, outside any route
// tree, whose check of the page modes would refuse the two together
// (testdata/nojsmarked).
func TestNoRuntimeMarkedPackage(t *testing.T) {
	_, _, err := New().Package("testdata/nojsmarked")
	got := listErrors(t, err)
	if len(got) != 1 || !strings.HasPrefix(got[0], "counter.templ:12:10: csr=false page: ") || !strings.Contains(got[0], "State") {
		t.Errorf("errors\n%s\nwant one of State on the csr=false page", strings.Join(got, "\n"))
	}
}

const markedTwiceSource = `//templstack:server the package renders on the server
package marked

import . "github.com/yspoof/templstack/rx"

templ shown() {
	{{ m := State(ctx, 1) }}
	<i>{ m.Get() }</i>
}

//templstack:page csr=false
templ Counter() {
	{{ n := State(ctx, 0) }}
	<p>{ n.Get() }</p>
	@shown()
	@shown()
}
`

// A csr=false page of a package marked //templstack:server reports each
// construct that needs the runtime exactly once, though both the mark and
// the mode lead to the page check (pagecheck.go): its own State, and the
// State of the component it calls twice, once, at its own place.
func TestNoRuntimeMarkedPackageOnce(t *testing.T) {
	dir, err := os.MkdirTemp("testdata", "tmpblocksource")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(dir) })
	if err := os.WriteFile(filepath.Join(dir, "marked.templ"), []byte(markedTwiceSource), 0o666); err != nil {
		t.Fatal(err)
	}
	_, _, err = New().Package(dir)
	got := listErrors(t, err)
	want := []string{
		"marked.templ:7:10: csr=false page: State needs the browser runtime, which this page does not load",
		"marked.templ:13:10: csr=false page: State needs the browser runtime, which this page does not load",
	}
	if !slices.Equal(got, want) {
		t.Errorf("errors\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

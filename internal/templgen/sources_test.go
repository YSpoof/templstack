package templgen

import (
	"go/types"
	"os"
	"path/filepath"
	"testing"

	"github.com/yspoof/templstack/internal/gosrc"
)

// The framework's own packages are refused; its examples and test fixtures
// are applications.
func TestFramework(t *testing.T) {
	for path, want := range map[string]bool{
		"github.com/yspoof/templstack":                                       true,
		"github.com/yspoof/templstack/rx":                                    true,
		"github.com/yspoof/templstack/ui/uitest":                             true,
		"github.com/yspoof/templstack/examples/sharedfuncs/internal/masks":   false,
		"github.com/yspoof/templstack/internal/templgen/testdata/golden/a/b": false,
		"github.com/yspoof/templstack/internal/transpile/testdata":           false,
		"github.com/yspoof/templstackx/masks":                                false,
		"example.com/app/masks":                                              false,
	} {
		if got := framework(path); got != want {
			t.Errorf("framework(%q) = %v, want %v", path, got, want)
		}
	}
}

// The resolver refuses packages of other modules, the standard library's
// among them, and the framework's; it gives a package of the page's module.
func TestSourcesRefuses(t *testing.T) {
	dir, _ := filepath.Abs("testdata/golden/crosspkg")
	generated, err := os.ReadFile(filepath.Join(dir, "page_templ.go.golden"))
	if err != nil {
		t.Fatal(err)
	}
	g := New()
	page, err := g.loader.Load(dir, gosrc.Overlay{Files: map[string][]byte{"page_templ.go": generated}, Skip: IsOutput})
	if err != nil {
		t.Fatal(err)
	}
	resolve := g.sources(moduleRoot(dir))
	imported := map[string]*types.Package{}
	for _, p := range page.Types.Imports() {
		imported[p.Name()] = p
	}
	for _, pkg := range []*types.Package{
		types.NewPackage("strings", "strings"),
		types.NewPackage("github.com/a-h/templ", "templ"),
		imported["rx"],
	} {
		if info, files, err := resolve(pkg); info != nil || files != nil || err != nil {
			t.Errorf("%s: %v, %v, %v; want it refused", pkg.Path(), info, files, err)
		}
	}
	if info, files, err := resolve(imported["masks"]); info == nil || len(files) != 1 || err != nil {
		t.Errorf("masks: %v, %v, %v; want its bodies", info, files, err)
	}
}

// A vendored copy of another module lies under the application's root with
// no go.mod of its own: it is another module, refused; a package of the
// module beside it is given.
func TestSourcesVendored(t *testing.T) {
	dir, _ := filepath.Abs("testdata/vendorapp")
	// The go command finds the vendored package from the main module of the
	// working directory, as from an application's root.
	t.Chdir(dir)
	g := New()
	app, err := g.loader.Load(dir, gosrc.Overlay{})
	if err != nil {
		t.Fatal(err)
	}
	resolve := g.sources(dir)
	for _, p := range app.Types.Imports() {
		info, _, err := resolve(p)
		if got, want := info != nil, p.Path() == "example.com/app/internal/text"; got != want || err != nil {
			t.Errorf("%s: given %v (%v), want %v", p.Path(), got, err, want)
		}
	}
}

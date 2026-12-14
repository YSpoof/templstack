package templgen

import (
	"go/types"
	"slices"
	"testing"
)

// The import closure of a root, across modules, as the type checker gives
// it: the packages of another module (example.org/kit) count like those of
// the application's, and only those the root reaches are listed.
func TestTablePackagesAcrossModules(t *testing.T) {
	pkg := func(path string, imports ...*types.Package) *types.Package {
		p := types.NewPackage(path, path[len(path)-1:])
		p.SetImports(imports)
		return p
	}
	gen := pkg(genPath)
	ui := pkg("github.com/yspoof/templstack/ui")
	gen.SetImports([]*types.Package{ui})
	desktopkit := pkg("example.org/kit/desktopkit", gen)   // another module, imported through shared
	_ = pkg("example.org/kit/mobilekit", gen)              // never imported by the root
	shared := pkg("example.com/app/shared", desktopkit)    // no table of its own
	components := pkg("example.com/app/components", gen)   // a library of the module
	admin := pkg("example.com/app/web/admin", gen, shared) // a route package
	plain := pkg("example.com/app/plain", ui)
	root := pkg("example.com/app/web", gen, admin, components, plain)

	got := tablePackages(root)
	want := []string{"example.com/app/components", "example.com/app/web/admin", "example.org/kit/desktopkit"}
	if !slices.Equal(got, want) {
		t.Errorf("tablePackages = %q, want %q", got, want)
	}
}

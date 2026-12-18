package templgen

import (
	"go/ast"
	"go/types"
	"strings"
)

// frameworkPath is the path of the framework's module.
const frameworkPath = "github.com/yspoof/templstack"

// sources returns the resolver that lets the expressions of a package of
// the module whose root is root call the functions of the other packages of
// that module (transpile.Sources), which the loader checks again with their
// bodies. A package belongs to the module when its import path is the
// module's path or under it, and the nearest go.mod above its directory is
// root's. The packages of other modules, the standard library's, vendored
// and nested modules' among them, are refused: their source and version are
// not the application's, and a nested module is built at the version the
// module requires, not from the source beside it. So are the framework's
// own packages (framework).
func (g *Generator) sources(root string) func(*types.Package) (*types.Info, []*ast.File, error) {
	module := g.moduleSources(root)
	return func(pkg *types.Package) (*types.Info, []*ast.File, error) {
		if framework(pkg.Path()) {
			return nil, nil, nil
		}
		return module(pkg)
	}
}

// moduleSources is sources with the framework's own packages: what the
// generator reads in them is the declaration of a package variable
// (declaring), never a function the translator would call.
func (g *Generator) moduleSources(root string) func(*types.Package) (*types.Info, []*ast.File, error) {
	module, _ := importPath(root)
	return func(pkg *types.Package) (*types.Info, []*ast.File, error) {
		path := pkg.Path()
		if module == "" || path != module && !strings.HasPrefix(path, module+"/") {
			return nil, nil, nil
		}
		if d := g.loader.Dir(pkg); d == "" || moduleRoot(d) != root {
			return nil, nil, nil
		}
		return g.loader.Source(pkg)
	}
}

// framework reports a package of the framework's module that is neither an
// example nor under a testdata directory: the translator maps or refuses
// calls of the framework's functions.
func framework(path string) bool {
	rest := strings.TrimPrefix(path, frameworkPath)
	return inModule(path) && !strings.HasPrefix(rest, "/examples/") && !strings.Contains(rest+"/", "/testdata/")
}

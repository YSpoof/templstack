package templgen

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/yspoof/templstack/internal/gosrc"
)

// scriptKey names the expression table of one generated file in the
// browser: the first 8 hexadecimal digits of the SHA-256 of the package's
// import path, a slash and the template's file name.
func scriptKey(importPath, name string) string {
	return Fingerprint(importPath + "/" + name)
}

// ImportPath returns the import path of the package in dir, from the
// module line of the nearest go.mod at or above it.
func ImportPath(dir string) (string, error) {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return "", err
	}
	for root := abs; ; root = filepath.Dir(root) {
		gomod := filepath.Join(root, "go.mod")
		data, err := gosrc.ReadRegular(gomod)
		switch {
		case err == nil:
			module, err := gosrc.ModulePath(gomod, data)
			if err != nil {
				return "", err
			}
			rel, err := filepath.Rel(root, abs)
			if err != nil || rel == "." {
				return module, err
			}
			return module + "/" + filepath.ToSlash(rel), nil
		case !os.IsNotExist(err):
			return "", err
		case filepath.Dir(root) == root:
			return "", fmt.Errorf("%s: no go.mod in this directory or above", dir)
		}
	}
}

// IsModuleRoot reports whether dir holds a go.mod. A walk over a tree stops
// there: a nested module is not part of the outer one.
func IsModuleRoot(dir string) bool {
	return exists(filepath.Join(dir, "go.mod"))
}

// IsRoot reports whether dir is the root of a route tree: it holds RootFile,
// also as a link, to nothing too, which the command refuses. Every question
// for a root asks here, so that no two answers differ.
func IsRoot(dir string) bool {
	_, err := os.Lstat(filepath.Join(dir, RootFile))
	return err == nil
}

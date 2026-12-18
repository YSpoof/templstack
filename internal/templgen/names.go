package templgen

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/yspoof/templstack/internal/gosrc"
)

// scriptKey names the expression table of one generated file in the
// browser: the first 8 hexadecimal digits of the SHA-256 of the package's
// import path, a slash and the template's file name.
func scriptKey(importPath, name string) string {
	sum := sha256.Sum256([]byte(importPath + "/" + name))
	return hex.EncodeToString(sum[:4])
}

// importPath returns the import path of the package in dir, from the
// module line of the nearest go.mod at or above it.
func importPath(dir string) (string, error) {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return "", err
	}
	for root := abs; ; root = filepath.Dir(root) {
		gomod := filepath.Join(root, "go.mod")
		data, err := gosrc.ReadRegular(gomod)
		switch {
		case err == nil:
			module, err := modulePath(gomod, data)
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

// modulePath returns the path on the module line of the go.mod file gomod,
// which holds data.
func modulePath(gomod string, data []byte) (string, error) {
	for line := range strings.Lines(string(data)) {
		f := strings.Fields(line)
		if len(f) < 2 || f[0] != "module" {
			continue
		}
		if !strings.HasPrefix(f[1], `"`) && !strings.HasPrefix(f[1], "`") {
			return f[1], nil
		}
		// go.mod allows the path in quotes.
		module, err := strconv.Unquote(f[1])
		if err != nil {
			return "", fmt.Errorf("%s: module path %s: %w", gomod, f[1], err)
		}
		return module, nil
	}
	return "", fmt.Errorf("%s: no module line", gomod)
}

// ImportPath returns the import path of the package in dir, from the module
// line of the nearest go.mod at or above it.
func ImportPath(dir string) (string, error) { return importPath(dir) }

// IsModuleRoot reports whether dir holds a go.mod. A walk over a tree stops
// there: a nested module is not part of the outer one.
func IsModuleRoot(dir string) bool {
	return exists(filepath.Join(dir, "go.mod"))
}

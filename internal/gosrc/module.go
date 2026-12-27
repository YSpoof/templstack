package gosrc

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// The module of a directory, read from its go.mod.

// moduleDir returns the directory of the package path when it belongs to
// the module that holds srcDir.
func moduleDir(path, srcDir string) (string, bool) {
	if srcDir == "" {
		return "", false
	}
	root, module := moduleOf(srcDir)
	switch {
	case module == "":
		return "", false
	case path == module:
		return root, true
	case strings.HasPrefix(path, module+"/"):
		dir := filepath.Join(root, filepath.FromSlash(strings.TrimPrefix(path, module+"/")))
		if info, err := os.Stat(dir); err == nil && info.IsDir() {
			return dir, true
		}
	}
	return "", false
}

// moduleOf returns the directory of the nearest go.mod at or above dir and
// its module path, "" when its module line cannot be read; "" for both
// without a go.mod.
func moduleOf(dir string) (root, module string) {
	for d := dir; ; d = filepath.Dir(d) {
		if data, err := ReadRegular(filepath.Join(d, "go.mod")); err == nil {
			module, _ = ModulePath(filepath.Join(d, "go.mod"), data)
			return d, module
		}
		if filepath.Dir(d) == d {
			return "", ""
		}
	}
}

// ModulePath returns the path on the module line of the go.mod file gomod,
// which holds data, or on the line of its own that the block form,
// module ( ... ), gives it.
func ModulePath(gomod string, data []byte) (string, error) {
	block := false
	for line := range strings.Lines(string(data)) {
		line, _, _ = strings.Cut(line, "//")
		f := strings.Fields(line)
		switch {
		case len(f) == 0:
			continue
		case block && f[0] == ")":
			return "", fmt.Errorf("%s: no module line", gomod)
		case block:
		case strings.Join(f, "") == "module(":
			block = true
			continue
		case len(f) > 1 && f[0] == "module":
			f = f[1:]
		default:
			continue
		}
		if !strings.HasPrefix(f[0], `"`) && !strings.HasPrefix(f[0], "`") {
			return f[0], nil
		}
		// go.mod allows the path in quotes.
		module, err := strconv.Unquote(f[0])
		if err != nil {
			return "", fmt.Errorf("%s: module path %s: %w", gomod, f[0], err)
		}
		return module, nil
	}
	return "", fmt.Errorf("%s: no module line", gomod)
}

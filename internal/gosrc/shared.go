package gosrc

import (
	"fmt"
	"go/token"
	"go/types"
	"maps"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
)

// sharedCache keeps the type-checked packages whose files do not change
// while the process runs, the standard library's and the module cache's, for
// every loader of the process. A loader takes a package from it only when
// each import of the package gives, in that loader, the very package the
// cached one was checked with (reusable), so one check never meets two
// copies of a type, whatever module, Provide or SetInclude the loader has.
// A package that fails its check is not kept.
type sharedCache struct {
	mu    sync.Mutex
	slots map[sharedKey]*slot
	base  int // the end of the positions given out by fileSet
}

// process is the cache of every loader NewLoader makes.
var process = &sharedCache{}

// sharedKey names a package and all that decides which of its files are
// checked, but for a loader's include.
type sharedKey struct {
	path, dir string
	build     string // the build context and the version of the Go tree
}

// slot is the place of one package in the cache. Its lock is held while the
// package is checked, after its imports were, so that loaders that need it at
// once check it once and no lock is taken under another slot's.
type slot struct {
	mu  sync.Mutex
	pkg *sharedPackage
}

// sharedPackage is a checked package. Nothing in it changes: go/types allows
// concurrent use of a package once it is checked.
type sharedPackage struct {
	types   *types.Package
	imports map[string]*types.Package // by import path
	deps    []string                  // the directories of imports
	files   []*token.File
}

// ownBase is where the positions of a loader's own files start: above those
// of every shared file, which any loader may add to its file set later.
const ownBase = math.MaxInt/2 + 1

// slot returns the place of the package key names.
func (c *sharedCache) slot(key sharedKey) *slot {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.slots == nil {
		c.slots = map[sharedKey]*slot{}
	}
	if c.slots[key] == nil {
		c.slots[key] = &slot{}
	}
	return c.slots[key]
}

// fileSet returns an empty file set with room for sources at positions that
// no other shared file has.
func (c *sharedCache) fileSet(sources map[string][]byte) *token.FileSet {
	c.mu.Lock()
	defer c.mu.Unlock()
	base := c.base + 1
	c.base = base
	for _, src := range sources {
		c.base += len(src) + 1
	}
	return fileSetAt(base)
}

// fileSetAt returns an empty file set whose first file starts after base.
func fileSetAt(base int) *token.FileSet {
	fset := token.NewFileSet()
	fset.RemoveFile(fset.AddFile("", base, 0))
	return fset
}

// load returns the package kept in s, after a check that is under way.
func (s *slot) load() *sharedPackage {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.pkg
}

// sharedSlot returns the cache's place for the package path in dir, or nil
// when its files may change while the process runs or Provide replaced them.
func (l *Loader) sharedSlot(path, dir string) *slot {
	if _, provided := l.provided[dir]; provided || l.version == "" {
		return nil
	}
	if !within(filepath.Join(l.ctxt.GOROOT, "src"), dir) && !within(moduleCache(), dir) {
		return nil
	}
	c := l.ctxt
	return l.cache.slot(sharedKey{path: path, dir: dir, build: fmt.Sprintf("%q %t", slices.Concat(
		[]string{l.version, c.GOROOT, c.GOOS, c.GOARCH, c.Compiler, c.InstallSuffix},
		[]string{strings.Join(c.BuildTags, ","), strings.Join(c.ToolTags, ","), strings.Join(c.ReleaseTags, ",")}), c.CgoEnabled)})
}

// reusable reports whether the loader would check p, a package in dir, from
// the same files and with the same imported packages. It imports them.
func (im *importer) reusable(p *sharedPackage, dir string) bool {
	if im.include != nil && slices.ContainsFunc(p.files, func(f *token.File) bool { return !im.include(f.Name()) }) {
		return false
	}
	for path, want := range p.imports {
		if got, err := im.ImportFrom(path, dir, 0); err != nil || got != want {
			return false
		}
	}
	return true
}

// allShared reports whether every one of imports is a package of the cache.
func (l *Loader) allShared(imports map[string]*types.Package) bool {
	for pkg := range maps.Values(imports) {
		if pkg != types.Unsafe && !l.shared[pkg] {
			return false
		}
	}
	return true
}

// take makes p, a package of the cache, one the loader imported: its files
// get their positions in the loader's file set.
func (l *Loader) take(p *sharedPackage) (*types.Package, []string, error) {
	l.fset.AddExistingFiles(p.files...)
	l.shared[p.types] = true
	return p.types, p.deps, nil
}

// goVersion returns the version of the Go tree at root, which a tree
// replaced while the process runs changes, or "" for a tree without one: a
// checkout of Go itself, whose files may be edited.
func goVersion(root string) string {
	version, _ := os.ReadFile(filepath.Join(root, "VERSION"))
	return string(version)
}

// moduleCache returns the directory of the module cache, whose files the go
// command makes read-only, or "" when there is no go command to ask.
var moduleCache = sync.OnceValue(func() string {
	out, _ := exec.Command("go", "env", "GOMODCACHE").Output()
	return strings.TrimSpace(string(out))
})

// within reports whether dir is root or below it.
func within(root, dir string) bool {
	rel, err := filepath.Rel(root, dir)
	return err == nil && filepath.IsLocal(rel)
}

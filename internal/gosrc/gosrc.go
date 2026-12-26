// Package gosrc parses and type-checks one directory of Go source, with
// files that are not written yet.
package gosrc

import (
	"errors"
	"fmt"
	"go/ast"
	"go/build"
	"go/parser"
	"go/scanner"
	"go/token"
	"go/types"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
)

// Package is the syntax and type information of one package directory.
type Package struct {
	Fset  *token.FileSet
	Files []*ast.File
	Types *types.Package
	Info  *types.Info
}

// Overlay changes which files are read for one directory, so that a
// package can be checked with files that are not written yet.
type Overlay struct {
	// Files maps a file name in the directory to its content. An entry adds
	// the file, or replaces the file of that name on disk.
	Files map[string][]byte
	// Skip reports whether a Go file on disk is left out. Nil keeps every
	// file. Files in Files are never left out. A loader's Include, when
	// set, decides instead.
	Skip func(name string) bool
}

// Loader type-checks packages and keeps the packages they import, so that
// checking several directories does not check the same imports again.
// Imported packages are read from source, with the build constraints of
// the current platform and without cgo, and with the files that Provide
// gave for their directory. The standard library and the module cache, whose
// files do not change, are checked once for all loaders (sharedCache).
type Loader struct {
	mu       sync.Mutex
	fset     *token.FileSet
	ctxt     build.Context
	packages map[string]*types.Package // imported packages, by directory
	deps     map[string][]string       // the directories each imported package imports
	provided map[string]Overlay        // by absolute directory
	// resolved maps an import, by path and the scope it is resolved in,
	// to its directory, so a package imported again is found in packages
	// without asking go/build or the go command again.
	resolved map[string]string
	scopes   map[string]string // the scope of each importing directory
	failed   map[string]error  // the imports that failed in this check, by resolved's keys
	resolves int               // directory lookups, for the test that pins the cost
	include  func(path string) bool
	sourced  map[string]sourced // Source's results, by directory
	cache    *sharedCache
	version  string                  // of the Go tree, part of the cache's keys
	shared   map[*types.Package]bool // the imported packages that are the cache's
	checked  []string                // the directories of the imports it checked, for tests
}

// sourced is a result of Source: pkg is the package it checked, whose
// objects its info and files name.
type sourced struct {
	pkg   *types.Package
	info  *types.Info
	files []*ast.File
	err   error
}

// buildContext is build.Default with the root of the Go tree: a program built
// with -trimpath has no runtime.GOROOT, and go/build then finds neither the
// standard library nor, with no go command it may ask, the packages of a
// module. The go command on PATH, which a generator's run needs in any case,
// says where its tree is; GOROOT in the environment still wins, as go/build
// reads it itself.
var buildContext = sync.OnceValue(func() build.Context {
	ctxt := build.Default
	if ctxt.GOROOT != "" {
		return ctxt
	}
	if out, err := exec.Command("go", "env", "GOROOT").Output(); err == nil {
		ctxt.GOROOT = strings.TrimSpace(string(out))
	}
	return ctxt
})

// NewLoader returns a loader that imported nothing yet. Imports are
// type-checked from source, so the loader must not outlive a change to them,
// except through Provide.
func NewLoader() *Loader {
	// The build's own cgo setting, as route discovery matches files with
	// build.Default too; files that import "C" are checked with FakeImportC
	// instead of running the cgo tool.
	ctxt := buildContext()
	return &Loader{fset: fileSetAt(ownBase), ctxt: ctxt, packages: map[string]*types.Package{},
		deps: map[string][]string{}, provided: map[string]Overlay{}, resolved: map[string]string{}, scopes: map[string]string{},
		sourced: map[string]sourced{}, cache: process, version: goVersion(ctxt.GOROOT), shared: map[*types.Package]bool{}}
}

// Provide makes every later import of the package in dir read it with
// overlay, and drops the copies the loader imported before of it and of
// every package that imports it, directly or not, and what Source gave for
// them, so no later check sees two versions of one package.
func (l *Loader) Provide(dir string, overlay Overlay) error {
	dir, err := filepath.Abs(dir)
	if err != nil {
		return err
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	l.provided[dir] = overlay
	stale := map[string]bool{dir: true}
	for changed := true; changed; {
		changed = false
		for d, imports := range l.deps {
			if !stale[d] && slices.ContainsFunc(imports, func(i string) bool { return stale[i] }) {
				stale[d], changed = true, true
			}
		}
	}
	for d := range stale {
		delete(l.packages, d)
		delete(l.deps, d)
		delete(l.sourced, d)
	}
	return nil
}

// SetInclude sets which Go files on disk are read, for the checked package
// and for every imported one: include gets the file's path and is asked only
// for non-test files that match the build constraints. It takes the place of
// Overlay.Skip. Nil reads every such file.
func (l *Loader) SetInclude(include func(path string) bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.include = include
}

// Load parses the non-test Go files in dir and type-checks them with a
// loader of its own.
func Load(dir string) (*Package, error) {
	return NewLoader().Load(dir, Overlay{})
}

// Load parses the non-test Go files in dir that match the build
// constraints, changed by overlay, and type-checks them. On failure it
// returns every syntax error as a *scanner.Error and every type error as a
// types.Error, joined with errors.Join, so callers can read each position
// and message. Positions follow line directives.
func (l *Loader) Load(dir string, overlay Overlay) (*Package, error) {
	l.mu.Lock()
	defer l.mu.Unlock()

	dir, err := filepath.Abs(dir)
	if err != nil {
		return nil, err
	}
	return l.check(dir, "", overlay)
}

// Source returns the full type information, function bodies included, and
// the syntax of pkg, a package the loader imported and has not dropped, as
// transpile.Sources takes them: its directory is parsed again, with the
// files Provide gave, and checked with the loader's importer, so every type
// it imports is the one the importing package sees. The result is kept
// until Provide drops the package; pkg may also be the package that check
// made, which its own syntax names (Dir). Errors are reported as Load
// reports them.
func (l *Loader) Source(pkg *types.Package) (*types.Info, []*ast.File, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	dir := l.dirOf(pkg)
	if dir == "" {
		return nil, nil, fmt.Errorf("package %s is not imported", pkg.Path())
	}
	s, ok := l.sourced[dir]
	if !ok {
		p, err := l.check(dir, pkg.Path(), l.provided[dir])
		s = sourced{err: err}
		if err == nil {
			s.pkg, s.info, s.files = p.Types, p.Info, p.Files
		}
		l.sourced[dir] = s
	}
	return s.info, s.files, s.err
}

// check parses and type-checks the files of dir, changed by overlay, with
// full type information, as the package path, or as the package's name
// when path is "". It runs with the loader's lock held.
func (l *Loader) check(dir, path string, overlay Overlay) (*Package, error) {
	l.failed = map[string]error{}
	sources, _, err := l.sources(dir, overlay)
	if err != nil {
		return nil, err
	}

	pkg := &Package{
		Fset: l.fset,
		Info: &types.Info{
			Types:      map[ast.Expr]types.TypeAndValue{},
			Defs:       map[*ast.Ident]types.Object{},
			Uses:       map[*ast.Ident]types.Object{},
			Selections: map[*ast.SelectorExpr]*types.Selection{},
			// The translator looks a shared function's captures up in the
			// scope of the handler (transpile.sameAtUse).
			Scopes: map[ast.Node]*types.Scope{},
		},
	}
	files, errs := parse(l.fset, dir, sources)
	if len(errs) > 0 {
		return nil, errors.Join(errs...)
	}
	if len(files) == 0 {
		return nil, fmt.Errorf("no Go files in %s", dir)
	}
	pkg.Files = files
	config := types.Config{
		Importer:    (*importer)(l),
		Error:       func(err error) { errs = append(errs, err) },
		FakeImportC: true,
	}
	// Check reports every error through config.Error, so its own result,
	// which is only the first of them, is not needed.
	if path == "" {
		path = files[0].Name.Name
	}
	pkg.Types, _ = config.Check(path, l.fset, files, pkg.Info)
	if len(errs) > 0 {
		return nil, errors.Join(errs...)
	}
	return pkg, nil
}

// parse parses sources into fset, in the order of their names.
func parse(fset *token.FileSet, dir string, sources map[string][]byte) ([]*ast.File, []error) {
	var files []*ast.File
	var errs []error
	for _, name := range slices.Sorted(maps.Keys(sources)) {
		file, err := parser.ParseFile(fset, filepath.Join(dir, name), sources[name], parser.ParseComments|parser.SkipObjectResolution)
		var list scanner.ErrorList
		switch {
		case errors.As(err, &list):
			for _, e := range list {
				errs = append(errs, e)
			}
		case err != nil:
			errs = append(errs, err)
		default:
			files = append(files, file)
		}
	}
	return files, errs
}

// sources returns the content of every Go file of dir to check, by file
// name: the files on disk that are not test files, match the build
// constraints and are kept, and the overlay's files. whole reports that
// include and the overlay changed nothing and that no file was left out
// because it could not be read, which may pass.
func (l *Loader) sources(dir string, overlay Overlay) (sources map[string][]byte, whole bool, err error) {
	entries, err := os.ReadDir(dir)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, false, err
	}
	sources, whole = map[string][]byte{}, len(overlay.Files) == 0
	for _, entry := range entries {
		name := entry.Name()
		path := filepath.Join(dir, name)
		if _, replaced := overlay.Files[name]; entry.IsDir() || !isSource(name) || replaced {
			continue
		}
		if Regular(path) != nil {
			whole = false
			continue // a named pipe or a device, which a read might never end
		}
		if ok, err := l.ctxt.MatchFile(dir, name); err != nil || !ok {
			whole = whole && err == nil
			continue // a file the build would leave out, such as //go:build ignore
		}
		switch {
		case l.include != nil && !l.include(path), l.include == nil && overlay.Skip != nil && overlay.Skip(name):
			whole = false
			continue
		}
		src, err := ReadRegular(path)
		if err != nil {
			return nil, false, err
		}
		if !l.ctxt.CgoEnabled && ImportsC(src) {
			continue // go build leaves cgo files out without cgo
		}
		sources[name] = src
	}
	for name, src := range overlay.Files {
		if isSource(name) {
			sources[name] = src
		}
	}
	return sources, whole, nil
}

// ReadRegular reads the file at path, also through a link, when it is a
// regular file: a named pipe or a device, which a read might never end, is
// an error that names it. It is the one read of the files the generator
// walks or names; a walk skips what is no regular file (Regular).
func ReadRegular(path string) ([]byte, error) {
	if err := Regular(path); err != nil {
		return nil, err
	}
	return os.ReadFile(path)
}

// Regular returns an error when the file at path, also through a link, is
// missing or no regular file.
func Regular(path string) error {
	info, err := os.Stat(path)
	if err == nil && !info.Mode().IsRegular() {
		err = fmt.Errorf("%s: not a regular file", path)
	}
	return err
}

func isSource(name string) bool {
	return strings.HasSuffix(name, ".go") && !strings.HasSuffix(name, "_test.go")
}

// importer imports packages from source for the loader's type checks. It
// runs only inside Load and Source, which hold the loader's lock.
type importer Loader

func (im *importer) Import(path string) (*types.Package, error) {
	return im.ImportFrom(path, "", 0)
}

func (im *importer) ImportFrom(path, srcDir string, _ types.ImportMode) (*types.Package, error) {
	if path == "unsafe" {
		return types.Unsafe, nil
	}
	key := path + "\x00" + (*Loader)(im).scope(srcDir)
	if err := im.failed[key]; err != nil {
		return nil, err
	}
	pkg, err := im.find(key, path, srcDir)
	if err != nil {
		im.failed[key] = err
	}
	return pkg, err
}

// find returns the package that path means in srcDir, which key names in
// resolved: the one imported before, or else it imports it.
func (im *importer) find(key, path, srcDir string) (*types.Package, error) {
	l := (*Loader)(im)
	if dir, ok := l.resolved[key]; ok {
		if pkg, ok := l.packages[dir]; ok && pkg != nil {
			return pkg, nil
		}
	}
	l.resolves++
	bp := &build.Package{}
	if dir, ok := moduleDir(path, srcDir); ok {
		// A package of the importing file's own module: go list cannot find
		// a directory without Go files, which a package whose Go is still
		// to be generated is.
		bp.Dir, bp.ImportPath = dir, path
	} else {
		var err error
		if bp, err = l.ctxt.Import(path, srcDir, build.FindOnly); err != nil {
			return nil, err
		}
	}
	l.resolved[key] = bp.Dir
	if pkg, ok := l.packages[bp.Dir]; ok {
		if pkg == nil {
			return nil, fmt.Errorf("import cycle through %s", path)
		}
		return pkg, nil
	}
	l.packages[bp.Dir] = nil // marks the package as being imported
	pkg, deps, err := im.checkImport(bp, path)
	if err != nil {
		delete(l.packages, bp.Dir)
		return nil, err
	}
	l.packages[bp.Dir] = pkg
	l.deps[bp.Dir] = deps
	return pkg, nil
}

// checkImport parses and type-checks the package in bp.Dir, imported as
// path, or takes it from the process's cache. It returns the package and the
// directories of the packages it imports.
func (im *importer) checkImport(bp *build.Package, path string) (*types.Package, []string, error) {
	l := (*Loader)(im)
	slot := l.sharedSlot(bp.ImportPath, bp.Dir)
	if slot != nil {
		if p := slot.load(); p != nil && im.reusable(p, bp.Dir) {
			return l.take(p)
		}
	}
	sources, whole, err := l.sources(bp.Dir, l.provided[bp.Dir])
	if err != nil {
		return nil, nil, err
	}
	fset := l.fset
	if slot != nil {
		fset = l.cache.fileSet(sources)
	}
	files, errs := parse(fset, bp.Dir, sources)
	if len(errs) == 0 && len(files) == 0 {
		errs = append(errs, fmt.Errorf("no Go files in %s", bp.Dir))
	}
	if len(errs) > 0 {
		return nil, nil, fmt.Errorf("importing %s: %w", path, errs[0])
	}
	p := &sharedPackage{}
	var failed error
	p.imports, p.deps, failed = im.importsOf(files, bp.Dir)
	if slot != nil {
		p.files = slices.Collect(fset.Iterate)
		if whole && failed == nil && l.allShared(p.imports) {
			slot.mu.Lock()
			defer slot.mu.Unlock()
			if q := slot.pkg; q != nil && maps.Equal(q.imports, p.imports) {
				return l.take(q) // another loader checked it meanwhile
			}
		} else {
			slot = nil
		}
		l.fset.AddExistingFiles(p.files...)
	}
	// Function bodies do not change what a package exports.
	config := types.Config{Importer: importerFunc(func(path, _ string) (*types.Package, error) {
		if pkg := p.imports[path]; pkg != nil {
			return pkg, nil
		}
		return nil, failed
	}), IgnoreFuncBodies: true, FakeImportC: true}
	l.checked = append(l.checked, bp.Dir)
	if p.types, err = config.Check(bp.ImportPath, l.fset, files, nil); err != nil {
		return nil, nil, fmt.Errorf("importing %s: %w", path, err)
	}
	if slot != nil {
		slot.pkg = p
		l.shared[p.types] = true
	}
	return p.types, p.deps, nil
}

// importsOf imports what files, of the package in dir, import. It returns the
// packages by import path and their directories, which Provide drops
// dependents by, up to the first import that fails.
func (im *importer) importsOf(files []*ast.File, dir string) (map[string]*types.Package, []string, error) {
	imports := map[string]*types.Package{}
	var deps []string
	for _, file := range files {
		for _, spec := range file.Imports {
			path, _ := strconv.Unquote(spec.Path.Value) // the parser accepted it
			if path == "C" || imports[path] != nil {
				continue // the type checker makes up "C" itself
			}
			pkg, err := im.ImportFrom(path, dir, 0)
			if err != nil {
				return imports, deps, err
			}
			imports[path] = pkg
			if pkg != types.Unsafe {
				deps = append(deps, (*Loader)(im).dirOf(pkg))
			}
		}
	}
	return imports, deps, nil
}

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
// its module path, or "" for both.
func moduleOf(dir string) (root, module string) {
	for d := dir; ; d = filepath.Dir(d) {
		if data, err := ReadRegular(filepath.Join(d, "go.mod")); err == nil {
			return d, modulePath(data)
		}
		if filepath.Dir(d) == d {
			return "", ""
		}
	}
}

// modulePath returns the path on the module line of a go.mod, which may be
// quoted, or "".
func modulePath(gomod []byte) string {
	for line := range strings.Lines(string(gomod)) {
		f := strings.Fields(line)
		if len(f) < 2 || f[0] != "module" {
			continue
		}
		if path, err := strconv.Unquote(f[1]); err == nil {
			return path
		}
		return f[1]
	}
	return ""
}

// importerFunc adapts a function to types.ImporterFrom.
type importerFunc func(path, dir string) (*types.Package, error)

func (f importerFunc) Import(path string) (*types.Package, error) { return f(path, "") }

func (f importerFunc) ImportFrom(path, dir string, _ types.ImportMode) (*types.Package, error) {
	return f(path, dir)
}

// Dir returns the directory of pkg, a package the loader imported and has
// not dropped, or "". The package Source checked again counts as the
// imported one: a function of its own package that its syntax calls is of
// that package, not of the imported one.
func (l *Loader) Dir(pkg *types.Package) string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.dirOf(pkg)
}

// dirOf returns the directory of an imported package, or of one Source
// checked.
func (l *Loader) dirOf(pkg *types.Package) string {
	for dir, p := range l.packages {
		if p == pkg {
			return dir
		}
	}
	for dir, s := range l.sourced {
		if s.pkg != nil && s.pkg == pkg {
			return dir
		}
	}
	return ""
}

// scope names where an import from srcDir is resolved: the standard
// library, whose vendored packages differ from the modules' copies of the
// same path, or the module that holds srcDir.
func (l *Loader) scope(srcDir string) string {
	if scope, ok := l.scopes[srcDir]; ok {
		return scope
	}
	scope := "std"
	if !within(filepath.Join(l.ctxt.GOROOT, "src"), srcDir) {
		scope, _ = moduleOf(srcDir)
	}
	l.scopes[srcDir] = scope
	return scope
}

// ImportsC reports whether the Go source src imports "C", which makes it a
// cgo file.
func ImportsC(src []byte) bool {
	f, err := parser.ParseFile(token.NewFileSet(), "", src, parser.ImportsOnly)
	if err != nil {
		return false
	}
	return slices.ContainsFunc(f.Imports, func(spec *ast.ImportSpec) bool { return spec.Path.Value == `"C"` })
}

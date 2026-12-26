package gosrc

import (
	"errors"
	"go/types"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
)

// loaderOf returns a loader that shares c only, so that a test counts the
// checks of its own loaders.
func loaderOf(c *sharedCache) *Loader {
	l := NewLoader()
	l.cache = c
	return l
}

// loadSource checks src as the one file of a package that is not on disk.
func loadSource(l *Loader, name, src string) (*Package, error) {
	return l.Load(filepath.Join("testdata", "shared", name), Overlay{Files: map[string][]byte{name + ".go": []byte("package " + name + "\n\n" + src)}})
}

func mustLoad(t *testing.T, l *Loader, name, src string) *Package {
	t.Helper()
	pkg, err := loadSource(l, name, src)
	if err != nil {
		t.Fatal(err)
	}
	return pkg
}

// imported returns the package at path among everything pkg imports.
func imported(t *testing.T, pkg *types.Package, path string) *types.Package {
	t.Helper()
	seen := map[*types.Package]bool{}
	var found *types.Package
	var walk func(*types.Package)
	walk = func(p *types.Package) {
		if seen[p] {
			return
		}
		seen[p] = true
		if p.Path() == path {
			if found != nil && found != p {
				t.Errorf("two copies of %s in one check", path)
			}
			found = p
		}
		for _, i := range p.Imports() {
			walk(i)
		}
	}
	walk(pkg)
	if found == nil {
		t.Fatalf("%s is not imported", path)
	}
	return found
}

// writeModule writes a module of one package lib in a new directory and
// returns the directory of lib.
func writeModule(t *testing.T, src string) string {
	t.Helper()
	root := t.TempDir()
	lib := filepath.Join(root, "lib")
	if err := os.Mkdir(lib, 0o755); err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(root, "go.mod"), "module example.test/app\n\ngo 1.27\n")
	writeFile(t, filepath.Join(lib, "lib.go"), src)
	return lib
}

func writeFile(t *testing.T, path, src string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
}

const (
	one = "import (\n\t\"context\"\n\t\"io\"\n\n\t\"github.com/a-h/templ\"\n)\n\nvar C templ.Component = templ.ComponentFunc(func(ctx context.Context, w io.Writer) error { return nil })\n"
	two = "import (\n\t\"context\"\n\t\"os\"\n\n\t\"github.com/a-h/templ\"\n)\n\nfunc F(c templ.Component) error { return c.Render(context.Background(), os.Stdout) }\n"
)

// A second loader checks no package of the standard library or the module
// cache again, and each result sees one copy of every type.
func TestSharedImports(t *testing.T) {
	cache := &sharedCache{}
	first, second := loaderOf(cache), loaderOf(cache)
	a := mustLoad(t, first, "one", one)
	if len(first.checked) < 10 {
		t.Fatalf("the first loader checked %d imports", len(first.checked))
	}
	b := mustLoad(t, second, "two", two)
	if len(second.checked) > 0 {
		t.Errorf("the second loader checked again: %v", second.checked)
	}
	for _, pkg := range []*Package{a, b} {
		templ, context := imported(t, pkg.Types, "github.com/a-h/templ"), imported(t, pkg.Types, "context")
		component := templ.Scope().Lookup("Component").Type()
		if !types.AssignableTo(templ.Scope().Lookup("ComponentFunc").Type(), component) {
			t.Error("templ.ComponentFunc is not a templ.Component")
		}
		render := component.Underlying().(*types.Interface).Method(0).Signature()
		if got := render.Params().At(0).Type(); got != context.Scope().Lookup("Context").Type() {
			t.Errorf("Render takes %v of another context package", got)
		}
	}
	templ := imported(t, b.Types, "github.com/a-h/templ")
	if templ != imported(t, a.Types, "github.com/a-h/templ") {
		t.Error("the loaders have different copies of templ")
	}
	if pos := b.Fset.Position(templ.Scope().Lookup("Component").Pos()); filepath.Dir(pos.Filename) != second.Dir(templ) || pos.Line == 0 {
		t.Errorf("Component is at %v, want a file of %s", pos, second.Dir(templ))
	}
	if info, files, err := second.Source(templ); err != nil || len(info.Defs) == 0 || len(files) == 0 {
		t.Errorf("Source of a shared package: %d files, %v", len(files), err)
	}
}

// A package of the main module is read from disk by every loader.
func TestSharedKeepsNoModulePackage(t *testing.T) {
	lib := writeModule(t, "package lib\n\nimport \"io\"\n\nvar V io.Reader\n")
	user := filepath.Join(filepath.Dir(lib), "user")
	overlay := Overlay{Files: map[string][]byte{"user.go": []byte("package user\n\nimport \"example.test/app/lib\"\n\nvar U = lib.V\n")}}
	cache := &sharedCache{}
	typeOfU := func(l *Loader) string {
		t.Helper()
		pkg, err := l.Load(user, overlay)
		if err != nil {
			t.Fatal(err)
		}
		return pkg.Types.Scope().Lookup("U").Type().String()
	}
	if got := typeOfU(loaderOf(cache)); got != "io.Reader" {
		t.Fatalf("U is %s", got)
	}
	writeFile(t, filepath.Join(lib, "lib.go"), "package lib\n\nimport \"io\"\n\nvar V io.Writer\n")
	l := loaderOf(cache)
	if got := typeOfU(l); got != "io.Writer" {
		t.Errorf("after the change on disk U is %s, want io.Writer", got)
	}
	if !slices.Equal(l.checked, []string{lib}) {
		t.Errorf("checked %v, want %s only", l.checked, lib)
	}
	if err := l.Provide(lib, Overlay{Files: map[string][]byte{"lib.go": []byte("package lib\n\nvar V int\n")}}); err != nil {
		t.Fatal(err)
	}
	if got := typeOfU(l); got != "int" {
		t.Errorf("with the provided file U is %s, want int", got)
	}
	if got := typeOfU(loaderOf(cache)); got != "io.Writer" {
		t.Errorf("another loader sees the provided file: U is %s", got)
	}
}

// A loader whose include or Provide changes a shared package checks that
// package and its importers itself, and leaves the cache as it is.
func TestSharedNotForChangedFiles(t *testing.T) {
	const src = "import (\n\t\"errors\"\n\t\"io\"\n)\n\nvar E = errors.New(\"\")\n\nvar R io.Reader\n"
	errorsDir := filepath.Join(buildContext().GOROOT, "src", "errors")
	added := Overlay{Files: map[string][]byte{"added.go": []byte("package errors\n\nconst Added = 1\n")}}
	for name, change := range map[string]func(*Loader) error{
		"include": func(l *Loader) error {
			l.SetInclude(func(path string) bool { return path != filepath.Join(errorsDir, "join.go") })
			return nil
		},
		"provide": func(l *Loader) error { return l.Provide(errorsDir, added) },
	} {
		for _, warm := range []bool{false, true} {
			cache := &sharedCache{}
			if warm {
				mustLoad(t, loaderOf(cache), "one", src)
			}
			changed := loaderOf(cache)
			if err := change(changed); err != nil {
				t.Fatal(err)
			}
			pkg := mustLoad(t, changed, "one", src)
			scope := imported(t, pkg.Types, "errors").Scope()
			if name == "include" && scope.Lookup("Join") != nil || name == "provide" && scope.Lookup("Added") == nil {
				t.Errorf("%s, warm %t: the change is not seen", name, warm)
			}
			if !slices.Contains(changed.checked, filepath.Join(filepath.Dir(errorsDir), "io")) {
				t.Errorf("%s, warm %t: io, which imports errors, was not checked again", name, warm)
			}
			after := imported(t, mustLoad(t, loaderOf(cache), "one", src).Types, "errors").Scope()
			if after.Lookup("Join") == nil || after.Lookup("Added") != nil {
				t.Errorf("%s, warm %t: the cache holds the changed package", name, warm)
			}
		}
	}
}

// Another build context has packages of its own.
func TestSharedByBuildContext(t *testing.T) {
	cache := &sharedCache{}
	const src = "import \"path/filepath\"\n\nconst S = filepath.Separator\n"
	mustLoad(t, loaderOf(cache), "one", src)
	windows := loaderOf(cache)
	windows.ctxt.GOOS = "windows"
	if got := mustLoad(t, windows, "one", src).Types.Scope().Lookup("S").(*types.Const).Val().String(); got != "92" {
		t.Errorf("the separator for windows is %s, want 92", got)
	}
}

// An import that fails is an error for every loader, and does not keep the
// next one from importing the package.
func TestSharedErrors(t *testing.T) {
	cache := &sharedCache{}
	errorsDir := filepath.Join(buildContext().GOROOT, "src", "errors")
	const src = "import \"io\"\n\nvar R io.Reader\n"
	for range 2 {
		broken := loaderOf(cache)
		if err := broken.Provide(errorsDir, Overlay{Files: map[string][]byte{"errors.go": []byte("package errors\n\nvar V missing\n")}}); err != nil {
			t.Fatal(err)
		}
		if _, err := loadSource(broken, "one", src); err == nil || !strings.Contains(err.Error(), "undefined: missing") {
			t.Errorf("with a broken import: %v, want undefined: missing", err)
		}
	}
	mustLoad(t, loaderOf(cache), "one", src)
}

// Loaders that need the same packages at once check each of them once.
func TestSharedInParallel(t *testing.T) {
	cache := &sharedCache{}
	loaders := make([]*Loader, 8)
	var wg sync.WaitGroup
	for i := range loaders {
		loaders[i] = loaderOf(cache)
		wg.Go(func() {
			name, src := "one", one
			if i%2 == 1 {
				name, src = "two", two
			}
			pkg, err := loadSource(loaders[i], name, src)
			if err != nil {
				t.Error(err)
				return
			}
			for _, p := range pkg.Types.Imports() {
				for _, n := range p.Scope().Names() {
					types.NewMethodSet(types.NewPointer(p.Scope().Lookup(n).Type()))
				}
			}
		})
	}
	wg.Wait()
	checks := map[string]int{}
	for _, l := range loaders {
		for _, dir := range l.checked {
			if checks[dir]++; checks[dir] == 2 {
				t.Errorf("%s was checked again", dir)
			}
		}
	}
	if len(checks) == 0 {
		t.Error("no import was checked")
	}
}

// A file that cannot be read for a moment is left out of that loader's
// package only: the cache does not keep a package without it.
func TestSharedNotWithoutAFile(t *testing.T) {
	for name, hide := range map[string]func(t *testing.T, path string) (restore func() error){
		"stat": func(t *testing.T, path string) func() error {
			if err := errors.Join(os.Rename(path, path+".aside"), os.Symlink(path+".aside.missing", path)); err != nil {
				t.Fatal(err)
			}
			return func() error { return os.Rename(path+".aside", path) }
		},
		"open": func(t *testing.T, path string) func() error {
			if os.Getuid() == 0 {
				t.Skip("root reads every file")
			}
			if err := os.Chmod(path, 0); err != nil {
				t.Fatal(err)
			}
			return func() error { return os.Chmod(path, 0o644) }
		},
	} {
		t.Run(name, func(t *testing.T) {
			root := t.TempDir()
			lib := filepath.Join(root, "src", "lib")
			if err := os.MkdirAll(lib, 0o755); err != nil {
				t.Fatal(err)
			}
			writeFile(t, filepath.Join(lib, "lib.go"), "package lib\n\ntype T struct{}\n")
			method := filepath.Join(lib, "string.go")
			writeFile(t, method, "package lib\n\nfunc (T) String() string { return \"\" }\n")
			cache := &sharedCache{}
			methods := func() (int, *Loader) {
				t.Helper()
				l := loaderOf(cache)
				l.ctxt.GOROOT, l.version = root, "test"
				pkg := mustLoad(t, l, "one", "import \"lib\"\n\nvar V lib.T\n")
				return types.NewMethodSet(pkg.Types.Scope().Lookup("V").Type()).Len(), l
			}
			restore := hide(t, method)
			if n, _ := methods(); n != 0 {
				t.Fatalf("%d methods without the file", n)
			}
			if err := restore(); err != nil {
				t.Fatal(err)
			}
			for i, checks := range []int{1, 0} {
				if n, l := methods(); n != 1 || len(l.checked) != checks {
					t.Errorf("load %d with the file: %d methods and %d checks, want 1 and %d", i+1, n, len(l.checked), checks)
				}
			}
		})
	}
}

// An import that fails is tried once in one check, however many cached
// packages lead to it, and again in the next check.
func TestSharedFailsOnce(t *testing.T) {
	cache := &sharedCache{}
	const src = "import \"bufio\"\n\nvar R *bufio.Reader\n"
	mustLoad(t, loaderOf(cache), "one", src)
	l := loaderOf(cache)
	errorsDir := filepath.Join(buildContext().GOROOT, "src", "errors")
	if err := l.Provide(errorsDir, Overlay{Files: map[string][]byte{"errors.go": []byte("package errors\n\nvar V missing\n")}}); err != nil {
		t.Fatal(err)
	}
	if _, err := loadSource(l, "one", src); err == nil || !strings.Contains(err.Error(), "undefined: missing") {
		t.Errorf("with a broken import: %v, want undefined: missing", err)
	}
	if l.resolves > len(l.resolved) {
		t.Errorf("%d directory lookups for %d imports", l.resolves, len(l.resolved))
	}
	if err := l.Provide(errorsDir, Overlay{}); err != nil {
		t.Fatal(err)
	}
	mustLoad(t, l, "one", src)
}

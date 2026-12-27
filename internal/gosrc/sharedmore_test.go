package gosrc

import (
	"go/build"
	"go/constant"
	"go/types"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// standInCache makes a new directory the module cache for this test and
// returns it.
func standInCache(t *testing.T) string {
	t.Helper()
	root, previous := t.TempDir(), moduleCache
	moduleCache = func() string { return root }
	t.Cleanup(func() { moduleCache = previous })
	return root
}

// writeTree writes files, by their slash-separated path below root.
func writeTree(t *testing.T, root string, files map[string]string) {
	t.Helper()
	for name, src := range files {
		path := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		writeFile(t, path, src)
	}
}

// loadAt checks src as the one file of a package in dir that is not on disk.
func loadAt(l *Loader, dir, src string) (*Package, error) {
	return l.Load(dir, Overlay{Files: map[string][]byte{"user.go": []byte("package user\n\n" + src)}})
}

func mustLoadAt(t *testing.T, l *Loader, dir, src string) *Package {
	t.Helper()
	pkg, err := loadAt(l, dir, src)
	if err != nil {
		t.Fatal(err)
	}
	return pkg
}

// appLoader returns a loader that resolves imports as the module in app does.
func appLoader(c *sharedCache, app string) *Loader {
	l := loaderOf(c)
	l.ctxt.Dir = app
	return l
}

func stringConst(pkg *Package, name string) string {
	return constant.StringVal(pkg.Types.Scope().Lookup(name).(*types.Const).Val())
}

// With a Go tree that has no VERSION file, no package is reused, not one of
// the module cache either.
func TestSharedNotWithoutVersion(t *testing.T) {
	for name, hasVersion := range map[string]bool{"with VERSION": true, "without VERSION": false} {
		t.Run(name, func(t *testing.T) {
			goroot, modules, previous := t.TempDir(), standInCache(t), buildContext
			buildContext = func() build.Context {
				ctxt := previous()
				ctxt.GOROOT = goroot
				return ctxt
			}
			t.Cleanup(func() { buildContext = previous })
			writeTree(t, goroot, map[string]string{"src/tree/tree.go": "package tree\n\ntype T struct{}\n"})
			if hasVersion {
				writeTree(t, goroot, map[string]string{"VERSION": "go1.27\n"})
			}
			writeTree(t, modules, map[string]string{
				"dep@v1.0.0/go.mod":     "module example.test/dep\n",
				"dep@v1.0.0/lib/lib.go": "package lib\n\ntype T struct{}\n",
			})
			const src = "import (\n\t\"example.test/dep/lib\"\n\t\"tree\"\n)\n\nvar V lib.T\n\nvar W tree.T\n"
			user := filepath.Join(modules, "dep@v1.0.0", "user")
			all := []string{filepath.Join(modules, "dep@v1.0.0", "lib"), filepath.Join(goroot, "src", "tree")}
			cache := &sharedCache{}
			for load, want := range [][]string{all, all} {
				if hasVersion && load > 0 {
					want = nil
				}
				l := loaderOf(cache)
				mustLoadAt(t, l, user, src)
				if !slices.Equal(l.checked, want) {
					t.Errorf("load %d checked %v, want %v", load+1, l.checked, want)
				}
			}
		})
	}
}

// A module replaced by a directory outside the module cache is checked by
// every loader.
func TestSharedNotForReplacedDirectory(t *testing.T) {
	root := t.TempDir()
	writeTree(t, root, map[string]string{
		"app/go.mod": "module example.test/app\n\ngo 1.27\n\nrequire example.test/dep v1.0.0\n\nreplace example.test/dep => ../dep\n",
		"dep/go.mod": "module example.test/dep\n\ngo 1.27\n",
		"dep/dep.go": "package dep\n\nconst V = \"before\"\n",
	})
	app, dep := filepath.Join(root, "app"), filepath.Join(root, "dep")
	const src = "import \"example.test/dep\"\n\nconst U = dep.V\n"
	cache := &sharedCache{}
	for _, want := range []string{"before", "after"} {
		writeFile(t, filepath.Join(dep, "dep.go"), "package dep\n\nconst V = \""+want+"\"\n")
		l := appLoader(cache, app)
		if got := stringConst(mustLoadAt(t, l, filepath.Join(app, "user"), src), "U"); got != want {
			t.Errorf("U is %q, want %q", got, want)
		}
		if !slices.Equal(l.checked, []string{dep}) {
			t.Errorf("%s: checked %v, want %s", want, l.checked, dep)
		}
	}
}

// A load that resolves an import of a cached package to another version
// checks the package anew, and sees the types of that version only.
func TestSharedResolvesAnew(t *testing.T) {
	modules := standInCache(t)
	writeTree(t, modules, map[string]string{
		"dep@v1.0.0/go.mod": "module example.test/dep\n\ngo 1.27\n",
		"dep@v1.0.0/dep.go": "package dep\n\ntype T struct{}\n\nfunc (T) Old() {}\n",
		"dep@v1.1.0/go.mod": "module example.test/dep\n\ngo 1.27\n",
		"dep@v1.1.0/dep.go": "package dep\n\ntype T struct{}\n\nfunc (T) New() {}\n",
		"lib@v1.0.0/go.mod": "module example.test/lib\n\ngo 1.27\n\nrequire example.test/dep v1.0.0\n",
		"lib@v1.0.0/lib.go": "package lib\n\nimport \"example.test/dep\"\n\nfunc Make() dep.T { return dep.T{} }\n",
	})
	lib := filepath.Join(modules, "lib@v1.0.0")
	const src = "import (\n\t\"example.test/dep\"\n\t\"example.test/lib\"\n)\n\nvar V dep.T = lib.Make()\n"
	cache := &sharedCache{}
	for _, c := range []struct{ version, method string }{{"v1.0.0", "Old"}, {"v1.1.0", "New"}} {
		app, dep := t.TempDir(), filepath.Join(modules, "dep@"+c.version)
		writeTree(t, app, map[string]string{"go.mod": "module example.test/app\n\ngo 1.27\n\n" +
			"require (\n\texample.test/dep " + c.version + "\n\texample.test/lib v1.0.0\n)\n\n" +
			"replace (\n\texample.test/dep => " + dep + "\n\texample.test/lib => " + lib + "\n)\n"})
		l := appLoader(cache, app)
		pkg := mustLoadAt(t, l, filepath.Join(app, "user"), src)
		imported(t, pkg.Types, "example.test/dep") // fails on two copies
		methods := types.NewMethodSet(pkg.Types.Scope().Lookup("V").Type())
		if methods.Len() != 1 || methods.At(0).Obj().Name() != c.method {
			t.Errorf("%s: V has the methods %v, want %s", c.version, methods, c.method)
		}
		if !slices.Equal(l.checked, []string{dep, lib}) {
			t.Errorf("%s: checked %v, want %s and %s", c.version, l.checked, dep, lib)
		}
	}
}

// A package of the module cache that fails its check is not kept: once it is
// repaired, the same loader and another one see it.
func TestSharedKeepsNoFailedPackage(t *testing.T) {
	modules := standInCache(t)
	writeTree(t, modules, map[string]string{
		"dep@v1.0.0/go.mod":     "module example.test/dep\n",
		"dep@v1.0.0/lib/lib.go": "package lib\n\nvar V missing\n",
	})
	user := filepath.Join(modules, "dep@v1.0.0", "user")
	const src = "import \"example.test/dep/lib\"\n\nvar U = lib.V\n"
	cache := &sharedCache{}
	first := loaderOf(cache)
	if _, err := loadAt(first, user, src); err == nil || !strings.Contains(err.Error(), "undefined: missing") {
		t.Fatalf("with a broken import: %v, want undefined: missing", err)
	}
	writeFile(t, filepath.Join(modules, "dep@v1.0.0", "lib", "lib.go"), "package lib\n\nvar V int\n")
	for i, l := range []*Loader{first, loaderOf(cache)} {
		if got := mustLoadAt(t, l, user, src).Types.Scope().Lookup("U").Type().String(); got != "int" {
			t.Errorf("load %d after the repair: U is %s, want int", i+1, got)
		}
	}
}

// Loaders that differ in a build tag or in cgo do not share a package whose
// files differ by it.
func TestSharedByTagsAndCgo(t *testing.T) {
	modules := standInCache(t)
	writeTree(t, modules, map[string]string{
		"dep@v1.0.0/go.mod":         "module example.test/dep\n",
		"dep@v1.0.0/lib/plain.go":   "//go:build !special\n\npackage lib\n\nconst Tag = \"plain\"\n",
		"dep@v1.0.0/lib/special.go": "//go:build special\n\npackage lib\n\nconst Tag = \"special\"\n",
		"dep@v1.0.0/lib/cgo.go":     "//go:build cgo\n\npackage lib\n\nconst Cgo = \"cgo\"\n",
		"dep@v1.0.0/lib/nocgo.go":   "//go:build !cgo\n\npackage lib\n\nconst Cgo = \"nocgo\"\n",
	})
	const src = "import \"example.test/dep/lib\"\n\nconst Tag, Cgo = lib.Tag, lib.Cgo\n"
	cache := &sharedCache{}
	// Each context after the first differs from it in one thing only.
	for _, c := range []struct {
		tags []string
		cgo  bool
		want string
	}{
		{nil, false, "plain nocgo"},
		{[]string{"special"}, false, "special nocgo"},
		{nil, true, "plain cgo"},
	} {
		l := loaderOf(cache)
		l.ctxt.BuildTags, l.ctxt.CgoEnabled = c.tags, c.cgo
		pkg := mustLoadAt(t, l, filepath.Join(modules, "dep@v1.0.0", "user"), src)
		if got := stringConst(pkg, "Tag") + " " + stringConst(pkg, "Cgo"); got != c.want {
			t.Errorf("tags %v, cgo %t: %s, want %s", c.tags, c.cgo, got, c.want)
		}
	}
}

const sameResult = `package lib

import (
	"context"
	"io"
	"sync"
)

const Max = 1 << 20

var Default *Set[string]

type Set[T comparable] struct{ m map[T]bool }

func (s *Set[T]) Add(v T) {}

func (s Set[T]) Len() int { return len(s.m) }

type Ints = Set[int]

func New[T comparable](v ...T) *Set[T] { return nil }

type Reader interface {
	io.ReadCloser
	Reset(context.Context) error
}

type inner struct{ sync.Mutex }

func (inner) Name() string { return "" }

type Box struct {
	inner
	*Ints
	W io.Writer
}

func (*Box) Put(Reader) {}
`

// exports lists what a caller reads of pkg: each exported name with its type,
// value and position, and the method sets of Box and Reader.
func exports(loaded *Package, pkg *types.Package) []string {
	var list []string
	add := func(what string, obj types.Object) {
		list = append(list, what+" at "+loaded.Fset.Position(obj.Pos()).String())
	}
	for _, name := range pkg.Scope().Names() {
		obj := pkg.Scope().Lookup(name)
		if !obj.Exported() {
			continue
		}
		what := types.ObjectString(obj, nil)
		switch o := obj.(type) {
		case *types.Const:
			what += " = " + o.Val().ExactString()
		case *types.TypeName:
			what += ", underlying " + o.Type().Underlying().String()
		}
		add(what, obj)
	}
	for _, name := range []string{"Box", "Reader"} {
		named := pkg.Scope().Lookup(name).Type()
		for _, typ := range []types.Type{named, types.NewPointer(named)} {
			for method := range types.NewMethodSet(typ).Methods() {
				add(typ.String()+": "+method.String(), method.Obj())
			}
		}
	}
	return list
}

// What a caller reads of a package is the same whether the loader took it
// from the cache or checked it itself.
func TestSharedSameResult(t *testing.T) {
	modules := standInCache(t)
	writeTree(t, modules, map[string]string{
		"dep@v1.0.0/go.mod":     "module example.test/dep\n",
		"dep@v1.0.0/lib/lib.go": sameResult,
	})
	user := filepath.Join(modules, "dep@v1.0.0", "user")
	const src = "import \"example.test/dep/lib\"\n\nvar B lib.Box\n"
	read := func(l *Loader) []string {
		t.Helper()
		pkg := mustLoadAt(t, l, user, src)
		return exports(pkg, imported(t, pkg.Types, "example.test/dep/lib"))
	}
	cache := &sharedCache{}
	mustLoadAt(t, loaderOf(cache), user, src)
	warm, private := loaderOf(cache), loaderOf(&sharedCache{})
	got, want := read(warm), read(private)
	if len(warm.checked) > 0 || len(private.checked) == 0 {
		t.Fatalf("checked %v with the warm cache and %v with an empty one", warm.checked, private.checked)
	}
	if !slices.Equal(got, want) {
		t.Errorf("from the cache:\n%s\nchecked anew:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

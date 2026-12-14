package ui

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// typeBuilders are the reflect functions that make a new type. The runtime
// keeps every type it makes for ever, so a type built from what a request
// carries is memory a client can claim without bound.
var typeBuilders = map[string]bool{
	"StructOf": true, "SliceOf": true, "ArrayOf": true, "MapOf": true,
	"FuncOf": true, "ChanOf": true, "PointerTo": true, "PtrTo": true,
}

// allowedTypeBuilders names the non-test files that may build types, each
// at registration time only, never from a request. None does today.
var allowedTypeBuilders = map[string]bool{}

// modulePath is the import path of the module's root, ../ from here.
const modulePath = "github.com/yspoof/templstack"

// TestNoTypesFromRequests proves at the source level that request handling
// builds no type. It parses the non-test files of every package of the
// module that ui and rx import, directly or not, and refuses any use of a
// reflect type builder: a call, a function value, under any import name of
// reflect, also a dot import.
func TestNoTypesFromRequests(t *testing.T) {
	fset := token.NewFileSet()
	seen := map[string]bool{}
	queue := []string{modulePath + "/ui", modulePath + "/rx"}
	for len(queue) > 0 {
		pkg := queue[0]
		queue = queue[1:]
		if seen[pkg] {
			continue
		}
		seen[pkg] = true
		dir := filepath.Join("..", filepath.FromSlash(strings.TrimPrefix(pkg, modulePath+"/")))
		files, err := filepath.Glob(filepath.Join(dir, "*.go"))
		if err != nil {
			t.Fatal(err)
		}
		for _, file := range files {
			if strings.HasSuffix(file, "_test.go") {
				continue
			}
			src, err := os.ReadFile(file)
			if err != nil {
				t.Fatal(err)
			}
			f, err := parser.ParseFile(fset, file, src, parser.SkipObjectResolution)
			if err != nil {
				t.Fatal(err)
			}
			for _, imp := range f.Imports {
				path, _ := strconv.Unquote(imp.Path.Value)
				if strings.HasPrefix(path, modulePath+"/") {
					queue = append(queue, path)
				}
			}
			if !allowedTypeBuilders[filepath.ToSlash(file)] {
				for _, use := range typeBuilderUses(fset, f) {
					t.Errorf("%s uses %s", use.pos, use.name)
				}
			}
		}
	}
	for _, want := range []string{"ui", "rx", "internal/render"} {
		if !seen[modulePath+"/"+want] {
			t.Errorf("package %s was not scanned", want)
		}
	}
}

type builderUse struct {
	pos  token.Position
	name string
}

// typeBuilderUses returns every use of a reflect type builder in f: a
// selector on a name reflect is imported under, or a bare name after a dot
// import of reflect.
func typeBuilderUses(fset *token.FileSet, f *ast.File) []builderUse {
	names := map[string]bool{}
	dot := false
	for _, imp := range f.Imports {
		if path, _ := strconv.Unquote(imp.Path.Value); path != "reflect" {
			continue
		}
		switch {
		case imp.Name == nil:
			names["reflect"] = true
		case imp.Name.Name == ".":
			dot = true
		case imp.Name.Name != "_":
			names[imp.Name.Name] = true
		}
	}
	var uses []builderUse
	var visit func(n ast.Node) bool
	visit = func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.SelectorExpr:
			if x, ok := n.X.(*ast.Ident); ok && names[x.Name] && typeBuilders[n.Sel.Name] {
				uses = append(uses, builderUse{fset.Position(n.Pos()), x.Name + "." + n.Sel.Name})
			}
			ast.Inspect(n.X, visit) // the selected name itself is no bare use
			return false
		case *ast.Ident:
			if dot && typeBuilders[n.Name] {
				uses = append(uses, builderUse{fset.Position(n.Pos()), n.Name})
			}
		}
		return true
	}
	ast.Inspect(f, visit)
	return uses
}

// TestTypeBuilderUses checks the finder on the forms a use can take.
func TestTypeBuilderUses(t *testing.T) {
	for src, want := range map[string]int{
		`package p; import "reflect"; var _ = reflect.StructOf(nil)`:                                 1,
		`package p; import r "reflect"; var f = r.SliceOf`:                                           1,
		`package p; import . "reflect"; var _ = ArrayOf(1, nil); var g = MapOf`:                      2,
		`package p; import "reflect"; var _ = reflect.TypeFor[int](); var x struct{ StructOf int }`:  0,
		`package p; import _ "reflect"; type T struct{}; func (T) SliceOf() {}; var _ = T{}.SliceOf`: 0,
		`package p; import r "reflect"; func f() { g := r.PointerTo; _ = g }`:                        1,
		`package p; import "reflect"; var n = reflect.StructOf(nil).Size()`:                          1,
	} {
		fset := token.NewFileSet()
		f, err := parser.ParseFile(fset, "p.go", src, parser.SkipObjectResolution)
		if err != nil {
			t.Fatal(err)
		}
		if got := typeBuilderUses(fset, f); len(got) != want {
			t.Errorf("%s: %d uses %v, want %d", src, len(got), got, want)
		}
	}
}

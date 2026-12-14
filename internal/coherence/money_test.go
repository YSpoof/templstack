package coherence

import (
	"bytes"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"path/filepath"
	"testing"
)

// TestMoneyCopy keeps cases/money.go equal to examples/money/money.go:
// every function and constant of the example, but its procedure, has a
// twin of the same text in package cases, so the Money cases check the
// example's code on both sides.
func TestMoneyCopy(t *testing.T) {
	fset := token.NewFileSet()
	example, err := parser.ParseFile(fset, filepath.Join("..", "..", "examples", "money", "money.go"), nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	copies := map[string]string{}
	files, err := filepath.Glob(filepath.Join("cases", "*.go"))
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range files {
		f, err := parser.ParseFile(fset, name, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		for name, text := range declarations(t, fset, f) {
			copies[name] = text
		}
	}
	found := 0
	for name, text := range declarations(t, fset, example) {
		if name == "confirm" {
			continue // a procedure, which runs on the server only
		}
		found++
		if copies[name] != text {
			t.Errorf("%s differs from its copy in cases:\n%s\ncopy:\n%s", name, text, copies[name])
		}
	}
	if found < 8 {
		t.Errorf("found %d declarations in the example, want its eight functions and constant", found)
	}
}

// declarations returns the text of each function and each single-name
// constant or variable of f, without comments, by name.
func declarations(t *testing.T, fset *token.FileSet, f *ast.File) map[string]string {
	t.Helper()
	out := map[string]string{}
	for _, d := range f.Decls {
		var name string
		switch d := d.(type) {
		case *ast.FuncDecl:
			name = d.Name.Name
		case *ast.GenDecl:
			if len(d.Specs) != 1 {
				continue
			}
			vs, ok := d.Specs[0].(*ast.ValueSpec)
			if !ok || len(vs.Names) != 1 {
				continue
			}
			name = vs.Names[0].Name
		}
		var b bytes.Buffer
		if err := format.Node(&b, fset, d); err != nil {
			t.Fatal(err)
		}
		out[name] = b.String()
	}
	return out
}

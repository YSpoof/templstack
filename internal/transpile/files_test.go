package transpile_test

import (
	"go/ast"
	"go/types"
	"testing"

	"github.com/yspoof/templstack/internal/transpile"
)

// A set's URL with a constant name is $.file of the pair's identity: no
// capture, not reactive, the same identity for the same pair.
func TestFileURL(t *testing.T) {
	pkg := load(t, apiPackage)
	for key, want := range map[string]string{
		"fileOwn":      `() => $.file("` + fileID(t, "static", "logo.png") + `")`,
		"fileOther":    `() => $.file("` + fileID(t, "Static", "app.css") + `")`,
		"fileConstant": `() => $.file("` + fileID(t, "static", "img/a b.png") + `")`,
		"fileInText":   `() => (("url(" + $.file("` + fileID(t, "static", "x.svg") + `")) + ")")`,
	} {
		js, err := transpile.Expr(pkg.Fset, pkg.Info, pkg.Files, findCase(t, pkg, key))
		switch {
		case err != nil:
			t.Errorf("%s: %v", key, err)
		case js.Source != want || len(js.Captures) != 0 || js.Reactive:
			t.Errorf("%s: %s (captures %d, reactive %v), want %s", key, js.Source, len(js.Captures), js.Reactive, want)
		}
	}
}

// fileID returns FileID of the pair as FileURL finds it in the case that
// names it.
func fileID(t *testing.T, setName, name string) string {
	t.Helper()
	pkg := load(t, apiPackage)
	for _, f := range pkg.Files {
		var id string
		ast.Inspect(f, func(n ast.Node) bool {
			if c, ok := n.(*ast.CallExpr); ok {
				if set, got, isConst, ok := transpile.FileURL(pkg.Info, c); ok && isConst && set.Name() == setName && got == name {
					id = transpile.FileID(set, name)
				}
			}
			return id == ""
		})
		if id != "" {
			return id
		}
	}
	t.Fatalf("no call of %s.URL(%q)", setName, name)
	return ""
}

// The identity depends on the variable's package and name and the file's
// name only.
func TestFileID(t *testing.T) {
	a := types.NewPackage("example.com/a", "a")
	b := types.NewPackage("example.com/b", "a")
	set := func(p *types.Package, name string) *types.Var { return types.NewVar(0, p, name, nil) }
	ids := map[string]bool{}
	for _, id := range []string{
		transpile.FileID(set(a, "Static"), "x.png"), transpile.FileID(set(b, "Static"), "x.png"),
		transpile.FileID(set(a, "Other"), "x.png"), transpile.FileID(set(a, "Static"), "y.png"),
	} {
		if len(id) != 16 || ids[id] {
			t.Errorf("identity %q: not 16 digits or not unique", id)
		}
		ids[id] = true
	}
	if transpile.FileID(set(a, "Static"), "x.png") != transpile.FileID(set(a, "Static"), "x.png") {
		t.Error("the same pair has two identities")
	}
}

package transpile_test

import (
	"go/ast"
	"reflect"
	"strings"
	"testing"

	"github.com/yspoof/templstack/internal/transpile"
	"github.com/yspoof/templstack/internal/transpile/testdata/run"
)

// funcValuePrograms are the programs of testdata/run/funcvalues.go.
var funcValuePrograms = []program{
	{"FuncValues", run.FuncValues, ints(0, 1, 3)},
	{"FuncValuePanics", run.FuncValuePanics, ints(1, 2, 3, 0, 4)},
}

// TestFuncValuesRun runs the programs that pass function values in Go and,
// translated, in Node.
func TestFuncValuesRun(t *testing.T) { runPrograms(t, funcValuePrograms) }

// TestFuncValue translates, with FuncValue, the function value PageLink
// and a literal, as the generator does for an argument of a component,
// and runs each in Node against Go.
func TestFuncValue(t *testing.T) {
	pkg := load(t, runPackage)
	fd := funcDecl(t, pkg, "FuncValues")
	var values []ast.Expr
	ast.Inspect(fd.Body, func(n ast.Node) bool {
		if c, ok := n.(*ast.CallExpr); ok && len(c.Args) == 2 {
			values = append(values, c.Args[1])
		}
		return true
	})
	if len(values) != 3 {
		t.Fatalf("found %d function values in FuncValues, want 3", len(values))
	}
	var cases []jsCase
	for i, v := range values[:2] {
		js, err := transpile.FuncValue(pkg.Fset, pkg.Info, pkg.Files, v, transpile.BrowserLocals)
		if err != nil {
			t.Fatal(err)
		}
		if i == 0 && (len(js.Captures) != 0 || !strings.Contains(js.Source, "const PageLink")) {
			t.Errorf("PageLink: %+v", js)
		}
		if i == 1 && js.Codes != "ti" {
			t.Errorf("literal: codes %q, want ti", js.Codes)
		}
		cases = append(cases, jsCase{Key: strings.Repeat("v", i+1), Source: "() => enc((" + js.Source + `)("/x/", 3n)(2n))`, Args: "[]"})
	}
	got := runJS(t, cases)
	for key, want := range map[string]string{"v": run.PageLink(2), "vv": "/x/6"} {
		if got[key] != encodeGo(reflect.ValueOf(want)) {
			t.Errorf("%s: Node %s, want %q", key, got[key], want)
		}
	}
}

package transpile_test

import (
	"go/ast"
	"go/token"
	"strings"
	"sync"
	"testing"

	"github.com/yspoof/templstack/internal/gosrc"
	"github.com/yspoof/templstack/internal/transpile"
)

var funcValuesPackage = sync.OnceValues(func() (*gosrc.Package, error) { return gosrc.Load("testdata/funcvalues") })

// TestFuncValuesRejected gives each element of Values in testdata/funcvalues
// to FuncValue, and each of Uses to Expr, under BrowserLocals, and expects
// the error its want comment names.
func TestFuncValuesRejected(t *testing.T) {
	pkg := load(t, funcValuesPackage)
	uses := varRange(t, pkg, "Uses")
	checked := wants(t, pkg, wantComment, func(lit ast.Expr, want string) {
		translate := transpile.FuncValue
		if lit.Pos() >= uses.Pos() && lit.End() <= uses.End() {
			translate = transpile.Expr
		}
		js, err := translate(pkg.Fset, pkg.Info, pkg.Files, lit, transpile.BrowserLocals)
		checkRejected(t, pkg, lit, want, js, err)
	})
	if checked == 0 {
		t.Fatal("no want comments found in testdata/funcvalues")
	}
}

// TestFuncValueNoPanic gives FuncValue every expression of testdata/api
// and testdata/funcvalues.
func TestFuncValueNoPanic(t *testing.T) {
	for _, get := range []func() (*gosrc.Package, error){apiPackage, funcValuesPackage} {
		pkg := load(t, get)
		for _, file := range pkg.Files {
			ast.Inspect(file, func(n ast.Node) bool {
				if e, ok := n.(ast.Expr); ok {
					func() {
						defer func() {
							if r := recover(); r != nil {
								t.Errorf("%s: FuncValue panicked on %T: %v", pkg.Fset.Position(e.Pos()), e, r)
							}
						}()
						transpile.FuncValue(pkg.Fset, pkg.Info, pkg.Files, e, transpile.BrowserLocals)
					}()
				}
				return true
			})
		}
	}
}

// varRange returns the declaration of the package variable name.
func varRange(t *testing.T, pkg *gosrc.Package, name string) ast.Node {
	t.Helper()
	for _, f := range pkg.Files {
		for _, d := range f.Decls {
			if g, ok := d.(*ast.GenDecl); ok && g.Tok == token.VAR {
				for _, s := range g.Specs {
					if vs := s.(*ast.ValueSpec); vs.Names[0].Name == name {
						return vs
					}
				}
			}
		}
	}
	t.Fatalf("no variable %s", name)
	return nil
}

// TestFuncParamCall translates a call of a template's parameter of a
// function type: under BrowserLocals it is a capture of code x, called;
// without, the function cannot travel and the call is refused.
func TestFuncParamCall(t *testing.T) {
	pkg := load(t, funcValuesPackage)
	fd := funcDecl(t, pkg, "Paginator")
	call := fd.Body.List[0].(*ast.ReturnStmt).Results[0]
	js, err := transpile.Expr(pkg.Fset, pkg.Info, pkg.Files, call, transpile.BrowserLocals)
	if err != nil {
		t.Fatal(err)
	}
	if js.Source != "(link, page) => link($.add(page, 1n))" || js.Codes != "xi" || strings.Join(js.Types, " ") != "x i" {
		t.Errorf("got %+v", js)
	}
	if _, err := transpile.Expr(pkg.Fset, pkg.Info, pkg.Files, call); err == nil || !strings.Contains(err.Error(), "capturing link of type func(page int) string") {
		t.Errorf("without BrowserLocals: %v", err)
	}
}

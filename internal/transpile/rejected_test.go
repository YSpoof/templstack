package transpile_test

import (
	"go/ast"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/yspoof/templstack/internal/gosrc"
	"github.com/yspoof/templstack/internal/transpile"
)

var wantComment = regexp.MustCompile(`^// want (".*")$`)

// TestRejected translates each element of a composite literal that starts
// on a line ending in `// want "text"`, usually a function literal, and
// expects an error containing the text, positioned inside the element.
func TestRejected(t *testing.T) {
	pkg := load(t, rejectedPackage)
	checked := wants(t, pkg, wantComment, func(lit ast.Expr, want string) {
		js, err := transpile.Expr(pkg.Fset, pkg.Info, pkg.Files, lit)
		checkRejected(t, pkg, lit, want, js, err)
	})
	if checked == 0 {
		t.Fatal("no want comments found in testdata/rejected")
	}
}

// wants calls check with each element of a composite literal that starts
// on a line holding a comment that matches re, and the text the comment
// quotes. It returns the number of checks.
func wants(t *testing.T, pkg *gosrc.Package, re *regexp.Regexp, check func(lit ast.Expr, want string)) int {
	t.Helper()
	var checked int
	for _, file := range pkg.Files {
		literals := map[int]ast.Expr{}
		ast.Inspect(file, func(n ast.Node) bool {
			lit, ok := n.(*ast.CompositeLit)
			if !ok {
				return true
			}
			for _, elt := range lit.Elts {
				// Inspect visits an outer literal first, so it wins its line.
				if line := pkg.Fset.Position(elt.Pos()).Line; literals[line] == nil {
					literals[line] = elt
				}
			}
			return true
		})
		for _, group := range file.Comments {
			for _, comment := range group.List {
				match := re.FindStringSubmatch(comment.Text)
				if match == nil {
					continue
				}
				pos := pkg.Fset.Position(comment.Pos())
				want, err := strconv.Unquote(match[1])
				if err != nil {
					t.Errorf("%s: %v", pos, err)
					continue
				}
				lit := literals[pos.Line]
				if lit == nil {
					t.Errorf("%s: no element starts on this line", pos)
					continue
				}
				check(lit, want)
				checked++
			}
		}
	}
	return checked
}

func checkRejected(t *testing.T, pkg *gosrc.Package, lit ast.Expr, want string, js transpile.JS, err error) {
	t.Helper()
	start := pkg.Fset.Position(lit.Pos())
	end := pkg.Fset.Position(lit.End())
	if js.Source != "" || js.Captures != nil {
		t.Errorf("%s: got JS %+v, want the zero value", start, js)
	}
	for _, e := range errorList(err) {
		line := pkg.Fset.Position(e.Pos).Line
		if strings.Contains(e.Msg, want) && line >= start.Line && line <= end.Line {
			return
		}
	}
	t.Errorf("%s: want an error containing %q inside the literal, got %v", start, want, err)
}

// TestNoPanic gives Expr every expression node of both testdata packages,
// including type expressions and parts of declarations, so that a default
// branch or a missing map entry can never end in a panic.
func TestNoPanic(t *testing.T) {
	for _, get := range []func() (*gosrc.Package, error){apiPackage, rejectedPackage} {
		pkg := load(t, get)
		for _, file := range pkg.Files {
			ast.Inspect(file, func(n ast.Node) bool {
				if e, ok := n.(ast.Expr); ok {
					translateSafely(t, pkg, e)
				}
				if id, ok := n.(*ast.Ident); ok {
					handlerSafely(t, pkg, id)
				}
				return true
			})
		}
	}
	if _, err := transpile.Expr(nil, nil, nil, nil); err == nil {
		t.Error("Expr(nil, nil, nil, nil) succeeded, want an error")
	}
}

// TestFormatWithoutArguments gives Expr a call of rx.Format whose
// arguments were taken out, which type-checked code cannot hold: an error,
// not a panic.
func TestFormatWithoutArguments(t *testing.T) {
	pkg := load(t, apiPackage)
	var call *ast.CallExpr
	for _, file := range pkg.Files {
		ast.Inspect(file, func(n ast.Node) bool {
			if c, ok := n.(*ast.CallExpr); ok && call == nil {
				if sel, ok := c.Fun.(*ast.SelectorExpr); ok && sel.Sel.Name == "Format" {
					call = c
				}
			}
			return call == nil
		})
	}
	if call == nil {
		t.Fatal("no call of rx.Format in testdata/api")
	}
	bare := *call
	bare.Args = nil
	if translateSafely(t, pkg, &bare); t.Failed() {
		return
	}
	if _, err := transpile.Expr(pkg.Fset, pkg.Info, pkg.Files, &bare); err == nil {
		t.Error("a call of Format without arguments was translated")
	}
}

func translateSafely(t *testing.T, pkg *gosrc.Package, e ast.Expr) {
	t.Helper()
	defer func() {
		if r := recover(); r != nil {
			t.Errorf("%s: Expr panicked on %T: %v", pkg.Fset.Position(e.Pos()), e, r)
		}
	}()
	transpile.Expr(pkg.Fset, pkg.Info, pkg.Files, e)
}

func handlerSafely(t *testing.T, pkg *gosrc.Package, id *ast.Ident) {
	t.Helper()
	defer func() {
		if r := recover(); r != nil {
			t.Errorf("%s: Handler panicked on %s: %v", pkg.Fset.Position(id.Pos()), id.Name, r)
		}
	}()
	transpile.Handler(pkg.Fset, pkg.Info, pkg.Files, id)
}

package templgen_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// A tree that os.MkdirTemp makes under testdata has a name that starts with
// tmp: the tests of cmd/templstack, which run at the same time and generate
// over testdata/*, skip those. The trees of a fixed name (os.MkdirAll) are
// not checked: the seven there are start with tmp, and nothing would show
// a new one of another name, which is removed when its test ends.
func TestTemporaryTreeNames(t *testing.T) {
	files, err := filepath.Glob("*_test.go")
	if err != nil {
		t.Fatal(err)
	}
	fset, found := token.NewFileSet(), 0
	for _, file := range files {
		f, err := parser.ParseFile(fset, file, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		ast.Inspect(f, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok || types.ExprString(call.Fun) != "os.MkdirTemp" {
				return true
			}
			found++
			if !namedTemporary(call.Args[0], call.Args[1]) {
				t.Errorf("%s: %s: want os.MkdirTemp(\"testdata\", \"tmp...\"), or as the directory t.TempDir() or a literal outside testdata",
					fset.Position(call.Pos()), types.ExprString(call))
			}
			return true
		})
	}
	if found == 0 {
		t.Fatal("no temporary tree found")
	}
}

// namedTemporary reports whether the source of os.MkdirTemp(dir, pattern)
// shows that it makes no tree under testdata whose name does not start with
// tmp.
func namedTemporary(dir, pattern ast.Expr) bool {
	if call, ok := dir.(*ast.CallExpr); ok {
		return strings.HasSuffix(types.ExprString(call.Fun), ".TempDir")
	}
	in, ok := quoted(dir)
	if !ok || !strings.Contains(in, "testdata") {
		return ok
	}
	name, ok := quoted(pattern)
	return ok && in == "testdata" && strings.HasPrefix(name, "tmp")
}

// quoted returns the value of x, a string literal.
func quoted(x ast.Expr) (string, bool) {
	lit, ok := x.(*ast.BasicLit)
	if !ok {
		return "", false
	}
	s, err := strconv.Unquote(lit.Value)
	return s, err == nil
}

// The check refuses what it must, and allows what makes no tree under
// testdata.
func TestTemporaryTreeNamesRefused(t *testing.T) {
	for call, want := range map[string]bool{
		`os.MkdirTemp("testdata", "tmpx")`:   true,
		`os.MkdirTemp(t.TempDir(), "x")`:     true,
		`os.MkdirTemp("", "x")`:              true,
		`os.MkdirTemp("testdata", "x")`:      false,
		`os.MkdirTemp("testdata/x", "tmpx")`: false,
		`os.MkdirTemp("testdata", name)`:     false,
		`os.MkdirTemp(dir, "tmpx")`:          false,
	} {
		x, err := parser.ParseExpr(call)
		if err != nil {
			t.Fatal(err)
		}
		args := x.(*ast.CallExpr).Args
		if got := namedTemporary(args[0], args[1]); got != want {
			t.Errorf("%s: allowed %v, want %v", call, got, want)
		}
	}
}

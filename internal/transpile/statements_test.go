package transpile_test

import (
	"go/ast"
	"go/types"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/yspoof/templstack/internal/gosrc"
	"github.com/yspoof/templstack/internal/transpile"
)

var stmtsPackage = sync.OnceValues(func() (*gosrc.Package, error) { return gosrc.Load("testdata/stmts") })

// stmtsList translates the list of the case fd: the statements of block,
// owning the locals the body declares before it except those named
// captured….
func stmtsList(pkg *gosrc.Package, fd *ast.FuncDecl, block *ast.BlockStmt) (transpile.JS, error) {
	owns := func(v *types.Var) bool {
		return v.Pos() > fd.Body.Pos() && v.Pos() < block.Pos() && !strings.HasPrefix(v.Name(), "captured")
	}
	return transpile.Statements(pkg.Fset, pkg.Info, pkg.Files, block.List, owns)
}

// stmtsBlock returns the block of an accepted case: the last one of its
// body.
func stmtsBlock(t *testing.T, fd *ast.FuncDecl) *ast.BlockStmt {
	t.Helper()
	var block *ast.BlockStmt
	for _, s := range fd.Body.List {
		if b, ok := s.(*ast.BlockStmt); ok {
			block = b
		}
	}
	if block == nil {
		t.Fatalf("%s has no block", fd.Name.Name)
	}
	return block
}

func unquote(t *testing.T, s string) string {
	t.Helper()
	u, err := strconv.Unquote(s)
	if err != nil {
		t.Fatal(err)
	}
	return u
}

// TestStatements pins the translation of each accepted list, the locals it
// leaves to the template (Out) and its captures.
func TestStatements(t *testing.T) {
	pkg := load(t, stmtsPackage)
	for name, want := range map[string]struct {
		source        string
		out, captures []string
	}{
		"Declarations": {
			`(p) => { let a = $.add(p, 1n); let b = 0n; b = $.mul(a, 2n); let d = ("x" + $.itoa(3n)); b; d; return [a, b, d]; }`,
			[]string{"a", "b", "d"}, []string{"p"},
		},
		"OwnedUpdates": {
			`(n, p, label) => { n = $.add(n, p); n = $.add(n, 1n); n = $.sub(n, 1n); label = (label + "!"); return [n, label]; }`,
			[]string{"n", "label"}, []string{"n", "p", "label"},
		},
		"IfElse": {
			`(p, label) => { if ((p > 0n)) { label = "positive"; } else if ((p < 0n)) { label = "negative"; } else { label = "zero"; } return [label]; }`,
			[]string{"label"}, []string{"p", "label"},
		},
		"IfInit": {
			`(p) => { let r = 0n; { let v = $.mul(p, 2n); if ((v > 3n)) { r = v; } } r; return [r]; }`,
			[]string{"r"}, []string{"p"},
		},
		"Switch": {
			`(p) => { let size = "s"; { let q = $.rem(p, 3n); let switch$ = q; switch (true) { case (switch$ === 0n): { size = "m"; } break; case (switch$ === 1n) || (switch$ === 2n): { size = "l"; } break; } } size; return [size]; }`,
			[]string{"size"}, []string{"p"},
		},
		"ThreeClause": {
			`(p) => { let s = 0n; for (let i = 0n; (i < p); i = $.add(i, 1n)) { s = $.add(s, i); } s; return [s]; }`,
			[]string{"s"}, []string{"p"},
		},
		"ForCond": {
			`(p) => { let k = p; for (; (k > 1n);) { k = $.div(k, 2n); } k; return [k]; }`,
			[]string{"k"}, []string{"p"},
		},
		"RangeInt": {
			`(p) => { let s = 0n; for (let range$ = p, for$ = 0n; for$ < range$; for$++) { let i = for$; { s = $.add(s, i); } } ` +
				`for (let range$$1 = 3n, for$$1 = 0n; for$$1 < range$$1; for$$1++) { { s = $.add(s, 1n); } } s; return [s]; }`,
			[]string{"s"}, []string{"p"},
		},
		"RangeSlice": {
			`(names) => { let all = ""; for (let range$ = names, for$ = 0n; for$ < range$.length; for$++) { let i = for$; let name = range$[for$]; { all = (all + ($.itoa(i) + name)); } } all; return [all]; }`,
			[]string{"all"}, []string{"names"},
		},
		"Scoped": {
			`(p, n) => { let x = 1n; if ((p > 0n)) { let y = 2n; x = y; n = y; } x; return [x, n]; }`,
			[]string{"x", "n"}, []string{"p", "n"},
		},
		"Order": {
			`(n, p) => { n = p; let m = n; m; return [n, m]; }`,
			[]string{"n", "m"}, []string{"n", "p"},
		},
		"Struct": {
			`(it, p) => { it = ({Name: "a", Count: p}); return [it]; }`,
			[]string{"it"}, []string{"it", "p"},
		},
		"BreakInside": {
			`(n) => { for (;;) { { let switch$ = n; switch (true) { case (switch$ === 1n): { break; } break; } } break; } return []; }`,
			[]string{}, []string{"n"},
		},
		"ReadsState": {
			`(s) => { let v = $.add(s.get(), 1n); v; return [v]; }`,
			[]string{"v"}, []string{"s"},
		},
	} {
		fd := funcDecl(t, pkg, name)
		js, err := stmtsList(pkg, fd, stmtsBlock(t, fd))
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		if js.Source != want.source {
			t.Errorf("%s:\n got %s\nwant %s", name, js.Source, want.source)
		}
		if got := varNames(js.Out); !slices.Equal(got, want.out) {
			t.Errorf("%s: Out %v, want %v", name, got, want.out)
		}
		if got := varNames(js.Captures); !slices.Equal(got, want.captures) {
			t.Errorf("%s: captures %v, want %v", name, got, want.captures)
		}
	}
}

// TestStatementsCalls checks a list that calls a function of the package:
// its definition comes before the statements.
func TestStatementsCalls(t *testing.T) {
	pkg := load(t, stmtsPackage)
	fd := funcDecl(t, pkg, "Calls")
	js, err := stmtsList(pkg, fd, stmtsBlock(t, fd))
	if err != nil {
		t.Fatal(err)
	}
	want := `(p, it_Name) => { const effect = (n) => { return n; }; let v = effect(p); let name = it_Name; v; name; return [v, name]; }`
	if js.Source != want {
		t.Errorf("got  %s\nwant %s", js.Source, want)
	}
}

// TestStatementsRejected expects, for each block of testdata/stmts whose
// opening line holds a want comment, an error of Statements containing the
// text at a position inside the block, and for each such range statement
// the same from Range.
func TestStatementsRejected(t *testing.T) {
	pkg := load(t, stmtsPackage)
	checked := 0
	for _, file := range pkg.Files {
		wantAt := map[int]string{}
		for _, group := range file.Comments {
			for _, c := range group.List {
				if m := wantComment.FindStringSubmatch(c.Text); m != nil {
					wantAt[pkg.Fset.Position(c.Pos()).Line] = unquote(t, m[1])
				}
			}
		}
		for _, d := range file.Decls {
			fd, ok := d.(*ast.FuncDecl)
			if !ok {
				continue
			}
			ast.Inspect(fd.Body, func(n ast.Node) bool {
				if n == nil || n == fd.Body {
					return true
				}
				want, ok := wantAt[pkg.Fset.Position(n.Pos()).Line]
				var js transpile.JS
				var err error
				switch n := n.(type) {
				case *ast.BlockStmt:
					if ok {
						js, err = stmtsList(pkg, fd, n)
					}
				case *ast.RangeStmt:
					if ok {
						js, err = transpile.Range(pkg.Fset, pkg.Info, pkg.Files, n)
					}
				default:
					return true
				}
				if !ok {
					return true
				}
				checkRejected(t, pkg, n, want, js, err)
				checked++
				return false
			})
		}
	}
	if checked < 25 {
		t.Fatalf("checked %d rejected cases, want every one of testdata/stmts", checked)
	}
}

// TestRange pins the operand Range gives for a template's range loop.
func TestRange(t *testing.T) {
	pkg := load(t, stmtsPackage)
	for name, want := range map[string]string{
		"HeaderSlice": "(names) => names",
		"HeaderInt":   "(p) => $.add(p, 1n)",
	} {
		r := funcDecl(t, pkg, name).Body.List[0].(*ast.RangeStmt)
		js, err := transpile.Range(pkg.Fset, pkg.Info, pkg.Files, r)
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		if js.Source != want {
			t.Errorf("%s: got %s, want %s", name, js.Source, want)
		}
	}
}

// TestStatementsNoPanic gives Statements every block and Range every range
// statement of the testdata packages, and nil arguments.
func TestStatementsNoPanic(t *testing.T) {
	for _, get := range []func() (*gosrc.Package, error){apiPackage, rejectedPackage, stmtsPackage} {
		pkg := load(t, get)
		for _, file := range pkg.Files {
			ast.Inspect(file, func(n ast.Node) bool {
				func() {
					defer func() {
						if r := recover(); r != nil {
							t.Errorf("%s: panic on %T: %v", pkg.Fset.Position(n.Pos()), n, r)
						}
					}()
					switch n := n.(type) {
					case *ast.BlockStmt:
						transpile.Statements(pkg.Fset, pkg.Info, pkg.Files, n.List, nil)
					case *ast.RangeStmt:
						transpile.Range(pkg.Fset, pkg.Info, pkg.Files, n)
					}
				}()
				return true
			})
		}
	}
	if _, err := transpile.Statements(nil, nil, nil, nil, nil); err == nil {
		t.Error("Statements without type information succeeded")
	}
	if _, err := transpile.Range(nil, nil, nil, nil); err == nil {
		t.Error("Range without type information succeeded")
	}
}

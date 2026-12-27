package transpile_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/yspoof/templstack/internal/transpile"
)

const (
	lineTotalJS  = "const lineTotal = (cents, milli) => { let p = $.mul(cents, milli); return $.div($.add(p, 500n), 1000n); };"
	orderTotalJS = "const orderTotal = (ls) => { let sum = 0n; " +
		"for (let range$ = ls, for$ = 0n; for$ < range$.length; for$++) { let l = range$[for$]; " +
		"{ sum = $.add(sum, lineTotal(l.Cents, l.Milli)); } } return sum; };"
)

// TestFuncSources pins the output of expressions that call package
// functions: one definition per function an expression reaches, callers
// before callees, before the value; the functions' parameters and locals
// are no captures.
func TestFuncSources(t *testing.T) {
	for key, want := range map[string]struct {
		source   string
		captures []string
	}{
		"funcCall":   {"(a, b) => { " + lineTotalJS + " return lineTotal(a, b); }", []string{"a", "b"}},
		"funcTwice":  {"(a, b) => { " + lineTotalJS + " return $.add(lineTotal(a, b), lineTotal(b, a)); }", []string{"a", "b"}},
		"funcChain":  {"(lines) => { " + orderTotalJS + " " + lineTotalJS + " return orderTotal(lines); }", []string{"lines"}},
		"funcSignal": {"(count) => { " + lineTotalJS + " return lineTotal(count.get(), 3n); }", []string{"count"}},
		// The captured local keeps the name twice; the function becomes twice$1.
		"funcNameClash": {"(twice) => { const quad = (n) => { return twice$1(twice$1(n)); }; " +
			"const twice$1 = (n$1) => { return $.mul(n$1, 2n); }; return $.add(twice.get(), quad(1n)); }", []string{"twice"}},
		"funcInHandler": {"(count, lines, n) => { " + orderTotalJS + " " + lineTotalJS +
			" return () => { count.set($.add(orderTotal(lines), lineTotal(n, 1n))); }; }", []string{"count", "lines", "n"}},
	} {
		js, err := apiCase(t, key)
		if err != nil {
			t.Errorf("%s: %v", key, err)
			continue
		}
		if js.Source != want.source {
			t.Errorf("%s:\n got %s\nwant %s", key, js.Source, want.source)
		}
		if got := varNames(js.Captures); !slices.Equal(got, want.captures) {
			t.Errorf("%s: captures %v, want %v", key, got, want.captures)
		}
	}
}

// TestBuildConstraints: a function declared in a file built for some
// targets only is rejected at the call, with the file's own name, also
// when a //line comment names another. The package is checked in memory,
// so every file is in it whatever the host.
func TestBuildConstraints(t *testing.T) {
	const rate = "package p\n\nfunc rate() int { return 3 }\n"
	for name, src := range map[string]string{
		"money_linux.go": rate,
		"money_amd64.go": rate,
		"rate.go":        "//go:build prod\n\n" + rate,
		"plus.go":        "// +build prod\n\n" + rate,
		"cgo.go":         "package p\n\nimport \"C\"\n\nfunc rate() int { return 3 }\n",
		"yacc_linux.go":  "//line parse.y:1\n" + rate,
	} {
		_, err := translateRate(t, name, src)
		want := "calling rate, declared in " + name + ", a file with build constraints,"
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: error %v, want %q", name, err, want)
		}
	}
	// A //line comment naming a platform file does not make one.
	if js, err := translateRate(t, "rate.go", "//line rate_linux.go:1\n"+rate); err != nil || js.Source == "" {
		t.Errorf("rate.go with //line rate_linux.go: %v", err)
	}
}

// translateRate checks a package of the file name holding src, the files
// rest and a file with the expression rate() + 1, and translates the
// expression.
func translateRate(t *testing.T, name, src string, rest ...string) (transpile.JS, error) {
	t.Helper()
	fset := token.NewFileSet()
	var files []*ast.File
	list := []struct{ name, src string }{{"page.go", "package p\n\nvar Page = rate() + 1\n"}, {name, src}}
	for i, src := range rest {
		list = append(list, struct{ name, src string }{"rest" + strconv.Itoa(i) + ".go", src})
	}
	for _, file := range list {
		f, err := parser.ParseFile(fset, file.name, file.src, parser.ParseComments)
		if err != nil {
			t.Fatal(err)
		}
		files = append(files, f)
	}
	info := &types.Info{Types: map[ast.Expr]types.TypeAndValue{}, Defs: map[*ast.Ident]types.Object{},
		Uses: map[*ast.Ident]types.Object{}, Selections: map[*ast.SelectorExpr]*types.Selection{}}
	if _, err := (&types.Config{FakeImportC: true}).Check("p", fset, files, info); err != nil {
		t.Fatal(err)
	}
	return transpile.Expr(fset, info, files, files[0].Decls[0].(*ast.GenDecl).Specs[0].(*ast.ValueSpec).Values[0])
}

// TestErrorInBody: an error in a called function stands at the call in the
// expression, and At is the rejected node in the function.
func TestErrorInBody(t *testing.T) {
	pkg := load(t, rejectedPackage)
	var call *ast.CallExpr
	for _, file := range pkg.Files {
		ast.Inspect(file, func(n ast.Node) bool {
			if c, ok := n.(*ast.CallExpr); ok && call == nil {
				if id, ok := c.Fun.(*ast.Ident); ok && id.Name == "viaRate" {
					call = c
				}
			}
			return call == nil
		})
	}
	if call == nil {
		t.Fatal("no call of viaRate in testdata/rejected")
	}
	_, err := transpile.Expr(pkg.Fset, pkg.Info, pkg.Files, call)
	list := errorList(err)
	if len(list) != 1 {
		t.Fatalf("errors %v, want one", err)
	}
	if list[0].Pos != call.Pos() {
		t.Errorf("Pos %s, want the call at %s", pkg.Fset.Position(list[0].Pos), pkg.Fset.Position(call.Pos()))
	}
	// readRate's body: return rate.
	if at := pkg.Fset.Position(list[0].At); !strings.HasSuffix(at.Filename, "funcs.go") || at.Column != 30 {
		t.Errorf("At %s, want the read of rate in readRate", at)
	}
}

// TestStdSources pins the mapped calls: strings imported under another
// name, strconv, rx.ParseInt and rx.ParseDecimal.
func TestStdSources(t *testing.T) {
	for key, want := range map[string]string{
		"stdStrings":    `(s, t) => ((($.hasPrefix(s, "a") && $.hasSuffix(s, t)) && $.contains(s, "")) && ($.index8(s, ",") >= 0n))`,
		"stdReplace":    `(s) => $.join($.split($.replaceAll($.trimSpace(s), ".", ""), ","), "|")`,
		"stdItoa":       "(n) => $.itoa(n)",
		"stdFormatBool": "(flag) => $.formatBool(flag.get())",
		"parseValue":    "(label) => $.parseInteger(label.get()).Value",
		"parseOK":       "(s) => $.parseInteger(s).OK",
		"parseDecimal":  "(label) => $.parseDecimal(label.get(), 2n).Value",
		"decimalValue":  "(s) => $.parseDecimal(s, 2n).Value",
		"decimalOK":     "(s, n) => $.parseDecimal(s, n).OK",
	} {
		js, err := apiCase(t, key)
		if err != nil {
			t.Errorf("%s: %v", key, err)
			continue
		}
		if js.Source != want {
			t.Errorf("%s:\n got %s\nwant %s", key, js.Source, want)
		}
	}
}

// TestHostileLiterals: a string constant reaches exprs.js as a JavaScript
// string literal of printable ASCII, whatever it holds, in an expression
// and in the body of a package function inlined into one: a quote and a
// backslash escaped, every control character, U+2028 and U+2029 written
// as \uXXXX, so no text ends the literal or the line. (</script> and the
// backtick stay: the file is an external module and the literal is in
// double quotes.) Invalid UTF-8 is refused (testdata/rejected).
func TestHostileLiterals(t *testing.T) {
	const hostile = `"</script><!--` + "`${alert(1)}`" + `\u2028\u2029\u0000\u000d'\\"`
	for key, want := range map[string]string{
		"hostileLiteral": `(s) => (s + ` + hostile + `)`,
		"hostileConst":   `(s) => (` + hostile + ` + s)`,
		"hostileInFunc":  `(s$1) => { const tagged = (s) => { return ((("</script>` + "`${" + `" + s) + "}` + "`" + `\u2028\u0000") + ` + hostile + `); }; return tagged(s$1); }`,
	} {
		js, err := apiCase(t, key)
		if err != nil {
			t.Errorf("%s: %v", key, err)
			continue
		}
		if js.Source != want {
			t.Errorf("%s:\n got %s\nwant %s", key, js.Source, want)
		}
		for _, c := range js.Source {
			if c < 0x20 || c > 0x7e {
				t.Errorf("%s: the source holds %U", key, c)
			}
		}
	}
}

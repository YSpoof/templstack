package templgen

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"strings"
	"testing"
)

// A constant value attribute is decoded as the browser decodes an
// attribute: a named reference without its ; followed by = or an ASCII
// letter or digit stays as written (the examples of the HTML standard);
// the input stream's CR and CRLF are LF and a NUL is U+FFFD, but not those
// a reference writes.
func TestBoundSelectAttrValue(t *testing.T) {
	for in, want := range map[string]string{
		"a\r\nb":      "a\nb",
		"a\rb":        "a\nb",
		"a\r\r\nb":    "a\n\nb",
		"a\x00b":      "a\uFFFDb",
		"&#13;\r\n":   "\r\n",
		"&#0;":        "\uFFFD",
		"?a=1&copy=2": "?a=1&copy=2",
		"&copy2":      "&copy2",
		"&copy;":      "©",
		"&copy ":      "© ",
		"&copy":       "©",
		"&amp=":       "&amp=",
		"&amp;=":      "&=",
		"&notit;":     "&notit;",
		"&not;it":     "¬it",
		"&notin;":     "∉",
		"&nope;":      "&nope;",
		"a&#39;b&lt":  "a'b<",
		"&":           "&",
	} {
		if got := attrValue(in); got != want {
			t.Errorf("%q: %q, want %q", in, got, want)
		}
	}
}

// An expression is safe to evaluate twice when it calls nothing, receives
// from no channel and makes no function: identifiers, selectors,
// constants, operators, indexes, dereferences and conversions to a basic
// type over such operands.
func TestTwiceSafe(t *testing.T) {
	rows := []struct {
		expr string
		safe bool
	}{
		{"a", true},
		{"s.Editable", true},
		{"ps.Editable", true},
		{"!s.Editable", true},
		{"(a && !b)", true},
		{"a || b", true},
		{"n == 0", true},
		{"-n > 2", true},
		{"n*2+1 >= n%3", true},
		{"*p", true},
		{"*s.P", true},
		{"m[\"x\"]", true},
		{"s.N[n+1] == 0", true},
		{"true", true},
		{"B(a)", true},
		{"bool(B(a)) != b", true},
		{"len(\"abc\") == n", true},
		{"can(\"edit\")", false},
		{"!can(\"edit\")", false},
		{"a && can(\"edit\")", false},
		{"s.Locked()", false},
		{"len(s.N) > 0", false},
		{"m[name()]", false},
		{"<-ch", false},
		{"a && <-ch", false},
		{"<-ch || a", false},
		{"n == <-chi", false},
		{"string(rune(<-chi))", false},
		{"func() bool { return a }()", false},
		{"a && func() bool { return b }()", false},
		{"!func() bool { return a }()", false},
		{"func(x int) int { return x }(n) == 1", false},
		{"m[func() string { return \"x\" }()]", false},
		{"*ptr()", false},
		{"F(nil)(a)", false},
		{"string(rune(n)) == \"x\"", true},
	}
	src := `package p

type S struct {
	Editable bool
	N        []int
	P        *bool
}

func (S) Locked() bool { return true }

type B bool

type F func(bool) bool

func can(string) bool { return true }
func name() string { return "" }
func ptr() *bool { return nil }

var (
	s    S
	ps   *S
	a, b bool
	n    int
	p    *bool
	m    map[string]bool
	ch   chan bool
	chi  chan int
)
`
	var b strings.Builder
	b.WriteString(src)
	for i, r := range rows {
		fmt.Fprintf(&b, "var x%d = %s\n", i, r.expr)
	}
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "p.go", b.String(), 0)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{Types: map[ast.Expr]types.TypeAndValue{}}
	if _, err := (&types.Config{}).Check("p", fset, []*ast.File{f}, info); err != nil {
		t.Fatal(err)
	}
	for _, d := range f.Decls {
		g, ok := d.(*ast.GenDecl)
		if !ok || g.Tok != token.VAR {
			continue
		}
		for _, spec := range g.Specs {
			v := spec.(*ast.ValueSpec)
			var i int
			if _, err := fmt.Sscanf(v.Names[0].Name, "x%d", &i); err != nil {
				continue
			}
			if got := twiceSafe(info, v.Values[0]); got != rows[i].safe {
				t.Errorf("%s: %v, want %v", rows[i].expr, got, rows[i].safe)
			}
		}
	}
}

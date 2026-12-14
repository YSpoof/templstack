package coherence

import (
	"go/ast"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"github.com/yspoof/templstack/internal/coherence/cases"
	"github.com/yspoof/templstack/internal/gosrc"
	"github.com/yspoof/templstack/internal/transpile"
)

// pathOptions are the values of cases.PathOpts each path case runs with.
var pathOptions = []cases.PathOptions{
	{},
	{Step: 2, Base: 7, Label: "a", Tags: []string{"x", "y", "z"}, Inner: cases.PathInner{Scale: 1.5, Name: "é"}},
	{Step: -3, Base: -9223372036854775808, Label: "b", Tags: []string{"x"}, Inner: cases.PathInner{Scale: -0.1, Name: "n"}},
}

// TestPaths runs the cases of cases.Paths in Go and, translated, in
// JavaScript: each field path of cases.PathOpts is a capture of its own,
// whose value the test reads from the same options as Go.
func TestPaths(t *testing.T) {
	pkg, err := gosrc.Load("cases")
	if err != nil {
		t.Fatal(err)
	}
	var plan []planCase
	goOuts := map[string][]outcome{}
	for key, lit := range pathLiterals(pkg) {
		js, err := transpile.Expr(pkg.Fset, pkg.Info, pkg.Files, lit)
		if err != nil {
			t.Fatalf("%s: %v", key, err)
		}
		c := planCase{Key: key, Signals: make([]bool, len(js.Captures)), Result: "value",
			Forms: []planForm{{Name: "A", Source: js.Source, Captures: []int{}}}}
		for i, expr := range js.CaptureExprs {
			if !strings.HasPrefix(expr, "PathOpts.") {
				t.Fatalf("%s: capture %s is no path of PathOpts", key, expr)
			}
			c.Forms[0].Captures = append(c.Forms[0].Captures, i)
		}
		for _, o := range pathOptions {
			cases.PathOpts = o
			out, err := runGo(reflect.ValueOf(cases.Paths[key]), shape{Result: "value"}, nil)
			if err != nil {
				t.Fatal(err)
			}
			goOuts[key] = append(goOuts[key], out)
			var row []value
			for _, expr := range js.CaptureExprs {
				rv := reflect.ValueOf(o)
				for name := range strings.SplitSeq(strings.TrimPrefix(expr, "PathOpts."), ".") {
					rv = rv.FieldByName(name)
				}
				v, err := wireValue(rv)
				if err != nil {
					t.Fatalf("%s: %s: %v", key, expr, err)
				}
				row = append(row, v)
			}
			c.Inputs = append(c.Inputs, row)
		}
		plan = append(plan, c)
	}
	if len(plan) != len(cases.Paths) {
		t.Fatalf("found %d of %d path cases", len(plan), len(cases.Paths))
	}
	lines, err := runNode(t.Context(), plan)
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range lines {
		want := goOuts[line.Key]
		if line.Error != "" || len(line.Outcomes) != len(want) {
			t.Errorf("%s: %s, %d outcomes", line.Key, line.Error, len(line.Outcomes))
			continue
		}
		for i, got := range line.Outcomes {
			if !got.equal(want[i]) {
				t.Errorf("%s with %+v:\n JavaScript %v\n Go         %v", line.Key, pathOptions[i], got, want[i])
			}
		}
	}
}

// pathLiterals returns the function literals of cases.Paths by key.
func pathLiterals(pkg *gosrc.Package) map[string]*ast.FuncLit {
	lits := map[string]*ast.FuncLit{}
	for _, file := range pkg.Files {
		ast.Inspect(file, func(n ast.Node) bool {
			spec, ok := n.(*ast.ValueSpec)
			if !ok || len(spec.Names) != 1 || spec.Names[0].Name != "Paths" {
				return true
			}
			for _, elt := range spec.Values[0].(*ast.CompositeLit).Elts {
				kv := elt.(*ast.KeyValueExpr)
				key, _ := strconv.Unquote(kv.Key.(*ast.BasicLit).Value)
				lits[key] = kv.Value.(*ast.FuncLit)
			}
			return false
		})
	}
	return lits
}

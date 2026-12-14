package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"maps"
	"slices"
	"strconv"
)

// records maps DIR.Function (DIR.Type.Method for a method) to what the
// function checks.
type records map[string]*record

// record is what one test function or helper checks, each counted: the
// literals of its comparisons, check calls and composite literals, the
// names of its subtests, and its calls of Error, Fatal, Skip and Run.
type record struct {
	literals map[string]int
	names    map[string]int
	calls    map[string]int
}

// add adds the records of the file name of dir, whose source is src: one
// per test function and per function that takes a *testing.T or a
// testing.TB.
func (rs records) add(dir, name string, src []byte) error {
	f, err := parser.ParseFile(token.NewFileSet(), name, src, parser.SkipObjectResolution)
	if err != nil {
		return err
	}
	for _, decl := range f.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Body == nil || !takesT(fn.Type) {
			continue
		}
		key := fn.Name.Name
		if fn.Recv != nil {
			key = receiverName(fn.Recv.List[0].Type) + "." + key
		}
		r := &record{literals: map[string]int{}, names: map[string]int{}, calls: map[string]int{}}
		r.collect(fn.Body)
		rs[dir+"."+key] = r
	}
	return nil
}

// takesT reports whether a function of type ft takes a *testing.T or a
// testing.TB.
func takesT(ft *ast.FuncType) bool {
	for _, p := range ft.Params.List {
		t := p.Type
		if star, ok := t.(*ast.StarExpr); ok {
			t = star.X
		}
		if sel, ok := t.(*ast.SelectorExpr); ok {
			if pkg, ok := sel.X.(*ast.Ident); ok && pkg.Name == "testing" && (sel.Sel.Name == "T" || sel.Sel.Name == "TB") {
				return true
			}
		}
	}
	return false
}

// receiverName returns the type name of a method's receiver.
func receiverName(t ast.Expr) string {
	switch t := t.(type) {
	case *ast.StarExpr:
		return receiverName(t.X)
	case *ast.IndexExpr:
		return receiverName(t.X)
	case *ast.Ident:
		return t.Name
	}
	return "?"
}

// checkCalls are the functions whose literal arguments a test compares
// with, by the name they are called with.
var checkCalls = []string{
	"Contains", "ContainsAny", "ContainsRune", "Count", "EqualFold", "HasPrefix", "HasSuffix", "Index",
	"Equal", "DeepEqual", "Match", "MatchString",
}

// countedCalls maps the methods of testing.TB that report to what their
// calls are counted as, and Run to itself.
var countedCalls = map[string]string{
	"Error": "Error", "Errorf": "Error",
	"Fatal": "Fatal", "Fatalf": "Fatal",
	"Skip": "Skip", "Skipf": "Skip", "SkipNow": "Skip",
	"Run": "Run",
}

// collect records what the function body n checks.
func (r *record) collect(n ast.Node) {
	ast.Inspect(n, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.BinaryExpr:
			if n.Op == token.EQL || n.Op == token.NEQ {
				r.operand(n.X)
				r.operand(n.Y)
			}
		case *ast.CompositeLit:
			for _, e := range n.Elts {
				if kv, ok := e.(*ast.KeyValueExpr); ok {
					r.operand(kv.Key)
					e = kv.Value
				}
				r.operand(e)
			}
		case *ast.CallExpr:
			name := calledName(n)
			if what, ok := countedCalls[name]; ok && isMethodCall(n) {
				r.calls[what]++
			}
			switch {
			case name == "Run" && len(n.Args) == 2:
				if s, ok := literal(n.Args[0]); ok {
					r.names[s]++
				}
			case slices.Contains(checkCalls, name):
				for _, a := range n.Args {
					r.operand(a)
				}
			}
		}
		return true
	})
}

// isMethodCall reports whether c calls a method or a function of a
// package other than fmt and errors, whose Errorf builds an error.
func isMethodCall(c *ast.CallExpr) bool {
	sel, ok := c.Fun.(*ast.SelectorExpr)
	if !ok {
		return false
	}
	pkg, ok := sel.X.(*ast.Ident)
	return !ok || pkg.Name != "fmt" && pkg.Name != "errors"
}

// operand records e when it is a literal: the value compared with, not the
// arguments of a call that reads the value to compare, such as a header's
// name. A composite literal's own are recorded where it stands.
func (r *record) operand(e ast.Expr) {
	switch e := e.(type) {
	case *ast.ParenExpr:
		r.operand(e.X)
	case *ast.UnaryExpr:
		r.operand(e.X)
	case *ast.BasicLit:
		s, _ := literal(e)
		r.literals[s]++
	}
}

// literal returns the value of a basic literal, strings unquoted, and
// whether e is one.
func literal(e ast.Expr) (string, bool) {
	lit, ok := e.(*ast.BasicLit)
	if !ok {
		return "", false
	}
	if lit.Kind == token.STRING {
		if s, err := strconv.Unquote(lit.Value); err == nil {
			return s, true
		}
	}
	return lit.Value, true
}

// calledName returns the name of the function or method a call calls.
func calledName(c *ast.CallExpr) string {
	switch f := c.Fun.(type) {
	case *ast.Ident:
		return f.Name
	case *ast.SelectorExpr:
		return f.Sel.Name
	case *ast.IndexExpr: // a generic function with its type argument
		if s, ok := f.X.(*ast.SelectorExpr); ok {
			return s.Sel.Name
		}
	}
	return ""
}

// compare returns the differences between the records before and after,
// in order: a function removed or added, and a count that changed, each
// with its function.
func compare(before, after records) []string {
	var diffs []string
	for _, key := range slices.Sorted(maps.Keys(before)) {
		b, a := before[key], after[key]
		if a == nil {
			diffs = append(diffs, key+": function removed")
			continue
		}
		diffs = append(diffs, counted(key, "call", b.calls, a.calls)...)
		diffs = append(diffs, counted(key, "subtest", b.names, a.names)...)
		diffs = append(diffs, counted(key, "literal", b.literals, a.literals)...)
	}
	for _, key := range slices.Sorted(maps.Keys(after)) {
		if before[key] == nil {
			diffs = append(diffs, key+": function added")
			if after[key].calls["Skip"] > 0 {
				diffs = append(diffs, key+": skip added")
			}
		}
	}
	return diffs
}

// counted returns the differences between two counts of what, for the
// function key; a call of Skip added is named as such.
func counted(key, what string, before, after map[string]int) []string {
	var diffs []string
	union := maps.Clone(before)
	maps.Copy(union, after)
	for _, k := range slices.Sorted(maps.Keys(union)) {
		switch b, a := before[k], after[k]; {
		case what == "call" && k == "Skip" && a > b:
			diffs = append(diffs, fmt.Sprintf("%s: skip added (%d before, %d after)", key, b, a))
		case b > a:
			diffs = append(diffs, fmt.Sprintf("%s: %s %q lost (%d before, %d after)", key, what, k, b, a))
		case a > b:
			diffs = append(diffs, fmt.Sprintf("%s: %s %q added (%d before, %d after)", key, what, k, b, a))
		}
	}
	return diffs
}

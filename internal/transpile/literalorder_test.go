package transpile_test

import (
	"go/ast"
	"go/token"
	"strconv"
	"strings"
	"testing"
)

// A struct value has one spelling: its fields in the order of the type,
// every one present, whatever the order, form or depth of the literal that
// builds it (testdata/api/literalorder.go SpelledAlike).
func TestLiteralSpelling(t *testing.T) {
	want := map[string]string{
		"point": "() => () => { return ({X: 1, Y: 2}); }",
		"user":  `() => () => { return ({Name: "a", Age: 3n, Tags: [], Address: ({City: ""})}); }`,
		"placed": `() => () => { return [({At: ({X: 1, Y: 2}), Label: "p", ` +
			`Owner: ({Name: "a", Age: 3n, Tags: [], Address: ({City: ""})})})]; }`,
	}
	pkg := load(t, apiPackage)
	seen := map[string]int{}
	for _, file := range pkg.Files {
		ast.Inspect(file, func(n ast.Node) bool {
			kv, ok := n.(*ast.KeyValueExpr)
			if !ok {
				return true
			}
			lit, ok := kv.Key.(*ast.BasicLit)
			if !ok || lit.Kind != token.STRING {
				return true
			}
			key, _ := strconv.Unquote(lit.Value)
			group, _, ok := strings.Cut(key, "-")
			if !ok || want[group] == "" {
				return true
			}
			seen[group]++
			if js, err := caseIn(t, apiPackage, key); err != nil {
				t.Errorf("%s: %v", key, err)
			} else if js.Source != want[group] {
				t.Errorf("%s:\n got %s\nwant %s", key, js.Source, want[group])
			}
			return true
		})
	}
	for group := range want {
		if seen[group] < 3 {
			t.Errorf("group %s: %d literals, want at least 3", group, seen[group])
		}
	}
}

// Elements whose running can be seen keep Go's source order when the
// fields are written in another: two of them through the parameters of a
// function called in place, one alone moved to its field
// (testdata/api/literalorder.go LiteralCalls; TestLiteralsRun runs them).
func TestLiteralCallOrder(t *testing.T) {
	for key, want := range map[string]string{
		"twoSeen": "() => (s, i) => { return ((Y, X) => ({X: X, Y: Y}))($.index(s, i), $.index(s, $.add(i, 1n))); }",
		"oneSeen": "() => (s) => { return ({X: 1, Y: $.index(s, 0n)}); }",
	} {
		js, err := apiCase(t, key)
		if err != nil {
			t.Errorf("%s: %v", key, err)
		} else if js.Source != want {
			t.Errorf("%s:\n got %s\nwant %s", key, js.Source, want)
		}
	}
}

package templgen

import (
	"encoding/json/v2"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"slices"
	"strconv"
	"testing"
)

// The key the view computes at generation is the server's for every
// element of the table both sides pin (browser/testdata/headmerge.json,
// written from ui/pagehead.go's tag.key).
func TestHeadKeyTwin(t *testing.T) {
	data, err := os.ReadFile("../../browser/testdata/headmerge.json")
	if err != nil {
		t.Fatal(err)
	}
	var table struct {
		Keys []struct {
			HTML  string      `json:"html"`
			Name  string      `json:"name"`
			Attrs [][2]string `json:"attrs"`
			Key   string      `json:"key"`
		} `json:"keys"`
	}
	if err := json.Unmarshal(data, &table); err != nil {
		t.Fatal(err)
	}
	if len(table.Keys) < 25 {
		t.Fatalf("%d keys in the table", len(table.Keys))
	}
	for _, k := range table.Keys {
		var attrs []headAttr
		for _, a := range k.Attrs {
			attrs = append(attrs, headAttr{lowerASCII(a[0]), lowerASCII(a[1])})
		}
		if got := headKeyText(k.Name, attrs); got != k.Key {
			t.Errorf("%s: key %q, server %q", k.HTML, got, k.Key)
		}
	}
}

// The descriptive meta names and prefixes are ui/head.go's.
func TestDescriptiveNamesTwin(t *testing.T) {
	f, err := parser.ParseFile(token.NewFileSet(), "../../ui/head.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	found := map[string][]string{}
	ast.Inspect(f, func(n ast.Node) bool {
		spec, ok := n.(*ast.ValueSpec)
		if !ok || len(spec.Values) != 1 {
			return true
		}
		ast.Inspect(spec.Values[0], func(n ast.Node) bool {
			if lit, ok := n.(*ast.BasicLit); ok && lit.Kind == token.STRING {
				s, _ := strconv.Unquote(lit.Value)
				found[spec.Names[0].Name] = append(found[spec.Names[0].Name], s)
			}
			return true
		})
		return true
	})
	if !slices.Equal(found["descriptiveNames"], descriptiveNames) {
		t.Errorf("descriptiveNames %v, ui/head.go %v", descriptiveNames, found["descriptiveNames"])
	}
	if !slices.Equal(found["descriptivePrefixes"], descriptivePrefixes) {
		t.Errorf("descriptivePrefixes %v, ui/head.go %v", descriptivePrefixes, found["descriptivePrefixes"])
	}
}

package format

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"math"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/a-h/templ"
)

// twinCase is a row of browser/testdata/format.json: a call of a function of
// the package, or of a standard function an expression maps to a twin, its
// arguments as text and its result.
type twinCase struct {
	Call string   `json:"call"`
	Args []string `json:"args"`
	Want string   `json:"want"`
}

// calls are the functions the shared tables name, with their Go result.
var calls = map[string]func(a args) string{
	"date":        func(a args) string { return Date(a.int(0), Layout(a[1]), a.int(2)) },
	"number":      func(a args) string { return Number(a.int(0), Style(a[1])) },
	"decimal":     func(a args) string { return Decimal(a.int(0), a.int(1), Style(a[2])) },
	"money":       func(a args) string { return Money(a.int(0), Currency(a[1])) },
	"fixed":       func(a args) string { return Fixed(a.float(0), a.int(1), Style(a[2])) },
	"plural":      func(a args) string { return Plural(a.int(0), a[1], a[2]) },
	"upperFirst":  func(a args) string { return UpperFirst(a[0]) },
	"toUpper":     func(a args) string { return strings.ToUpper(a[0]) },
	"toLower":     func(a args) string { return strings.ToLower(a[0]) },
	"queryEscape": func(a args) string { return url.QueryEscape(a[0]) },
	"pathEscape":  func(a args) string { return url.PathEscape(a[0]) },
	"url":         func(a args) string { return string(templ.URL(a[0])) },
}

// args are a case's arguments as text: an int in decimal, a float64 as its
// bits in hex.
type args []string

func (a args) int(i int) int {
	n, err := strconv.ParseInt(a[i], 10, 64)
	if err != nil {
		panic(err)
	}
	return int(n)
}

func (a args) float(i int) float64 {
	bits, err := strconv.ParseUint(strings.TrimPrefix(a[i], "0x"), 16, 64)
	if err != nil {
		panic(err)
	}
	return math.Float64frombits(bits)
}

// readTwinCases reads browser/testdata/format.json. A lone surrogate escape
// decodes as U+FFFD, the string the wire gives Go for it.
func readTwinCases(t *testing.T) []twinCase {
	t.Helper()
	data, err := os.ReadFile("../browser/testdata/format.json")
	if err != nil {
		t.Fatal(err)
	}
	var table struct {
		Cases []twinCase `json:"cases"`
	}
	if err := json.Unmarshal(data, &table, jsontext.AllowInvalidUTF8(true)); err != nil {
		t.Fatal(err)
	}
	return table.Cases
}

// result runs a case's call, turning a panic into an error.
func result(c twinCase) (got string, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("panic: %v", r)
		}
	}()
	fn, ok := calls[c.Call]
	if !ok {
		return "", fmt.Errorf("unknown call %q", c.Call)
	}
	return fn(c.Args), nil
}

// TestTwinTable checks the Go side of browser/testdata/format.json, which
// browser/test/format.test.mjs checks against browser/format.js.
func TestTwinTable(t *testing.T) {
	rows := map[string]int{}
	for _, c := range readTwinCases(t) {
		rows[c.Call]++
		got, err := result(c)
		if err != nil || got != c.Want {
			t.Errorf("%s%q = %q (%v), want %q", c.Call, c.Args, got, err, c.Want)
		}
	}
	for name := range calls {
		if rows[name] < 20 {
			t.Errorf("format.json has %d rows of %s, want at least 20", rows[name], name)
		}
	}
}

// TestLoneSurrogate pins the reading the twin table relies on: a lone
// surrogate escape reaches Go as U+FFFD.
func TestLoneSurrogate(t *testing.T) {
	var s string
	if err := json.Unmarshal([]byte(`"a\udc00b"`), &s, jsontext.AllowInvalidUTF8(true)); err != nil || s != "a�b" {
		t.Fatalf("got %q, %v", s, err)
	}
}

// TestEveryFunctionCovered: each exported function of the package has rows
// in the shared table and a generator of the differential, under its name
// with a lower-case first letter, the name of its twin. Adding a function
// is: Go body, JavaScript body, rows, generator, stdCalls entry
// (internal/transpile checks it), a row in docs/format.md.
func TestEveryFunctionCovered(t *testing.T) {
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	docs, err := os.ReadFile("../docs/format.md")
	if err != nil {
		t.Fatal(err)
	}
	fset := token.NewFileSet()
	for _, path := range files {
		if strings.HasSuffix(path, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(fset, path, nil, parser.SkipObjectResolution)
		if err != nil {
			t.Fatal(err)
		}
		for _, d := range file.Decls {
			fn, ok := d.(*ast.FuncDecl)
			if !ok || fn.Recv != nil || !fn.Name.IsExported() {
				continue
			}
			name := fn.Name.Name
			twin := strings.ToLower(name[:1]) + name[1:]
			if calls[twin] == nil || generators[twin] == nil {
				t.Errorf("%s has no table call or no generator named %s", name, twin)
			}
			if !strings.Contains(string(docs), "| `format."+name+"(") {
				t.Errorf("docs/format.md has no row for format.%s", name)
			}
		}
	}
}

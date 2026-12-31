package transpile_test

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/yspoof/templstack/internal/transpile/testdata/run"
)

// linkPrograms are the programs of testdata/run/links.go.
var linkPrograms = []program{
	{"LinkUser", run.LinkUser, [][]any{{"go"}, {"a b?#%é😀"}, {""}, {"."}, {".."}, {"a/b"}, {`a\b`}, {"a\x00b"}, {"_templstack"}, {"..."}}},
	{"LinkItem", run.LinkItem, [][]any{{"a", []string{}}, {"a", []string{"b", "c d"}}, {"a", []string{"x/y"}}, {"", []string{"b"}}}},
	{"LinkPost", run.LinkPost, ints(0, 7, -3)},
	{"LinkFiles", run.LinkFiles, [][]any{{[]string{}}, {[]string{"new"}}, {[]string{"new", "x"}}, {[]string{"a"}}, {[]string{""}}, {[]string{"é", "%"}}, {[]string{"%2F", "a%2Fb"}}}},
	{"LinkHome", run.LinkHome, [][]any{{[]string{}}, {[]string{"_templstack"}}, {[]string{"_templstack", "x"}}, {[]string{"a", "_templstack"}}, {[]string{"."}}}},
	{"LinkSlash", run.LinkSlash, [][]any{{[]string{}}, {[]string{"a", "b"}}, {[]string{"a/b"}}}},
	{"LinkDocs", run.LinkDocs, [][]any{{(*string)(nil)}, {new("en")}, {new("a b?#%é😀")}, {new("")}, {new(".")}, {new("..")}, {new("a/b")}, {new(`a\b`)}, {new("a\x00b")}, {new("intro")}, {new("...")}}},
}

// TestLinksRun runs typed links as the route generator writes them in Go
// and, translated, in Node: the URL, or the same panic for a value the page
// refuses, a value a more specific route serves and _templstack.
func TestLinksRun(t *testing.T) { runPrograms(t, linkPrograms) }

// TestLinksRunNotUTF8: a link refuses text that is not valid UTF-8, and in
// the browser, whose strings cannot hold it, a lone surrogate, the one text
// of a string there that has no UTF-8: the same panic, which shows each value
// as it is escaped there.
func TestLinksRunNotUTF8(t *testing.T) {
	pkg := load(t, runPackage)
	bad := "a\xff"
	var cases []jsCase
	want := map[string]string{}
	for _, c := range []struct {
		name string
		fn   any
		arg  any
		js   string
	}{
		{"LinkUser", run.LinkUser, bad, `"a\ud800"`},
		{"LinkDocs", run.LinkDocs, &bad, `"a\udc00"`},
		{"LinkFiles", run.LinkFiles, []string{"b", bad}, `["b","a\ud83d"]`},
	} {
		got := goOutcome(c.fn, []any{c.arg})
		if !strings.Contains(got, "%FF") || !strings.Contains(got, "which names no page") || !strings.Contains(got, "not valid UTF-8") {
			t.Errorf("%s: %s, want a panic", c.name, got)
		}
		cases = append(cases, jsCase{Key: c.name, Source: emitProgram(t, pkg, funcDecl(t, pkg, c.name), false, false), Args: "[" + c.js + "]"})
		want[c.name] = strings.ReplaceAll(got, "%FF", "%EF%BF%BD")
	}
	for name, got := range runJS(t, cases) {
		if got != want[name] {
			t.Errorf("%s: Node %s, want %s", name, got, want[name])
		}
	}
}

// linearJS runs a program of one parameter in Node and fails unless its time
// is linear in the size n of its argument, arg, a JavaScript expression of n
// (linear in browser/test/linear.mjs). The Go side of a link is timed by
// TestLinkOfLongText and TestLinkOfManySegments of internal/routes.
func linearJS(t *testing.T, source string, n int, args map[string]string) {
	t.Helper()
	helper, err := filepath.Abs("../../browser/test/linear.mjs")
	if err != nil {
		t.Fatal(err)
	}
	var cases []jsCase
	for what, arg := range args {
		cases = append(cases, jsCase{Key: what, Args: "[]", Source: fmt.Sprintf(`() => {
  const { linear } = process.getBuiltinModule("node:module").createRequire(%[1]q)(%[1]q);
  const link = %[2]s;
  return "linear: " + linear(%[3]d, (n) => {
    const arg = %[4]s;
    return () => { try { link(arg); } catch (e) { if (!(e instanceof $.Panic)) throw e; } };
  });
}`, helper, source, n, arg)})
	}
	for what, got := range runJS(t, cases) {
		if strings.HasPrefix(got, "linear: ") {
			t.Logf("%s: %s", what, got)
		} else {
			t.Errorf("%s: %s", what, got)
		}
	}
}

// TestLinksRunLong: a link reads its value in time linear in it, and a lone
// surrogate at its end, or beside U+FFFD itself, is found.
func TestLinksRunLong(t *testing.T) {
	pkg := load(t, runPackage)
	source := emitProgram(t, pkg, funcDecl(t, pkg, "LinkUser"), false, false)
	linearJS(t, source, 1<<14, map[string]string{
		"text": `"a".repeat(n)`, "U+FFFD": `"\ufffd".repeat(n)`, "bad last": `"a".repeat(n) + "\ud800"`,
	})
	long := strings.Repeat("a", 1<<17)
	want := map[string]string{
		"text":     goOutcome(run.LinkUser, []any{long}),
		"U+FFFD":   goOutcome(run.LinkUser, []any{strings.Repeat("\ufffd", 1<<15)}),
		"bad last": strings.ReplaceAll(goOutcome(run.LinkUser, []any{long + "\xff"}), "%FF", "%EF%BF%BD"),
		"both":     strings.ReplaceAll(goOutcome(run.LinkUser, []any{"\ufffd\xff"}), "%FF", "%EF%BF%BD"),
	}
	got := runJS(t, []jsCase{
		{Key: "text", Source: source, Args: `["a".repeat(1 << 17)]`},
		{Key: "U+FFFD", Source: source, Args: `["\ufffd".repeat(1 << 15)]`},
		{Key: "bad last", Source: source, Args: `["a".repeat(1 << 17) + "\ud800"]`},
		{Key: "both", Source: source, Args: `["\ufffd\ud800"]`},
	})
	for name, w := range want {
		if got[name] != w {
			t.Errorf("%s: Node %.200s, Go %.200s", name, got[name], w)
		}
		if refused := strings.HasPrefix(w, "panic: "); refused != (name == "bad last" || name == "both") {
			t.Errorf("%s: refused %v", name, refused)
		}
	}
}

// TestLinksRunManySegments: a rest value is linked in time linear in its
// segments.
func TestLinksRunManySegments(t *testing.T) {
	pkg := load(t, runPackage)
	source := emitProgram(t, pkg, funcDecl(t, pkg, "LinkFiles"), false, false)
	linearJS(t, source, 1<<14, map[string]string{"segments": `Array(n).fill("a")`})
	// The outcome is compared at 500000 segments: an engine refuses a call
	// with that many arguments, so a translation that spreads the values
	// into one fails here.
	want := goOutcome(run.LinkFiles, []any{slices.Repeat([]string{"a"}, 500000)})
	got := runJS(t, []jsCase{{Key: "many", Source: source, Args: `[Array(500000).fill("a")]`}})["many"]
	if got != want || strings.HasPrefix(want, "panic: ") {
		t.Errorf("Node %.200s, Go %.200s", got, want)
	}
}

// TestLinkCopiesCurrent fails when a function of testdata/run/links.go is
// not, doc comment included, the function of that name in one of
// internal/routes' golden links files.
func TestLinkCopiesCurrent(t *testing.T) {
	goldens, err := filepath.Glob("../routes/testdata/golden/*/links/links_templstack.go")
	if err != nil || len(goldens) == 0 {
		t.Fatalf("no golden links files: %v", err)
	}
	known := map[string][]string{}
	for _, path := range goldens {
		for name, src := range funcSources(t, path) {
			known[name] = append(known[name], src)
		}
	}
	copied := 0
	for name, src := range funcSources(t, "testdata/run/links.go") {
		if len(known[name]) == 0 {
			continue // a program
		}
		copied++
		found := false
		for _, g := range known[name] {
			found = found || g == src
		}
		if !found {
			t.Errorf("%s in testdata/run/links.go is no copy of the goldens' %s: copy it again", name, name)
		}
	}
	if copied == 0 {
		t.Error("testdata/run/links.go copies no function of the goldens")
	}
}

// funcSources returns the source of each function of the file at path, its
// doc comment included, by name.
func funcSources(t *testing.T, path string) map[string]string {
	t.Helper()
	src, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, path, src, parser.ParseComments)
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]string{}
	for _, d := range f.Decls {
		if fd, ok := d.(*ast.FuncDecl); ok {
			start := fd.Pos()
			if fd.Doc != nil {
				start = fd.Doc.Pos()
			}
			out[fd.Name.Name] = string(src[fset.Position(start).Offset:fset.Position(fd.End()).Offset])
		}
	}
	return out
}

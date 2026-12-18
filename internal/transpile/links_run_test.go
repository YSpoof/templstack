package transpile_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"testing"

	"github.com/yspoof/templstack/internal/transpile/testdata/run"
)

// linkPrograms are the programs of testdata/run/links.go.
var linkPrograms = []program{
	{"LinkUser", run.LinkUser, [][]any{{"go"}, {"a b?#%é😀"}, {""}, {"."}, {".."}, {"a/b"}, {`a\b`}, {"a\x00b"}, {"_templstack"}, {"..."}}},
	{"LinkItem", run.LinkItem, [][]any{{"a", []string{}}, {"a", []string{"b", "c d"}}, {"a", []string{"x/y"}}, {"", []string{"b"}}}},
	{"LinkPost", run.LinkPost, ints(0, 7, -3)},
	{"LinkFiles", run.LinkFiles, [][]any{{[]string{}}, {[]string{"new"}}, {[]string{"new", "x"}}, {[]string{"a"}}, {[]string{""}}, {[]string{"é", "%"}}}},
	{"LinkHome", run.LinkHome, [][]any{{[]string{}}, {[]string{"_templstack"}}, {[]string{"_templstack", "x"}}, {[]string{"a", "_templstack"}}, {[]string{"."}}}},
	{"LinkSlash", run.LinkSlash, [][]any{{[]string{}}, {[]string{"a", "b"}}, {[]string{"a/b"}}}},
	{"LinkDocs", run.LinkDocs, [][]any{{(*string)(nil)}, {new("en")}, {new("a b?#%é😀")}, {new("")}, {new(".")}, {new("..")}, {new("a/b")}, {new(`a\b`)}, {new("a\x00b")}, {new("intro")}, {new("...")}}},
}

// TestLinksRun runs typed links as the route generator writes them in Go
// and, translated, in Node: the URL, or the same panic for a value the page
// refuses, a value a more specific route serves and _templstack.
func TestLinksRun(t *testing.T) { runPrograms(t, linkPrograms) }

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

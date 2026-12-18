package routes_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/yspoof/templstack/internal/routes"
)

// namesTree returns a route tree of the directories rels, each with a page
// and, with own, middleware and an error page of its own: every kind of name
// the generated file derives from a directory. Without own the root holds
// the middleware, which gives every directory a chain all the same, so that
// directories with one URL, which may differ in neither, can be in one tree.
// A page is the directory's index unless stem names another file, so that
// directories with one URL can hold pages.
func namesTree(t *testing.T, own bool, stem func(i int) string, rels ...string) (*token.FileSet, []routes.Dir) {
	t.Helper()
	fset := token.NewFileSet()
	const header = "package x\n\nimport (\n\t\"net/http\"\n\n\t\"github.com/a-h/templ\"\n)\n\nvar _ templ.Component\n\n"
	const guard = "//templstack:middleware\nfunc Guard(next http.Handler) http.Handler { return next }\n"
	parse := func(name, src string) []routes.File {
		file, err := parser.ParseFile(fset, name, src, parser.ParseComments)
		if err != nil {
			t.Fatal(err)
		}
		return []routes.File{{Name: name, Syntax: file}}
	}
	dirs := []routes.Dir{{Rel: "", ImportPath: "m", Package: "app"}}
	if !own {
		dirs[0].Files = parse("guard.go", strings.Replace(header, "package x", "package app", 1)+guard)
	}
	for i, rel := range rels {
		src := header + "//templstack:page\nfunc Page() templ.Component { return nil }\n"
		if own {
			src += "\n" + guard + "\n//templstack:error\nfunc Oops(status int) templ.Component { return nil }\n"
		}
		dirs = append(dirs, routes.Dir{Rel: rel, ImportPath: "m/" + rel, Package: "x", Files: parse(stem(i)+".go", src)})
	}
	return fset, dirs
}

func index(int) string { return "index" }

func numbered(i int) string { return "f" + strconv.Itoa(i) }

func generateNames(t *testing.T, own bool, stem func(i int) string, rels ...string) string {
	t.Helper()
	fset, dirs := namesTree(t, own, stem, rels...)
	out, err := routes.Generate(routes.Config{Fset: fset}, dirs)
	if err != nil {
		t.Fatal(err)
	}
	return string(out)
}

// TestNamesDoNotMove: adding a package that sorts before the others changes
// no line of the generated file that was there: the new lines are the only
// difference.
func TestNamesDoNotMove(t *testing.T) {
	before := strings.Split(generateNames(t, true, index, "b", "b/deep", "m"), "\n")
	after := strings.Split(generateNames(t, true, index, "a", "a/deep", "b", "b/deep", "m"), "\n")
	next := 0
	for _, line := range after {
		if next < len(before) && line == before[next] {
			next++
		}
	}
	if next != len(before) {
		t.Errorf("line %d of the file without the new package changed or moved: %q", next+1, before[next])
	}
	if len(after) <= len(before) {
		t.Errorf("the new package added no line: %d lines before, %d after", len(before), len(after))
	}
}

// TestNameScheme pins the names: the directory's path, with "/" written "__",
// "_" written "_u", and any byte but an ASCII letter or digit "_x" and its
// hex value.
func TestNameScheme(t *testing.T) {
	src := generateNames(t, true, index, "admin", "posts/help", "my_dir-1.x~é", "9")
	for _, want := range []string{
		"templstackr_admin ",
		"templstackr_posts__help ",
		"templstackr_my_udir_x2D1_x2Ex_x7E_xC3_xA9 ",
		"templstackr_9 ",
		"templstackM_admin = ",
		"templstackM_posts__help = ",
		"func templstackE_admin(",
		"func templstackE_posts__help(",
	} {
		if !strings.Contains(src, want) {
			t.Errorf("no %q in the generated file", want)
		}
	}
}

// TestNamesAreDistinctIdentifiers: directory names that the escape could
// confuse, and names that start with a digit or hold '-', '.', '~', '_' and
// non-ASCII letters, give a file that parses, with as many distinct import
// names, chains and error functions as directories. The directories that give
// one URL, a_b and a-b, may differ neither in their error pages nor in their
// middleware: they hold none, below the middleware of the root.
func TestNamesAreDistinctIdentifiers(t *testing.T) {
	rels := []string{
		"a_b", "a/b", "a/_b", "a_/b", "a__b", "a_ub", "a/ub", "a_x2Db", "a/x2Db", "a/xAB",
		"a.b", "a~b", "9", "9/9", "1a", "é", "é/ü", "日本", "a_", "_a", "~", "-",
	}
	checkNames(t, true, numbered, rels, 3)
	checkNames(t, false, numbered, []string{"a_b", "a-b", "a.b", "a/b", "a_/b", "a-/b"}, 2)
}

// checkNames generates the tree of rels and checks that its names of each
// kind are identifiers, distinct, and one for each directory.
func checkNames(t *testing.T, own bool, stem func(i int) string, rels []string, kinds int) {
	t.Helper()
	file, err := parser.ParseFile(token.NewFileSet(), "routes_templstack.go", generateNames(t, own, stem, rels...), 0)
	if err != nil {
		t.Fatalf("the generated file does not parse: %v", err)
	}
	names := map[string][]string{}
	for _, spec := range file.Imports {
		if spec.Name != nil && strings.HasPrefix(spec.Name.Name, "templstackr") {
			names["import"] = append(names["import"], spec.Name.Name)
		}
	}
	for _, decl := range file.Decls {
		switch d := decl.(type) {
		case *ast.FuncDecl:
			if strings.HasPrefix(d.Name.Name, "templstackE_") {
				names["error function"] = append(names["error function"], d.Name.Name)
			}
		case *ast.GenDecl:
			for _, spec := range d.Specs {
				if v, ok := spec.(*ast.ValueSpec); ok && strings.HasPrefix(v.Names[0].Name, "templstackM_") {
					names["chain"] = append(names["chain"], v.Names[0].Name)
				}
			}
		}
	}
	for kind, list := range names {
		for _, name := range list {
			if !token.IsIdentifier(name) {
				t.Errorf("%s %s is not an identifier", kind, name)
			}
		}
		slices.Sort(list)
		if len(list) != len(rels) || len(slices.Compact(slices.Clone(list))) != len(rels) {
			t.Errorf("%s names are not %d distinct names: %s", kind, len(rels), strings.Join(list, " "))
		}
	}
	if len(names) != kinds {
		t.Errorf("%d kinds of names found, want %d", len(names), kinds)
	}
}

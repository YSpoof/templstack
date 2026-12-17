package routes_test

import (
	"bytes"
	"flag"
	"go/format"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/yspoof/templstack/internal/gosrc"
	"github.com/yspoof/templstack/internal/routes"
)

// update rewrites the golden files. scripts/test.sh puts the packages after
// its arguments, where go test no longer reads flags, so the environment
// variable UPDATE_GOLDEN=1 does the same.
var update = flag.Bool("update", os.Getenv("UPDATE_GOLDEN") == "1", "rewrite the golden files")

const module = "github.com/yspoof/templstack/internal/routes/"

// loadTree reads the tree at root as a caller would: every directory, its
// non-test Go files except the generated one, and app.go as the marker of
// a root. A file name_templ.go stands for Go that templ generated from
// name.templ, which is its source name.
func loadTree(t *testing.T, root string) (*token.FileSet, []routes.Dir) {
	t.Helper()
	fset := token.NewFileSet()
	var dirs []routes.Dir
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil || !d.IsDir() {
			return err
		}
		rel, _ := filepath.Rel(root, p)
		dir := routes.Dir{Rel: filepath.ToSlash(rel), ImportPath: module + filepath.ToSlash(p)}
		if dir.Rel == "." {
			dir.Rel = ""
		}
		entries, err := os.ReadDir(p)
		if err != nil {
			return err
		}
		for _, entry := range entries {
			name := entry.Name()
			if entry.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") || name == routes.FileName || name == routes.LinksFileName {
				continue
			}
			file, err := parser.ParseFile(fset, filepath.Join(p, name), nil, parser.ParseComments|parser.SkipObjectResolution)
			if err != nil {
				return err
			}
			dir.Package = file.Name.Name
			dir.Root = dir.Root || name == "app.go"
			source := name
			if stem, ok := strings.CutSuffix(name, "_templ.go"); ok {
				source = stem + ".templ"
			}
			dir.Files = append(dir.Files, routes.File{Name: source, Syntax: file})
		}
		if dir.Package == "" {
			dir.Package = path.Base(dir.ImportPath)
		}
		dirs = append(dirs, dir)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return fset, dirs
}

func caseDirs(t *testing.T, root string) []string {
	t.Helper()
	entries, err := os.ReadDir(root)
	if err != nil {
		t.Fatal(err)
	}
	var dirs []string
	for _, entry := range entries {
		if entry.IsDir() {
			dirs = append(dirs, filepath.Join(root, entry.Name()))
		}
	}
	return dirs
}

// standIn is the configuration of the golden trees: the stand-ins for templ
// and the support package, so the handlers type-check without templ. The
// tree named default uses the default configuration and is compared as
// text only.
var standIn = routes.Config{
	ComponentPath: module + "testdata/templ",
	ComponentName: "Component",
	SupportPath:   module + "testdata/support",
}

// TestGolden generates the handler of every tree under testdata/golden,
// compares it with the golden file in the tree's root, and type-checks it
// together with the tree. The golden file is routes_templstack.go itself, so
// that handler_test.go can run it, except in the tree named default, which
// imports templ and is compared as text only. A tree with typed links has
// links_templstack.go as the golden file of its links package, type-checked
// too; a tree without has no such file.
func TestGolden(t *testing.T) {
	loader := gosrc.NewLoader()
	for _, root := range caseDirs(t, "testdata/golden") {
		t.Run(filepath.Base(root), func(t *testing.T) {
			out := generateOutput(t, root)
			golden := filepath.Join(root, routes.FileName)
			if filepath.Base(root) == "default" {
				golden += ".golden"
			}
			want := compareGolden(t, golden, out.Source)
			if again := generateOutput(t, root); !bytes.Equal(again.Source, out.Source) || again.Links != nil && !bytes.Equal(again.Links.Source, out.Links.Source) {
				t.Error("second generation differs")
			}
			linksGolden(t, root, out.Links)
			if filepath.Base(root) == "default" {
				return
			}
			if _, err := loader.Load(root, gosrc.Overlay{Files: map[string][]byte{routes.FileName: want}}); err != nil {
				t.Errorf("golden file does not type-check:\n%v", err)
			}
			if out.Links != nil {
				dir := filepath.Join(root, filepath.FromSlash(out.Links.Rel))
				if _, err := loader.Load(dir, gosrc.Overlay{Files: map[string][]byte{routes.LinksFileName: out.Links.Source}}); err != nil {
					t.Errorf("links file does not type-check:\n%v", err)
				}
			}
		})
	}
}

// compareGolden compares got with the golden file, which -update rewrites,
// checks that got is formatted, and returns the golden file's content.
func compareGolden(t *testing.T, golden string, got []byte) []byte {
	t.Helper()
	if *update {
		if err := os.WriteFile(golden, got, 0o666); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(golden)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Errorf("generated file differs from %s:\n%s", golden, got)
	}
	if formatted, err := format.Source(got); err != nil || !bytes.Equal(formatted, got) {
		t.Errorf("not formatted as gofmt does (%v):\n%s", err, formatted)
	}
	return want
}

// linksGolden compares the links file with its golden file, and checks that
// no other directory of the tree holds one.
func linksGolden(t *testing.T, root string, links *routes.Links) {
	t.Helper()
	want := ""
	if links != nil {
		want = filepath.Join(root, filepath.FromSlash(links.Rel), routes.LinksFileName)
		compareGolden(t, want, links.Source)
	}
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err == nil && d.Name() == routes.LinksFileName && p != want {
			t.Errorf("%s: a links file the tree does not ask for", p)
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
}

func generate(t *testing.T, root string) []byte {
	t.Helper()
	return generateOutput(t, root).Source
}

// withTestdata returns c knowing the packages below testdata from the
// disk: the hooks the attach directive reads.
func withTestdata(c routes.Config) routes.Config {
	goFiles := func(importPath string) []string {
		rel, ok := strings.CutPrefix(importPath, module)
		if !ok {
			return nil
		}
		files, _ := filepath.Glob(filepath.Join(filepath.FromSlash(rel), "*.go"))
		return slices.DeleteFunc(files, func(f string) bool { return strings.HasSuffix(f, "_test.go") })
	}
	c.Package = func(importPath string) (name string, ok bool) {
		for _, f := range goFiles(importPath) {
			file, err := parser.ParseFile(token.NewFileSet(), f, nil, parser.PackageClauseOnly)
			if err == nil {
				name, ok = file.Name.Name, true
			}
		}
		return name, ok
	}
	c.Imports = func(importPath string) []string {
		var out []string
		for _, f := range goFiles(importPath) {
			if file, err := parser.ParseFile(token.NewFileSet(), f, nil, parser.ImportsOnly); err == nil {
				for _, spec := range file.Imports {
					p, _ := strconv.Unquote(spec.Path.Value)
					out = append(out, p)
				}
			}
		}
		return out
	}
	return c
}

// closure stands in for the type checker's import closure that templstack
// generate gives WithImports: the packages that the generated file and the
// tree's files import, directly or not, read from the syntax of testdata,
// that register expression tables (they import ui/gen or its stand-in).
func closure(c routes.Config, src []byte, dirs []routes.Dir) []string {
	var start []string
	file, _ := parser.ParseFile(token.NewFileSet(), "", src, parser.ImportsOnly)
	for _, spec := range file.Imports {
		p, _ := strconv.Unquote(spec.Path.Value)
		start = append(start, p)
	}
	for _, d := range dirs {
		for _, f := range d.Files {
			for _, spec := range f.Syntax.Imports {
				p, _ := strconv.Unquote(spec.Path.Value)
				start = append(start, p)
			}
		}
	}
	seen := map[string]bool{}
	var out []string
	var walk func(p string)
	walk = func(p string) {
		if seen[p] {
			return
		}
		seen[p] = true
		imports := c.Imports(p)
		if slices.ContainsFunc(imports, func(i string) bool { return i == "github.com/yspoof/templstack/ui/gen" || i == standIn.SupportPath }) {
			out = append(out, p)
		}
		for _, i := range imports {
			walk(i)
		}
	}
	for _, p := range start {
		walk(p)
	}
	return out
}

// TestWithImports: the generated file lists no library until the caller
// gives the root's import closure, and then only the packages outside the
// tree and its attachments, sorted, each once, in any module.
func TestWithImports(t *testing.T) {
	fset, dirs := loadTree(t, "testdata/golden/attach")
	config := withTestdata(standIn)
	config.Fset = fset
	out, err := routes.GenerateOutput(config, dirs)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(out.Source, []byte("\tImports: []string{},\n")) {
		t.Fatalf("Source lists imports:\n%s", out.Source)
	}
	root := module + "testdata/golden/attach"
	got := string(out.WithImports([]string{
		"example.org/kit/cards", root, root + "/admin", module + "testdata/attachlib/ban", module + "testdata/attachlib/ban/audit",
		module + "testdata/attachlib/lib", "example.org/kit/cards", module + "testdata/golden/attachx",
	}))
	want := "\tImports: []string{\"example.org/kit/cards\", \"" + module + "testdata/attachlib/lib\", \"" + module + "testdata/golden/attachx\"},\n"
	if !strings.Contains(got, want) {
		t.Errorf("WithImports: no line %q in\n%s", want, got)
	}
}

func generateOutput(t *testing.T, root string) *routes.Output {
	t.Helper()
	fset, dirs := loadTree(t, root)
	config := standIn
	if name := filepath.Base(root); name == "default" || strings.HasPrefix(name, "real") {
		config = routes.Config{} // templ and the real github.com/yspoof/templstack/ui
	}
	attaching := false
	if name := filepath.Base(root); name == "attach" || name == "realattach" || name == "reallan" {
		config, attaching = withTestdata(config), true
	}
	config.Fset = fset
	out, err := routes.GenerateOutput(config, dirs)
	if err != nil {
		t.Fatal(err)
	}
	if attaching {
		out.Source = out.WithImports(closure(config, out.Source, dirs))
	}
	return out
}

// TestScenarios ties each mapping scenario of the routing spec to the line
// of the basic tree's handler that implements it.
func TestScenarios(t *testing.T) {
	src := string(generate(t, "testdata/golden/basic"))
	for scenario, want := range map[string]string{
		"subdirectory":           `"GET /posts/new"`,
		"file page from .templ":  `"GET /about"`,
		"index page":             `"GET /posts"`,
		"root page":              `"GET /{$}"`,
		"underscore":             `"GET /release-notes"`,
		"nested layouts":         `return templstackui.Wrap(Layout(), templstackui.Wrap(templstackr_posts.Layout(), templstackui.PageRegion(templstackr_posts.Index())))`,
		"page outside directory": `return templstackui.Wrap(Layout(), templstackui.PageRegion(About()))`,
		"file parameter":         `return templstackui.Wrap(Layout(), templstackui.Wrap(templstackr_posts.Layout(), templstackui.PageRegion(templstackr_posts.Post(templstackP1))))`,
		"wrong type":             `templstackP1, templstackOK := templstackInt(templstackR.PathValue("id"))`,
		"directory parameter":    `"GET /users/{name}/settings"`,
		"directory page":         `"GET /users/{name}"`,
		"layout parameter":       `templstackui.Wrap(templstackr_users__user.Layout(templstackP1), templstackui.PageRegion(templstackr_users__user.Settings(templstackP1)))`,
		"static beats parameter": `"GET /posts/{id}"`,
		"unused int parameter":   `if _, templstackOK := templstackInt(templstackR.PathValue("n")); !templstackOK {`,
		"variables by position":  `templstackr_items__item.Show(templstackP1, templstackP2)`,
		"error page":             `return templstackui.Wrap(Layout(), templstackui.PageRegion(Missing(templstackStatus)))`,
	} {
		if !strings.Contains(src, want) {
			t.Errorf("%s: no %s in the handler", scenario, want)
		}
	}
	if strings.Contains(src, "sidebar") || strings.Contains(src, "Sidebar") {
		t.Error("file without a page: sidebar.go added a URL")
	}
}

// TestErrors generates every tree under testdata/errors. Each holds the
// expected errors in a file named errors, one per line, with paths relative
// to the tree's root; -update rewrites them, to be read in the diff.
func TestErrors(t *testing.T) {
	for _, root := range caseDirs(t, "testdata/errors") {
		t.Run(filepath.Base(root), func(t *testing.T) {
			want, err := os.ReadFile(filepath.Join(root, "errors"))
			if err != nil {
				t.Fatal(err)
			}
			fset, dirs := loadTree(t, root)
			src, err := routes.Generate(withTestdata(routes.Config{Fset: fset}), dirs)
			if src != nil {
				t.Error("got a handler, want none")
			}
			list, ok := err.(routes.ErrorList)
			if !ok {
				t.Fatalf("error %v is not an ErrorList", err)
			}
			var got strings.Builder
			for _, e := range list {
				e.File, _ = filepath.Rel(root, e.File)
				got.WriteString(filepath.ToSlash(e.Error()) + "\n")
			}
			if *update {
				if err := os.WriteFile(filepath.Join(root, "errors"), []byte(got.String()), 0o666); err != nil {
					t.Fatal(err)
				}
				return
			}
			if got.String() != string(want) {
				t.Errorf("errors:\n%s\nwant:\n%s", got.String(), want)
			}
		})
	}
}

// TestOmittedDirectory leaves out the directories without Go files, which
// Dir allows: their names must still be URL segments.
func TestOmittedDirectory(t *testing.T) {
	fset, dirs := loadTree(t, "testdata/golden/basic")
	var kept []routes.Dir
	for _, d := range dirs {
		if len(d.Files) > 0 {
			kept = append(kept, d)
		}
	}
	if len(kept) == len(dirs) {
		t.Fatal("the basic tree has no directory without Go files")
	}
	config := standIn
	config.Fset = fset
	got, err := routes.Generate(config, kept)
	if err != nil {
		t.Fatal(err)
	}
	if want := generate(t, "testdata/golden/basic"); !bytes.Equal(got, want) {
		t.Errorf("handler without the empty directories:\n%s\nwant:\n%s", got, want)
	}
}

// TestBadRel rejects directory paths whose elements are not URL segments.
func TestBadRel(t *testing.T) {
	for _, rel := range []string{"/abs", "../up", "a/../b", "a/./b", ".", "a/", "a//b"} {
		dirs := []routes.Dir{{Rel: "", Package: "app"}, {Rel: rel, Package: "x"}}
		if _, err := routes.Generate(routes.Config{Fset: token.NewFileSet()}, dirs); err == nil || !strings.Contains(err.Error(), "not a clean relative path") {
			t.Errorf("Rel %q: error %v", rel, err)
		}
	}
}

// TestSegmentCharacters pins the characters a directory name may have, one
// ASCII character at a time and one non-ASCII letter: letters, digits, '-',
// '_' (written '-' in the URL), '.' and '~'. Anything else is an error that
// names the directory.
func TestSegmentCharacters(t *testing.T) {
	const src = "package x\n\nimport \"github.com/a-h/templ\"\n\n//templstack:page\nfunc Page() templ.Component { return nil }\n"
	allowed := func(c rune) bool {
		return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || strings.ContainsRune("-_.~", c) || c == 'é'
	}
	for c := rune(0x20); c < 0x7f; c++ {
		if c == '/' {
			continue // separates the elements of Rel
		}
		fset := token.NewFileSet()
		file, err := parser.ParseFile(fset, "x.go", src, parser.ParseComments)
		if err != nil {
			t.Fatal(err)
		}
		rel := "a" + string(c) + "b"
		dirs := []routes.Dir{{Rel: "", Package: "app"}, {Rel: rel, ImportPath: "m/x", Package: "x", Files: []routes.File{{Name: "index.go", Syntax: file}}}}
		_, err = routes.Generate(routes.Config{Fset: fset}, dirs)
		if allowed(c) != (err == nil) {
			t.Errorf("%q: allowed %v, error %v", rel, allowed(c), err)
		}
		if err != nil {
			want := "routes: directory " + strconv.Quote(rel) + ": file and directory names in a route tree may use letters, digits, '-', '_', '.' and '~'"
			if err.Error() != want {
				t.Errorf("message %q, want %q", err, want)
			}
		}
	}
	// A non-ASCII letter is a letter.
	fset := token.NewFileSet()
	file, _ := parser.ParseFile(fset, "x.go", src, parser.ParseComments)
	dirs := []routes.Dir{{Rel: "", Package: "app"}, {Rel: "café", ImportPath: "m/x", Package: "x", Files: []routes.File{{Name: "index.go", Syntax: file}}}}
	if _, err := routes.Generate(routes.Config{Fset: fset}, dirs); err != nil {
		t.Errorf("café: %v", err)
	}
}

// TestBraceDirectoryNames: a directory name that starts with { is a name,
// not a parameter, and is refused like any other name with a brace.
func TestBraceDirectoryNames(t *testing.T) {
	const src = "package x\n\nimport \"github.com/a-h/templ\"\n\n//templstack:page\nfunc Page() templ.Component { return nil }\n"
	for _, rel := range []string{"{a}", "{a...}", "{$}"} {
		fset := token.NewFileSet()
		file, err := parser.ParseFile(fset, "x.go", src, parser.ParseComments)
		if err != nil {
			t.Fatal(err)
		}
		dirs := []routes.Dir{{Rel: "", Package: "app"}, {Rel: rel, ImportPath: "m/x", Package: "x", Files: []routes.File{{Name: "index.go", Syntax: file}}}}
		_, err = routes.Generate(routes.Config{Fset: fset}, dirs)
		want := "routes: directory " + strconv.Quote(rel) + ": file and directory names in a route tree may use letters, digits, '-', '_', '.' and '~'"
		if err == nil || err.Error() != want {
			t.Errorf("%q: error %v, want %q", rel, err, want)
		}
	}
}

// TestNamesWithoutSegment: the name of a directory that gives no segment of
// a page's URL, here one with an error page alone or a group, is checked
// too: the generated file writes it in a comment, where a line break would
// end the comment.
func TestNamesWithoutSegment(t *testing.T) {
	const errorPage = "package x\n\nimport \"github.com/a-h/templ\"\n\n//templstack:error\nfunc Oops(status int) templ.Component { return nil }\n"
	const group = "//templstack:group\npackage x\n\nimport \"github.com/a-h/templ\"\n\n//templstack:page\nfunc Page() templ.Component { return nil }\n"
	for _, c := range []struct{ rel, src string }{
		{"a\nfunc init() { panic(1) }\nvar _ = 1", errorPage},
		{"a b", errorPage},
		{"a\nb", group},
	} {
		fset := token.NewFileSet()
		file, err := parser.ParseFile(fset, "x.go", c.src, parser.ParseComments)
		if err != nil {
			t.Fatal(err)
		}
		dirs := []routes.Dir{{Rel: "", Package: "app"}, {Rel: c.rel, ImportPath: "m/x", Package: "x", Files: []routes.File{{Name: "x.go", Syntax: file}}}}
		src, err := routes.Generate(routes.Config{Fset: fset}, dirs)
		want := "routes: directory " + strconv.Quote(c.rel) + ": file and directory names in a route tree may use letters, digits, '-', '_', '.' and '~'"
		if err == nil || err.Error() != want {
			t.Errorf("%q: error %v, want %q; handler:\n%s", c.rel, err, want, src)
		}
	}
}

// TestSharedImportPath: when two directories have one import path, the
// alias that names a parameter type from it is the same on every run.
func TestSharedImportPath(t *testing.T) {
	const src = "package x\n\nimport \"github.com/a-h/templ\"\n\n//templstack:page\nfunc Page(p Slug) templ.Component { return nil }\n"
	var first []byte
	for range 20 {
		fset := token.NewFileSet()
		dirs := []routes.Dir{{Rel: "", Package: "app"}}
		for _, rel := range []string{"a", "b"} {
			file, err := parser.ParseFile(fset, rel+".go", src, parser.ParseComments)
			if err != nil {
				t.Fatal(err)
			}
			dirs = append(dirs, routes.Dir{Rel: rel, ImportPath: "m/x", Package: "x", Files: []routes.File{{Name: "x.go", Syntax: file}}})
		}
		got, err := routes.Generate(routes.Config{Fset: fset}, dirs)
		if err != nil {
			t.Fatal(err)
		}
		if first == nil {
			first = got
		} else if !bytes.Equal(got, first) {
			t.Fatalf("two runs differ:\n%s\nand:\n%s", first, got)
		}
	}
}

// TestTypeWithoutTextUnmarshaler: a parameter type is checked by the
// compiler, on the generated file, which names the type and the interface
// it does not implement.
func TestTypeWithoutTextUnmarshaler(t *testing.T) {
	const root = "testdata/badtype"
	fset, dirs := loadTree(t, root)
	config := standIn
	config.Fset = fset
	out, err := routes.GenerateOutput(config, dirs)
	if err != nil {
		t.Fatal(err)
	}
	src := out.Source
	_, err = gosrc.NewLoader().Load(root, gosrc.Overlay{Files: map[string][]byte{routes.FileName: src}})
	if err == nil {
		t.Fatal("the generated file compiles")
	}
	want := "*kinds.Plain does not implement encoding.TextUnmarshaler (missing method UnmarshalText)"
	if !strings.Contains(err.Error(), routes.FileName) || !strings.Contains(err.Error(), want) {
		t.Errorf("error %q does not name %s and say %q", err, routes.FileName, want)
	}
}

// TestTypeAt: the lines that assert or convert a parameter type name it,
// with the parameter it was first written for.
func TestTypeAt(t *testing.T) {
	const root = "testdata/badtype"
	fset, dirs := loadTree(t, root)
	config := standIn
	config.Fset = fset
	out, err := routes.GenerateOutput(config, dirs)
	if err != nil {
		t.Fatal(err)
	}
	if len(out.Types) != 1 {
		t.Fatalf("types %+v, want kinds.Plain", out.Types)
	}
	found := 0
	for i, line := range strings.Split(string(out.Source), "\n") {
		p, ok := out.TypeAt(i + 1)
		if !strings.Contains(line, out.Types[0].Ref) {
			if ok {
				t.Errorf("line %d %q names %s", i+1, line, p.Ref)
			}
			continue
		}
		found++
		if !ok || p.Name != "Plain" || p.Param.Msg != "parameter p of page Plain has type kinds.Plain" || !strings.HasSuffix(p.Param.File, "badtype/plain.go") || p.Param.Line != 9 {
			t.Errorf("line %d %q: %+v %v", i+1, line, p, ok)
		}
	}
	if found != 2 {
		t.Errorf("%d lines name the type, want the assertion and the conversion", found)
	}
}

// TestImportNames: a parameter type from an import whose package name is
// not the last element of the path is found by the go command's
// conventions.
func TestImportNames(t *testing.T) {
	fset, dirs := loadTree(t, "testdata/importnames")
	src, err := routes.Generate(routes.Config{Fset: fset}, dirs)
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"example.com/gofrs/uuid/v5", "gopkg.in/yaml.v3", "example.com/go-shortid", "example.com/sqids-go"} {
		if !strings.Contains(string(src), strconv.Quote(path)) {
			t.Errorf("the handler does not import %s:\n%s", path, src)
		}
	}
}

// TestLinkCycleOutsideTree: a parameter type whose package lies outside the
// tree and imports the links package through Config.Imports is an error at
// the parameter that names the path of imports.
func TestLinkCycleOutsideTree(t *testing.T) {
	const root = "testdata/golden/linked"
	fset, dirs := loadTree(t, root)
	config := standIn
	config.Fset = fset
	kinds, linksPath := module+"testdata/kinds", module+root+"/links"
	config.Imports = func(p string) []string {
		switch p {
		case kinds:
			return []string{"errors", "example.com/other"}
		case "example.com/other":
			return []string{linksPath}
		}
		return nil
	}
	_, err := routes.GenerateOutput(config, dirs)
	want := "colors/mix.go:11:10: parameter c of page Mix has type kinds.Color, whose package imports the links package (" +
		kinds + " imports example.com/other imports " + linksPath + "), so the generated links_templstack.go cannot import it: " +
		"move the type to a package that does not import the links"
	if err == nil || !strings.HasSuffix(err.Error(), want) || strings.Count(err.Error(), "\n") != 0 {
		t.Errorf("error %v, want one ending %q", err, want)
	}
}

// TestLinkCycleThroughRoot: a parameter type of a package of the tree that
// imports the root reaches the links package through the generated
// handler, which imports every route package: an error at the parameter
// that names the path, not a loader error without a position.
func TestLinkCycleThroughRoot(t *testing.T) {
	const root = "testdata/golden/linked"
	fset, dirs := loadTree(t, root)
	rootPath := module + root
	src := "package shared\n\nimport _ \"" + rootPath + "\"\n"
	file, err := parser.ParseFile(fset, filepath.Join(root, "shared", "root.go"), src, parser.ParseComments)
	if err != nil {
		t.Fatal(err)
	}
	for i := range dirs {
		if dirs[i].Rel == "shared" {
			dirs[i].Files = append(dirs[i].Files, routes.File{Name: "root.go", Syntax: file})
		}
	}
	config := standIn
	config.Fset = fset
	_, err = routes.GenerateOutput(config, dirs)
	want := "codes/code.go:12:11: parameter c of page Code has type shared.Code, whose package imports the links package (" +
		rootPath + "/shared imports " + rootPath + " imports " + rootPath + "/tags/kind imports " + rootPath + "/links)"
	if err == nil || !strings.Contains(err.Error(), want) || strings.Count(err.Error(), "\n") != 0 {
		t.Errorf("error %v, want one holding %q", err, want)
	}
}

// With Config.Views, TreeSpec.Views maps the pattern of each page with a
// page region to its component, for the registry of page views; without,
// the handler is as before.
func TestTreeSpecViews(t *testing.T) {
	fset, dirs := loadTree(t, "testdata/golden/basic")
	config := standIn
	config.Fset, config.Views = fset, true
	src, err := routes.Generate(config, dirs)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		`\tViews: map\[string\]string\{\n`,
		`\t\t"/about": +"` + module + `testdata/golden/basic\.About",\n`,
		`\t\t"/posts/\{id\}": +"` + module + `testdata/golden/basic/posts\.Post",\n`,
	} {
		if !regexp.MustCompile(want).Match(src) {
			t.Errorf("no %s in\n%s", want, src)
		}
	}
	if plain := generate(t, "testdata/golden/basic"); strings.Contains(string(plain), "Views:") {
		t.Error("TreeSpec.Views written without Config.Views")
	}
}

// A tree whose addresses end in a slash (//templstack:slash) says so in
// TreeSpec.Slash, so pages.js names none of its views; any other tree
// writes no such line.
func TestTreeSpecSlash(t *testing.T) {
	if src := generate(t, "testdata/golden/slash"); !regexp.MustCompile(`\n\tSlash: +true,\n}\)`).Match(src) {
		t.Errorf("no Slash line in\n%s", src)
	}
	if src := generate(t, "testdata/golden/basic"); strings.Contains(string(src), "\tSlash:") {
		t.Error("a Slash line in a tree without //templstack:slash")
	}
}

// A page with an optional or rest parameter is two routes, with its tail
// and without: TreeSpec.Views names the view under both.
func TestTreeSpecViewsTails(t *testing.T) {
	fset, dirs := loadTree(t, "testdata/golden/tails")
	config := standIn
	config.Fset, config.Views = fset, true
	src, err := routes.Generate(config, dirs)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`"/files": `, `"/files/{path...}": `, `"/docs": `, `"/docs/{lang}": `} {
		if !strings.Contains(string(src), "\t\t"+want) {
			t.Errorf("no %s in TreeSpec.Views", want)
		}
	}
}

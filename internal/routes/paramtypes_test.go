package routes_test

import (
	"bytes"
	"go/parser"
	"go/token"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/yspoof/templstack/internal/gosrc"
	"github.com/yspoof/templstack/internal/routes"
)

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
	_, err := gosrc.NewLoader().Load(root, gosrc.Overlay{Files: map[string][]byte{routes.FileName: generate(t, root)}})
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
	out := generateOutput(t, "testdata/badtype")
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

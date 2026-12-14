package main

import (
	"bytes"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/yspoof/templstack/internal/gosrc"
)

// siblingTree is a fresh route tree, without generated files, whose pages
// package imports its components package; pages sorts after components,
// so a reverse path order generates the importer first.
func siblingTree(t *testing.T) string {
	t.Helper()
	dir := copyOf(t, "testdata/routetree")
	module := importPathOf(t, dir)
	writeFiles(t, dir, map[string]string{
		"components/card.templ": "package components\n\n// Card is a component of another package.\ntempl Card(title string) {\n\t<p class=\"card\">{ title }</p>\n}\n",
		"pages/x.templ":         "package pages\n\nimport \"" + module + "/components\"\n\n// X uses the card.\n//\n//templstack:page\ntempl X() {\n\t@components.Card(\"x\")\n}\n",
	})
	return dir
}

// Packages are generated in import order, so a fresh tree
// generates in one run.
func TestSiblingImportOnFreshTree(t *testing.T) {
	dir := siblingTree(t)
	if status, stderr := runIn(t, dir, "generate"); status != 0 {
		t.Fatalf("status %d, standard error:\n%s", status, stderr)
	}
	for _, name := range []string{"components/card_templ.go", "pages/x_templ.go", "routes_templstack.go"} {
		if _, err := os.Stat(filepath.Join(dir, name)); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
	if _, err := gosrc.NewLoader().Load(dir, gosrc.Overlay{}); err != nil {
		t.Errorf("the tree does not build:\n%v", err)
	}
}

// A cycle among the packages of a run is an error that names them, and
// nothing is written for the run: on a tree that had generated files, every
// file stays as it was, down to its modification time, and no temporary
// file appears.
func TestImportCycle(t *testing.T) {
	dir := copyOf(t, "testdata/routetree")
	module := importPathOf(t, dir)
	if status, stderr := runIn(t, dir, "generate"); status != 0 {
		t.Fatalf("status %d, standard error:\n%s", status, stderr)
	}
	before := generated(t, dir)
	routes, routesTime := fileState(t, filepath.Join(dir, "routes_templstack.go"))
	writeFiles(t, dir, map[string]string{
		"a/a.templ": "package a\n\nimport \"" + module + "/b\"\n\ntempl A() {\n\t@b.B()\n}\n",
		"b/b.templ": "package b\n\nimport \"" + module + "/a\"\n\ntempl B() {\n\t@a.A()\n}\n",
		// A change that would give a new generated file if anything were written.
		"posts/post.templ": "package posts\n\n//templstack:page\ntempl Post(id int) {\n\t<p>post number { id }</p>\n}\n",
	})
	status, stderr := runIn(t, dir, "generate")
	if status != 1 || !strings.Contains(stderr, "import cycle") || !strings.Contains(stderr, module+"/a") || !strings.Contains(stderr, module+"/b") {
		t.Errorf("status %d, standard error %q", status, stderr)
	}
	sameFiles(t, generated(t, dir), before)
	if again, againTime := fileState(t, filepath.Join(dir, "routes_templstack.go")); !bytes.Equal(again, routes) || !againTime.Equal(routesTime) {
		t.Error("routes_templstack.go changed")
	}
	for _, sub := range []string{"a", "b"} {
		if files := generated(t, filepath.Join(dir, sub)); len(files) != 0 {
			t.Errorf("%s: %d files written for a package in the cycle", sub, len(files))
		}
	}
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err == nil && isTemp(d.Name()) {
			t.Errorf("temporary file left: %s", path)
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
}

// The second run over a tree generated in import order writes nothing.
func TestSiblingTreeSecondRunWritesNothing(t *testing.T) {
	dir := siblingTree(t)
	if status, stderr := runIn(t, dir, "generate"); status != 0 {
		t.Fatalf("status %d, standard error:\n%s", status, stderr)
	}
	first := generated(t, dir)
	time.Sleep(10 * time.Millisecond)
	if status, stderr := runIn(t, dir, "generate"); status != 0 {
		t.Fatalf("status %d, standard error:\n%s", status, stderr)
	}
	sameFiles(t, generated(t, dir), first)
}

// blogTree is a fresh route tree whose blog template imports lib, a plain
// Go package, which imports widgets, a package of templates only.
func blogTree(t *testing.T) string {
	t.Helper()
	dir := copyOf(t, "testdata/routetree")
	module := importPathOf(t, dir)
	writeFiles(t, dir, map[string]string{
		"widgets/widgets.templ": "package widgets\n\n// Badge is a component.\ntempl Badge(text string) {\n\t<b>{ text }</b>\n}\n",
		"lib/fmt.go":            "// Package lib is plain Go between two template packages.\npackage lib\n\nimport (\n\t\"github.com/a-h/templ\"\n\n\t\"" + module + "/widgets\"\n)\n\n// Label is a badge.\nfunc Label(text string) templ.Component { return widgets.Badge(text) }\n",
		"blog/blog.templ":       "package blog\n\nimport \"" + module + "/lib\"\n\n// Blog reaches widgets only through lib.\n//\n//templstack:page\ntempl Blog() {\n\t@lib.Label(\"a\")\n}\n",
		// zine imports lib and widgets, so it sees two versions of widgets
		// if lib stays cached with old ones.
		"zine/zine.templ": "package zine\n\nimport (\n\t\"" + module + "/lib\"\n\t\"" + module + "/widgets\"\n)\n\n// Zine uses both.\n//\n//templstack:page\ntempl Zine() {\n\t@lib.Label(\"a\")\n\t@widgets.Badge(\"b\")\n}\n",
	})
	return dir
}

// The order follows imports through packages without templates,
// and a second run, with generated files present and a changed component,
// sees one version of each package.
func TestImportsThroughPlainPackages(t *testing.T) {
	dir := blogTree(t)
	if status, stderr := runIn(t, dir, "generate"); status != 0 {
		t.Fatalf("fresh tree: status %d, standard error:\n%s", status, stderr)
	}
	writeFiles(t, dir, map[string]string{"widgets/widgets.templ": "package widgets\n\n// Badge is a component.\ntempl Badge(text string) {\n\t<i>{ text }</i>\n}\n"})
	if status, stderr := runIn(t, dir, "generate"); status != 0 {
		t.Fatalf("second run: status %d, standard error:\n%s", status, stderr)
	}
	if _, err := gosrc.NewLoader().Load(dir, gosrc.Overlay{}); err != nil {
		t.Errorf("the tree does not build:\n%v", err)
	}
}

// costTree writes a route tree of 50 packages: 45 plain Go packages in a
// chain, p00 importing p01 and so on, and 5 template packages that import
// p00, so each reaches the whole chain. It returns the run's directories.
func costTree(t *testing.T) []string {
	t.Helper()
	dir := scratch(t)
	module := importPathOf(t, dir)
	files := map[string]string{"app.templ": "package site\n\n//templstack:page\ntempl Home() {\n\t<p>home</p>\n}\n"}
	for i := range 45 {
		next := ""
		if i < 44 {
			next = fmt.Sprintf("import _ %q\n\n", fmt.Sprintf("%s/p%02d", module, i+1))
		}
		files[fmt.Sprintf("p%02d/p.go", i)] = fmt.Sprintf("package p%02d\n\n%s// N is a value.\nconst N = %d\n", i, next, i)
	}
	dirs := []string{dir}
	for i := range 5 {
		files[fmt.Sprintf("t%d/t.templ", i)] = fmt.Sprintf("package t%d\n\nimport _ %q\n\ntempl T() {\n\t<p>t</p>\n}\n", i, module+"/p00")
		dirs = append(dirs, filepath.Join(dir, fmt.Sprintf("t%d", i)))
	}
	writeFiles(t, dir, files)
	return dirs
}

// TestOrderCost pins the file-system lookups of ordering a 50-package tree:
// each directory's imports, module root and module path are read once, and
// what a plain package reaches is computed once. Without the caches the
// count grows with every import followed from every template package.
func TestOrderCost(t *testing.T) {
	dirs := costTree(t)
	g, err := newGraph(dirs, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, dir := range dirs[1:] {
		if len(g.imports[dir]) != 0 {
			t.Errorf("%s reaches %d run directories, want none", dir, len(g.imports[dir]))
		}
	}
	t.Logf("lookups: %d", g.lookups)
	if g.lookups > 150 {
		t.Errorf("%d file-system lookups to order 50 packages, want at most 150", g.lookups)
	}
}

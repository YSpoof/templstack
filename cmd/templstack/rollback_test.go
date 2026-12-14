package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/yspoof/templstack/internal/gosrc"
)

// When one package of a tree fails, nothing of the tree is written,
// and what is on disk still builds.
func TestTreeWrittenWholeOrNotAtAll(t *testing.T) {
	dir := siblingTree(t)
	if status, stderr := runIn(t, dir, "generate"); status != 0 {
		t.Fatalf("status %d, standard error:\n%s", status, stderr)
	}
	before := generated(t, dir)
	routes, routesTime := fileState(t, filepath.Join(dir, "routes_templstack.go"))
	writeFiles(t, dir, map[string]string{
		// Changes that would give new generated files...
		"app.templ":             strings.Replace(readFile(t, filepath.Join(dir, "app.templ")), "<p>home</p>", "<p>start</p>", 1),
		"components/card.templ": "package components\n\n// Card is a component of another package.\ntempl Card(title string) {\n\t<p class=\"card\">{ title }!</p>\n}\n",
		// ...and a type error in another package of the tree.
		"posts/post.templ": "package posts\n\n//templstack:page\ntempl Post(id int) {\n\t<p>{ missing }</p>\n}\n",
	})
	status, stderr := runIn(t, dir, "generate")
	if want := "posts/post.templ:5:7: undefined: missing\n"; status != 1 || stderr != want {
		t.Errorf("status %d, standard error %q; want 1, %q", status, stderr, want)
	}
	sameFiles(t, generated(t, dir), before)
	if again, againTime := fileState(t, filepath.Join(dir, "routes_templstack.go")); !bytes.Equal(again, routes) || !againTime.Equal(routesTime) {
		t.Error("routes_templstack.go changed")
	}
	if _, err := gosrc.NewLoader().Load(dir, gosrc.Overlay{}); err != nil {
		t.Errorf("the tree on disk no longer builds:\n%v", err)
	}
}

// A failed package's dependents are not checked; the output holds
// its own error and one line for the dependent.
func TestFailedDependencyOwnErrorsOnly(t *testing.T) {
	dir := blogTree(t)
	writeFiles(t, dir, map[string]string{"widgets/widgets.templ": "package widgets\n\ntempl Badge(text string) {\n\t<b>{ missing }</b>\n}\n"})
	status, stderr := runIn(t, dir, "generate")
	want := "widgets/widgets.templ:4:7: undefined: missing\nzine: not generated: it imports widgets, which failed\nblog: not generated: it imports widgets, which failed\n"
	if status != 1 || stderr != want {
		t.Errorf("status %d, standard error:\n%s\nwant:\n%s", status, stderr, want)
	}
}

// When a tree is not written, a package outside it that imports
// one of its packages is not written either.
func TestRollbackReachesDependentsOutsideTree(t *testing.T) {
	dir := scratch(t)
	module := importPathOf(t, dir)
	writeFiles(t, dir, map[string]string{
		"site/app.templ":       "package site\n\n//templstack:page\ntempl Home() {\n\t<p>home</p>\n}\n",
		"site/card/card.templ": "package card\n\n// Card is a component.\ntempl Card(title string) {\n\t<p>{ title }</p>\n}\n",
		"outside/out.templ":    "package outside\n\nimport \"" + module + "/site/card\"\n\ntempl Out() {\n\t@card.Card(\"x\")\n}\n",
	})
	if status, stderr := runIn(t, dir, "generate"); status != 0 {
		t.Fatalf("status %d, standard error:\n%s", status, stderr)
	}
	before := generated(t, dir)
	writeFiles(t, dir, map[string]string{
		"site/card/card.templ": "package card\n\n// Card is a component.\ntempl Card(title string, n int) {\n\t<p>{ title } { n }</p>\n}\n",
		"outside/out.templ":    "package outside\n\nimport \"" + module + "/site/card\"\n\ntempl Out() {\n\t@card.Card(\"x\", 1)\n}\n",
		"site/app.templ":       "package site\n\n//templstack:page\ntempl Home() {\n\t<p>{ missing }</p>\n}\n",
	})
	status, stderr := runIn(t, dir, "generate")
	if !strings.Contains(stderr, "outside: not written: it imports site/card, which is not written\n") || status != 1 {
		t.Errorf("status %d, standard error:\n%s", status, stderr)
	}
	sameFiles(t, generated(t, dir), before)
	if _, err := gosrc.NewLoader().Load(filepath.Join(dir, "outside"), gosrc.Overlay{}); err != nil {
		t.Errorf("the package outside no longer builds:\n%v", err)
	}
}

// twoTrees writes route trees a and b; b/pages imports a/widgets, and
// a/other holds otherBody.
func twoTrees(t *testing.T, otherBody string) string {
	t.Helper()
	dir := scratch(t)
	module := importPathOf(t, dir)
	writeFiles(t, dir, map[string]string{
		"a/app.templ":             "package a\n\n//templstack:page\ntempl Home() {\n\t<p>a</p>\n}\n",
		"a/widgets/widgets.templ": "package widgets\n\n// Badge is a component.\ntempl Badge() {\n\t<b>badge</b>\n}\n",
		"a/other/other.templ":     "package other\n\n//templstack:page\ntempl Other() {\n\t" + otherBody + "\n}\n",
		"b/app.templ":             "package b\n\n//templstack:page\ntempl Home() {\n\t<p>b</p>\n}\n",
		"b/pages/pages.templ":     "package pages\n\nimport \"" + module + "/a/widgets\"\n\n//templstack:page\ntempl Pages() {\n\t@widgets.Badge()\n}\n",
		"b/about/about.templ":     "package about\n\n//templstack:page\ntempl About() {\n\t<p>about</p>\n}\n",
	})
	return dir
}

const notWrittenPages = "b/pages: not written: it imports a/widgets, which is not written\n"

// On a fresh clone, tree b only imports from tree a, which fails, and
// stays wholly unwritten; the skipped package is named once.
func TestTreeUnwrittenThroughImportFresh(t *testing.T) {
	dir := twoTrees(t, "<p>{ missing }</p>")
	status, stderr := runIn(t, dir, "generate")
	if status != 1 || strings.Count(stderr, notWrittenPages) != 1 || strings.Contains(stderr, "b/about") || strings.Contains(stderr, "b:") {
		t.Errorf("status %d, standard error:\n%s", status, stderr)
	}
	if files := generated(t, filepath.Join(dir, "b")); len(files) != 0 {
		t.Errorf("tree b was partly written: %d files", len(files))
	}
	if _, err := os.Stat(filepath.Join(dir, "b", "routes_templstack.go")); !os.IsNotExist(err) {
		t.Errorf("tree b got a route handler (%v)", err)
	}
}

// With generated files present, tree b keeps all of them.
func TestTreeUnwrittenThroughImportExisting(t *testing.T) {
	dir := twoTrees(t, "<p>other</p>")
	if status, stderr := runIn(t, dir, "generate"); status != 0 {
		t.Fatalf("status %d, standard error:\n%s", status, stderr)
	}
	before := generated(t, filepath.Join(dir, "b"))
	routes, routesTime := fileState(t, filepath.Join(dir, "b", "routes_templstack.go"))
	writeFiles(t, dir, map[string]string{
		"b/about/about.templ": "package about\n\n//templstack:page\ntempl About() {\n\t<p>about us</p>\n}\n",
		"a/other/other.templ": "package other\n\n//templstack:page\ntempl Other() {\n\t<p>{ missing }</p>\n}\n",
	})
	status, stderr := runIn(t, dir, "generate")
	if status != 1 || strings.Count(stderr, notWrittenPages) != 1 {
		t.Errorf("status %d, standard error:\n%s", status, stderr)
	}
	sameFiles(t, generated(t, filepath.Join(dir, "b")), before)
	if again, againTime := fileState(t, filepath.Join(dir, "b", "routes_templstack.go")); !bytes.Equal(again, routes) || !againTime.Equal(routesTime) {
		t.Error("tree b's route handler changed")
	}
}

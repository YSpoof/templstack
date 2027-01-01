package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// orphanWarning is the warning at a page, at FILE:LINE:COL, of the
// directory dir that belongs to no route tree.
func orphanWarning(at, page, dir string) string {
	return at + ": warning: page " + page + " is in no route tree: no app.templ in " + dir + " or above it in its module, so no generated Handler serves it; " +
		"in the directory whose URL is /, add app.templ with the root layout (//templstack:layout), or rename the template of the page of / to app.templ; " +
		"a page the program mounts itself with ui.Page needs no //templstack:page: remove the mark\n"
}

// pageFile is a template of the package pkg with one page.
func pageFile(pkg, name string) string {
	return "package " + pkg + "\n\n//templstack:page\ntempl " + name + "() {\n\t<p>page</p>\n}\n"
}

const (
	orphanMain   = "package main\n\nimport \"net/http\"\n\nfunc main() { http.ListenAndServe(\":0\", Handler()) }\n"
	orphanLayout = "package main\n\n//templstack:layout\ntempl Layout() {\n\t<main>\n\t\t{ children... }\n\t</main>\n}\n"
)

// A tree of pages without app.templ is told by its first page and the file
// to add, before the undefined Handler that follows from it, once for the
// tree; what the warning says to add makes the tree generate.
func TestPagesWithoutRootFile(t *testing.T) {
	dir := scratch(t)
	writeFiles(t, dir, map[string]string{
		"main.go":           orphanMain,
		"index.templ":       pageFile("main", "Home"),
		"posts/index.templ": pageFile("posts", "Index"),
	})
	want := orphanWarning("index.templ:4:7", "Home", ".") + "main.go:5:41: undefined: Handler\n"
	for _, args := range [][]string{{"generate"}, {"generate", "./..."}, {"generate", "-explain"}} {
		if status, stderr := runIn(t, dir, args...); status != 1 || stderr != want {
			t.Errorf("%q: status %d, standard error:\n%s\nwant 1 and\n%s", args, status, stderr, want)
		}
	}
	if status, stderr := runIn(t, dir, "generate", "-mark"); status != 1 || stderr != want+"templstack: nothing marked\n" {
		t.Errorf("-mark: status %d, standard error:\n%s", status, stderr)
	}
	index, app := filepath.Join(dir, "index.templ"), filepath.Join(dir, "app.templ")
	advised := func(step string) {
		t.Helper()
		if status, stderr := runIn(t, dir, "generate"); status != 0 || stderr != "" {
			t.Errorf("%s: status %d, standard error:\n%s", step, status, stderr)
		}
		if routes := readFile(t, filepath.Join(dir, "routes_templstack.go")); !strings.Contains(routes, "Home()") || !strings.Contains(routes, "posts") {
			t.Errorf("%s: the handler lacks a page:\n%s", step, routes)
		}
	}
	writeFiles(t, dir, map[string]string{"app.templ": orphanLayout})
	advised("app.templ with the root layout")
	if err := os.Rename(index, app); err != nil {
		t.Fatal(err)
	}
	advised("index.templ renamed to app.templ")
}

// A page that the program mounts with ui.Page needs no mark: without it the
// warning is gone and the package compiles.
func TestMountedPageNeedsNoMark(t *testing.T) {
	dir := scratch(t)
	marked := pageFile("main", "Home")
	writeFiles(t, dir, map[string]string{
		"main.go": "package main\n\nimport (\n\t\"net/http\"\n\n\t\"github.com/a-h/templ\"\n\n\t\"github.com/yspoof/templstack/ui\"\n)\n\n" +
			"func main() {\n\thttp.ListenAndServe(\":0\", ui.Page(func(*http.Request) templ.Component { return Home() }))\n}\n",
		"home.templ": marked,
	})
	if status, stderr := runIn(t, dir, "generate"); status != 0 || stderr != orphanWarning("home.templ:4:7", "Home", ".") {
		t.Errorf("marked: status %d, standard error:\n%s", status, stderr)
	}
	writeFiles(t, dir, map[string]string{"home.templ": strings.Replace(marked, "//templstack:page\n", "", 1)})
	if status, stderr := runIn(t, dir, "generate"); status != 0 || stderr != "" {
		t.Errorf("without the mark: status %d, standard error:\n%s", status, stderr)
	}
}

// A module is told by itself: its pages are not below a page of the module
// around it, and an app.templ above its go.mod is not theirs.
func TestOrphansOfAnInnerModule(t *testing.T) {
	dir := scratch(t)
	writeFiles(t, dir, map[string]string{
		"out/index.templ":           pageFile("out", "Out"),
		"out/inner/go.mod":          "module example.org/inner\n",
		"out/inner/pages/a.templ":   pageFile("pages", "Inner"),
		"out/inner/pages/b/b.templ": pageFile("b", "Below"),
		"out/inner/pages/m/go.mod":  "module example.org/deep\n",
		"out/inner/pages/m/m.templ": pageFile("m", "Deep"),
		"site/app.templ":            pageFile("site", "Home"),
		"site/inner/go.mod":         "module example.org/other\n",
		"site/inner/index.templ":    pageFile("inner", "Other"),
	})
	outer := orphanWarning("out/index.templ:4:7", "Out", "out")
	inner := orphanWarning("out/inner/pages/a.templ:4:7", "Inner", "out/inner/pages")
	deep := orphanWarning("out/inner/pages/m/m.templ:4:7", "Deep", "out/inner/pages/m")
	other := orphanWarning("site/inner/index.templ:4:7", "Other", "site/inner")
	for _, c := range []struct {
		roots []string
		want  string
	}{
		{[]string{"."}, outer},
		{[]string{".", "out/inner"}, outer + inner},
		{[]string{".", "out/inner", "out/inner/pages/m"}, outer + inner + deep},
		{[]string{".", "out/inner/pages/m"}, outer + deep},
		{[]string{"site"}, ""},
		{[]string{"site", "site/inner"}, other},
	} {
		// The inner modules require nothing, so their packages would not compile.
		var stderr strings.Builder
		cmd := newCommand(dir, &stderr)
		cmd.warnOrphans(cmd.packageDirs(c.roots))
		if stderr.String() != c.want {
			t.Errorf("%q:\n%s\nwant\n%s", c.roots, stderr.String(), c.want)
		}
	}
}

// A method is no page, whatever marks it: the page after it is named, and a
// package with nothing else has no warning.
func TestMarkedMethodIsNoPage(t *testing.T) {
	dir := scratch(t)
	const method = "package kit\n\ntype Card struct{}\n\n//templstack:page\ntempl (c Card) Show() {\n\t<p>card</p>\n}\n"
	writeFiles(t, dir, map[string]string{"kit.templ": method})
	if status, stderr := runIn(t, dir, "generate"); status != 0 || stderr != "" {
		t.Errorf("status %d, standard error:\n%s", status, stderr)
	}
	writeFiles(t, dir, map[string]string{"kit.templ": method + "\n//templstack:page\ntempl Home() {\n\t<p>home</p>\n}\n"})
	if status, stderr := runIn(t, dir, "generate"); status != 0 || stderr != orphanWarning("kit.templ:11:7", "Home", ".") {
		t.Errorf("with a page: status %d, standard error:\n%s", status, stderr)
	}
}

// An app.templ that links to nothing is refused as any linked one, alone,
// also when a directory below it is given.
func TestDanglingRootFileRefusedAlone(t *testing.T) {
	dir := scratch(t)
	writeFiles(t, dir, map[string]string{"posts/index.templ": pageFile("posts", "Index")})
	link := filepath.Join(dir, "app.templ")
	if err := os.Symlink("nowhere", link); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Remove(link) })
	for _, args := range [][]string{{"generate"}, {"generate", "posts"}} {
		if status, stderr := runIn(t, dir, args...); status != 1 || strings.Count(stderr, "\n") != 1 || !strings.HasPrefix(stderr, "app.templ is a symbolic link") {
			t.Errorf("%q: status %d, standard error:\n%s", args, status, stderr)
		}
	}
}

// Where no package of the run asks for Handler, generation succeeds, and
// the warning is all that tells: once for each topmost directory with a
// page, whatever part of the tree the run is given.
func TestPagesWithoutRootFileElsewhere(t *testing.T) {
	dir := scratch(t)
	writeFiles(t, dir, map[string]string{
		"kit/kit.templ":         "package kit\n\ntempl Badge() {\n\t<b>new</b>\n}\n",
		"web/about/about.templ": "package about\n\n// About has a doc comment.\n//\n//templstack:page csr=false\ntempl About() {\n\t<p>about</p>\n}\n",
		"web/posts/index.templ": pageFile("posts", "Index"),
		"web/posts/old/a.templ": pageFile("old", "Old"),
	})
	about := orphanWarning("web/about/about.templ:6:7", "About", "web/about")
	posts := orphanWarning("web/posts/index.templ:4:7", "Index", "web/posts")
	for _, c := range []struct{ arg, want string }{
		{".", about + posts},
		{"web", about + posts},
		{"web/about", about},
		{"web/posts/old", orphanWarning("web/posts/old/a.templ:4:7", "Old", "web/posts/old")},
		{"kit", ""},
	} {
		if status, stderr := runIn(t, dir, "generate", c.arg); status != 0 || stderr != c.want {
			t.Errorf("%s: status %d, standard error:\n%s\nwant 0 and\n%s", c.arg, status, stderr, c.want)
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "web", "posts", "index_templ.go")); err != nil {
		t.Error(err) // the package is generated all the same
	}
}

// What is no page of a tree without app.templ gets no warning: a package
// of components, also one whose prose or misplaced text names the mark, a
// directory without templates, and a page whose app.templ is in a
// directory above, near or far, inside or outside what the run is given.
func TestNoWarningOfRootFile(t *testing.T) {
	dir := scratch(t)
	writeFiles(t, dir, map[string]string{
		"kit/kit.templ": "// Package kit has no //templstack:page of its own.\npackage kit\n\n// Badge is placed by a page, which //templstack:page marks.\ntempl Badge() {\n" +
			"\t<b>{ \"//templstack:page\" }</b>\n}\n\n//templstack:server reads a clock\ntempl Clock() {\n\t<i>now</i>\n}\n",
		"plain/plain.go":            "package plain\n",
		"site/app.templ":            strings.Replace(orphanLayout, "package main", "package site", 1),
		"site/index.templ":          pageFile("site", "Home"),
		"site/a/b/deep/index.templ": pageFile("deep", "Deep"),
	})
	for _, arg := range []string{".", "kit", "plain", "site", "site/a", "site/a/b/deep"} {
		if status, stderr := runIn(t, dir, "generate", arg); status != 0 || stderr != "" {
			t.Errorf("%s: status %d, standard error:\n%s", arg, status, stderr)
		}
	}
}

// A template that does not parse is reported once, by its package.
func TestOrphanThatDoesNotParse(t *testing.T) {
	dir := scratch(t)
	writeFiles(t, dir, map[string]string{"bad.templ": "package bad\n\n//templstack:page\ntempl Bad() {\n\t<p>\n}\n"})
	if status, stderr := runIn(t, dir, "generate"); status != 1 || strings.Count(stderr, "\n") != 1 || strings.Contains(stderr, "route tree") {
		t.Errorf("status %d, standard error:\n%s", status, stderr)
	}
}

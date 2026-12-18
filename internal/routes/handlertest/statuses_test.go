package handlertest_test

import (
	"bytes"
	"flag"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/yspoof/templstack/internal/routes"
	"github.com/yspoof/templstack/internal/routes/handlertest/testdata/statuses"
	"github.com/yspoof/templstack/internal/routes/handlertest/testdata/statusesplain"
)

// update rewrites the route handlers of the trees in testdata, as for the
// golden files of internal/routes.
var update = flag.Bool("update", os.Getenv("UPDATE_GOLDEN") == "1", "rewrite the route handlers of testdata")

// pkgPath is the import path of this package's directory.
const pkgPath = "github.com/yspoof/templstack/internal/routes/handlertest/"

// statusTrees are the route trees of testdata. They run on the real package
// ui, which the golden trees of internal/routes do not, but for realui and
// realplain: their pages fail with statuses they choose.
var statusTrees = []string{"testdata/statuses", "testdata/statusesplain"}

// currentHandler generates the route handler of the tree at root with the
// default configuration, templ and the real package ui, and keeps the
// tree's handler file equal to it; UPDATE_GOLDEN=1 rewrites the file.
func currentHandler(t *testing.T, root string) []byte {
	t.Helper()
	fset := token.NewFileSet()
	var dirs []routes.Dir
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil || !d.IsDir() {
			return err
		}
		rel, _ := filepath.Rel(root, p)
		dir := routes.Dir{Rel: filepath.ToSlash(rel), ImportPath: pkgPath + filepath.ToSlash(p)}
		if dir.Rel == "." {
			dir.Rel, dir.Root = "", true
		}
		names, err := filepath.Glob(filepath.Join(p, "*.go"))
		if err != nil {
			return err
		}
		for _, name := range names {
			if strings.HasSuffix(name, "_test.go") || filepath.Base(name) == routes.FileName {
				continue
			}
			file, err := parser.ParseFile(fset, name, nil, parser.ParseComments|parser.SkipObjectResolution)
			if err != nil {
				return err
			}
			dir.Package = file.Name.Name
			dir.Files = append(dir.Files, routes.File{Name: filepath.Base(name), Syntax: file})
		}
		dirs = append(dirs, dir)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	got, err := routes.Generate(routes.Config{Fset: fset}, dirs)
	if err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(root, routes.FileName)
	if *update {
		if err := os.WriteFile(file, got, 0o666); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Errorf("%s is not what the generator writes; rewrite it with UPDATE_GOLDEN=1", file)
	}
	return got
}

// TestStatusTreesAreCurrent keeps the route handlers of testdata equal to
// what the generator writes for them; UPDATE_GOLDEN=1 rewrites them.
func TestStatusTreesAreCurrent(t *testing.T) {
	for _, root := range statusTrees {
		// A chosen status needs nothing of the generated code.
		if bytes.Contains(currentHandler(t, root), []byte("Fail")) {
			t.Errorf("the handler of %s names Fail", root)
		}
	}
}

// regionComment is a comment around the page region (ui.PageRegion).
var regionComment = regexp.MustCompile(`<!--(/?)ts& [A-Z2-7]{26}( page)?-->`)

// regions returns body with the start of the page region written "[" and
// its end "]".
func regions(body string) string {
	return regionComment.ReplaceAllStringFunc(body, func(c string) string {
		if strings.HasPrefix(c, "<!--/") {
			return "]"
		}
		return "["
	})
}

// TestChosenStatuses: a page or layout that fails with ui.Fail gets the
// nearest error page from its directory with the status it chose, and the
// page header, falling back as for a failed page; without error pages, the
// plain answer of the status, without the page header.
func TestChosenStatuses(t *testing.T) {
	for _, c := range []struct {
		method, path string
		status       int
		body         string
	}{
		{"GET", "/", 200, "<main>[home]</main>"},
		{"GET", "/posts/8", 200, "<main><posts>[post 8]</posts></main>"},
		// Forbidden below posts: the error page of posts, in its layouts.
		{"GET", "/posts/7", 403, "<main><posts>[posts oops 403]</posts></main>"},
		{"HEAD", "/posts/7", 403, ""},
		{"GET", "/posts/x", 404, "<main><posts>[posts oops 404]</posts></main>"},
		// A chosen status at the root.
		{"GET", "/gone", 410, "<main>[oops 410]</main>"},
		// A guard in a layout: the error page of admin fails inside the same
		// layout, so the root's renders, with the guard's status.
		{"GET", "/admin", 401, "<main>[oops 401]</main>"},
		{"GET", "/admin/nothing", 404, "<main>[oops 404]</main>"},
		// An error page that fails with a status of its own: the next one up,
		// with the page's status.
		{"GET", "/strict/denied", 403, "<main>[oops 403]</main>"},
		{"GET", "/strict/nothing", 404, "<main>[oops 404]</main>"},
	} {
		rec := request(statuses.Handler(), c.method, c.path)
		_, header := rec.Header()["X-Templstack-Page"]
		if rec.Code != c.status || c.method != "HEAD" && regions(rec.Body.String()) != c.body || !header {
			t.Errorf("%s %s: %d %q, page header %v; want %d %q and the header", c.method, c.path, rec.Code, regions(rec.Body.String()), header, c.status, c.body)
		}
	}
	for _, c := range []struct {
		path   string
		status int
		body   string
	}{
		{"/denied", 403, "Forbidden\n"},
		{"/nothing", 404, "404 page not found\n"},
	} {
		rec := request(statusesplain.Handler(), "GET", c.path)
		_, header := rec.Header()["X-Templstack-Page"]
		if rec.Code != c.status || rec.Body.String() != c.body || header || rec.Header().Get("Content-Type") != "text/plain; charset=utf-8" {
			t.Errorf("GET %s: %d %q, headers %v; want %d %q in plain text, no page header", c.path, rec.Code, rec.Body.String(), rec.Header(), c.status, c.body)
		}
	}
}

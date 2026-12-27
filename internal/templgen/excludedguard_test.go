package templgen

import (
	"bytes"
	"go/build"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// guardGo is a file of admin whose Guard is marked as its middleware.
const guardGo = "package admin\n\nimport \"net/http\"\n\n//templstack:middleware\nfunc Guard(next http.Handler) http.Handler { return next }\n"

// guardedTree returns a module with a route tree whose directory admin
// holds a page, and files.
func guardedTree(t *testing.T, files map[string]string) string {
	files["app.templ"] = "package app\n\n//templstack:page\ntempl Home() {\n\t<p>home</p>\n}\n"
	files["admin/page.templ"] = "package admin\n\n//templstack:page\ntempl Index() {\n\t<p>admin</p>\n}\n"
	return tempModule(t, files)
}

// TestMiddlewareInAFileTheGeneratingBuildLeavesOut: the generator reads the
// Go files that its own build includes. A //templstack:middleware in another
// file, which a build with its tag or for its system compiles, is an error:
// the route handler would be written without the guard, and the directory
// would be public. The error names the file, its constraint and the
// function. It is none where a file that is read marks a function of the
// same name: the handler calls whichever of the two a build compiles. The
// two marks must be the same, since the handler is one for every build.
func TestMiddlewareInAFileTheGeneratingBuildLeavesOut(t *testing.T) {
	const production, development = "//go:build production\n\n", "//go:build !production\n\n"
	public := strings.Replace(guardGo, ":middleware", ":middleware publiccode", 1)
	unmarked := strings.Replace(guardGo, "//templstack:middleware\n", "", 1)
	for name, c := range map[string]struct {
		files map[string]string
		want  []string // what the error holds; none: the handler calls Guard
	}{
		"read":             {map[string]string{"admin/guard.go": guardGo}, nil},
		"a pair":           {map[string]string{"admin/guard_prod.go": production + guardGo, "admin/guard_dev.go": development + guardGo}, nil},
		"a pair, template": {map[string]string{"admin/guard_prod.go": production + guardGo, "admin/guard.templ": guardGo + "\ntempl None() {\n}\n"}, nil},
		"a build tag":      {map[string]string{"admin/guard.go": production + guardGo}, []string{"admin/guard.go:7:1: middleware Guard is in guard.go", "(//go:build production)"}},
		"a +build line":    {map[string]string{"admin/guard.go": "// +build production\n\n" + guardGo}, []string{"middleware Guard is in guard.go", "(// +build production)"}},
		"another system":   {map[string]string{"admin/guard_plan9.go": guardGo}, []string{"admin/guard_plan9.go:5:1: middleware Guard is in guard_plan9.go", "(the system or architecture in its name)"}},
		"a name, and a tag that holds": {map[string]string{"admin/guard_plan9.go": development + guardGo},
			[]string{"(the system or architecture in its name)"}},
		"both, by the tag":            {map[string]string{"admin/guard.go": production + guardGo, "admin/open.go": development + "package admin\n"}, []string{"middleware Guard"}},
		"a pair without the mark":     {map[string]string{"admin/guard_prod.go": production + guardGo, "admin/guard_dev.go": development + unmarked}, []string{"middleware Guard is in guard_prod.go"}},
		"a pair of two names":         {map[string]string{"admin/guard_prod.go": production + guardGo, "admin/guard_dev.go": development + strings.ReplaceAll(guardGo, "Guard", "Open")}, []string{"middleware Guard is in guard_prod.go"}},
		"a pair in another directory": {map[string]string{"admin/guard.go": production + guardGo, "guard.go": strings.Replace(guardGo, "package admin", "package app", 1)}, []string{"middleware Guard is in guard.go"}},
		"publiccode":                  {map[string]string{"admin/guard.go": production + public}, []string{"middleware Guard"}},
		"a pair, publiccode in both":  {map[string]string{"admin/guard_prod.go": production + public, "admin/guard_dev.go": development + public}, nil},
		"a pair, publiccode where it is read": {map[string]string{"admin/guard_prod.go": production + guardGo, "admin/guard_dev.go": development + public},
			[]string{"admin/guard_prod.go:7:1: middleware Guard is marked //templstack:middleware in guard_prod.go and //templstack:middleware publiccode in guard_dev.go: the marks of the two files must be the same"}},
		"a pair, publiccode where it is not": {map[string]string{"admin/guard_prod.go": production + public, "admin/guard_dev.go": development + guardGo},
			[]string{"is marked //templstack:middleware publiccode in guard_prod.go and //templstack:middleware in guard_dev.go"}},
		"no other file in a directory": {map[string]string{"admin/users/guard.go": production + guardGo}, []string{"admin/users/guard.go:7:1: middleware Guard"}},
		"a blank line after the mark": {map[string]string{"admin/guard.go": production + strings.Replace(guardGo, ":middleware\n", ":middleware\n\n", 1)},
			[]string{"admin/guard.go:7:1: //templstack:middleware must be in the doc comment of a function declaration: directly above it, with no blank line between", "guard.go is a file the generator does not read (//go:build production)"}},
		"above a var": {map[string]string{"admin/guard.go": production + strings.Replace(guardGo, "func Guard(next http.Handler) http.Handler {", "var Guard = func(next http.Handler) http.Handler {", 1)},
			[]string{"admin/guard.go:7:1: //templstack:middleware must be in the doc comment of a function declaration"}},
		"above a method": {map[string]string{"admin/guard.go": production + strings.Replace(guardGo, "//templstack:middleware\nfunc Guard", "type T struct{}\n\n//templstack:middleware\nfunc (T) Guard", 1)},
			[]string{"admin/guard.go:9:1: //templstack:middleware marks a method; it must mark a function"}},
		"a pair, a blank line in the unread": {map[string]string{"admin/guard_dev.go": development + guardGo, "admin/guard_prod.go": production + strings.Replace(guardGo, ":middleware\n", ":middleware\n\n", 1)},
			[]string{"admin/guard_prod.go:7:1: //templstack:middleware must be in the doc comment"}},
		"does not parse": {map[string]string{"admin/guard.go": production + guardGo + "func (\n"}, []string{"admin/guard.go:7:1: //templstack:middleware is in a file that the generator does not read and that does not parse"}},
	} {
		t.Run(name, func(t *testing.T) { // tempModule changes the directory
			dir := guardedTree(t, c.files)
			out, err := routesSource(dir)
			if c.want == nil {
				if err != nil || !bytes.Contains(out.Source, []byte("templstackr_admin.Guard)")) {
					t.Errorf("error %v, want a handler that calls Guard", err)
				}
				return
			}
			wantError(t, err, c.want...)
		})
	}
}

// wantError reports an error that is not one alone that holds every one of
// want.
func wantError(t *testing.T, err error, want ...string) {
	t.Helper()
	if err == nil {
		t.Errorf("no error, want one that holds %q", want)
		return
	}
	for _, w := range want {
		if !strings.Contains(err.Error(), w) || strings.Contains(err.Error(), "\n") {
			t.Errorf("error %v\nwant one that holds %q", err, w)
		}
	}
}

// A file whose middleware no build of the package compiles, or that marks
// none, is no error: a test file, a name the go command ignores, a file
// with other functions or with the mark's text in a string.
func TestLeftOutFilesWithoutLostMiddleware(t *testing.T) {
	const production = "//go:build production\n\n"
	dir := guardedTree(t, map[string]string{
		"admin/guard_test.go": guardGo,
		"admin/_guard.go":     guardGo,
		"admin/.guard.go":     guardGo,
		"admin/audit.go":      production + "package admin\n\n// Audit is not marked.\nfunc Audit() {}\n",
		"admin/note.go":       production + "package admin\n\nconst note = `\n//templstack:middleware\n`\n",
		"admin/broken.go":     production + "package admin\n\nfunc (\n",
	})
	if _, err := routesSource(dir); err != nil {
		t.Error(err)
	}
}

// Without cgo a file that imports "C" is left out, as go build leaves it
// out; a build with cgo compiles its guard.
func TestMiddlewareInACgoFileWithoutCgo(t *testing.T) {
	enabled := build.Default.CgoEnabled
	t.Cleanup(func() { build.Default.CgoEnabled = enabled })
	build.Default.CgoEnabled = false
	dir := guardedTree(t, map[string]string{"admin/guard.go": strings.Replace(guardGo, "import", "import \"C\"\n\nimport", 1)})
	_, err := routesSource(dir)
	wantError(t, err, "middleware Guard is in guard.go", `(import "C", with cgo off)`)
}

// The go command compiles a Go file that is a symbolic link, which the
// generator does not read: a guard or an attachment in one is lost alike.
func TestMiddlewareInALinkedFile(t *testing.T) {
	link := func(t *testing.T, files map[string]string) string {
		dir := guardedTree(t, files)
		if err := os.Symlink(filepath.Join("..", "shared.txt"), filepath.Join(dir, "admin", "guard.go")); err != nil {
			t.Skip(err)
		}
		return dir
	}
	t.Run("alone", func(t *testing.T) {
		_, err := routesSource(link(t, map[string]string{"shared.txt": guardGo}))
		wantError(t, err, "admin/guard.go:5:1: middleware Guard is in guard.go", "(a symbolic link)")
	})
	t.Run("no mark", func(t *testing.T) {
		if _, err := routesSource(link(t, map[string]string{"shared.txt": "package admin\n"})); err != nil {
			t.Error(err)
		}
	})
}

// An attachment in a file that is not read is lost: the attached package
// would be served without the middleware of the directory. The route tree
// refuses one in a file with a constraint in the builds that read it, so
// this holds also beside a file that attaches the same package.
func TestAttachInAFileTheGeneratingBuildLeavesOut(t *testing.T) {
	const attach = "//templstack:attach example.com/fifo/kit\n\npackage admin\n"
	for name, files := range map[string]map[string]string{
		"admin/attach.go":       {"admin/attach.go": "//go:build production\n\n" + attach},
		"admin/attach_plan9.go": {"admin/attach_plan9.go": attach, "admin/attach.go": attach},
		"admin/below_plan9.go":  {"admin/below_plan9.go": "package admin\n\n//templstack:attach example.com/fifo/kit\n"},
	} {
		t.Run(name, func(t *testing.T) {
			files["site/app.templ"] = "package site\n\n//templstack:page\ntempl Home() {\n\t<p>home</p>\n}\n"
			files["kit/kit.go"] = "package kit\n"
			for _, f := range []string{"admin/attach.go", "admin/attach_plan9.go", "admin/below_plan9.go"} {
				if content, ok := files[f]; ok {
					delete(files, f)
					files["site/"+f] = content
				}
			}
			files["site/admin/guard.go"] = guardGo
			_, err := routesSource(filepath.Join(tempModule(t, files), "site"))
			if strings.Contains(name, "below") {
				wantError(t, err, name+":3:1: //templstack:attach must be above the package clause: put it in the comment above package admin", "below_plan9.go is a file the generator does not read")
				return
			}
			wantError(t, err, name, "//templstack:attach is in "+filepath.Base(name)+", which the generator does not read")
		})
	}
}

// A //templstack:server above the package clause keeps the pages of its
// directory out of the browser's code, which is public. The generator reads
// it in the files of its own build alone, so in another file it is lost in
// every build: an error, unless a file that is read has one too.
func TestServerMarkInAFileTheGeneratingBuildLeavesOut(t *testing.T) {
	const doc = "//go:build production\n\n//templstack:server it holds the plan\npackage admin\n"
	const read = "//templstack:server it holds the plan\npackage admin\n"
	for name, c := range map[string]struct {
		files map[string]string
		want  string
	}{
		"alone":                   {map[string]string{"admin/doc.go": doc}, "admin/doc.go:3:1: //templstack:server is in doc.go, which the generator does not read (//go:build production)"},
		"beside one that is read": {map[string]string{"admin/doc.go": doc, "admin/server.go": read}, ""},
		"beside a template's":     {map[string]string{"admin/doc.go": doc, "admin/part.templ": read + "\ntempl Part() {\n\t<p>part</p>\n}\n"}, ""},
		"beside a component's":    {map[string]string{"admin/doc.go": doc, "admin/part.templ": "package admin\n\n//templstack:server\ntempl Part() {\n\t<p>part</p>\n}\n"}, "//templstack:server is in doc.go"},
		"misspelled":              {map[string]string{"admin/doc.go": strings.Replace(doc, "//templstack:server", "//templstack: server", 1)}, "admin/doc.go:3:1: //templstack: server has white space after the colon"},
		"of a function":           {map[string]string{"admin/doc.go": "//go:build production\n\npackage admin\n\n//templstack:server\nfunc F() {}\n"}, ""},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := routesSource(guardedTree(t, c.files))
			if c.want == "" {
				if err != nil {
					t.Error(err)
				}
				return
			}
			wantError(t, err, c.want)
		})
	}
}

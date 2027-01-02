package templgen

import (
	"errors"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/yspoof/templstack/internal/routes"
)

// treeMisspelled returns what internal/routes says of the spelling of
// comment, above the package clause of a file of a route tree or in the doc
// comment of a function of it, or "".
func treeMisspelled(t *testing.T, comment string, place markPlace) string {
	t.Helper()
	src := "package app\n\nfunc F() {}\n"
	if place == abovePackage {
		src = comment + "\n\n" + src
	} else {
		src = strings.Replace(src, "func", comment+"\nfunc", 1)
	}
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "app.go", src, parser.ParseComments)
	if err != nil {
		t.Fatal(err)
	}
	_, err = routes.GenerateOutput(routes.Config{Fset: fset}, []routes.Dir{{ImportPath: "example.com/app", Package: "app", Root: true, Files: []routes.File{{Name: "app.go", Syntax: f}}}})
	list, _ := errors.AsType[routes.ErrorList](err)
	for _, e := range list {
		if strings.Contains(e.Msg, "white space after the colon, so gofmt") || strings.HasPrefix(e.Msg, "this comment reads as") {
			return e.Msg
		}
	}
	return ""
}

// TestMarkSpellingAsTheRouteTree: the generator's check of a mark's
// spelling says of a comment what the route tree's does, in the same words:
// of white space after the colon, whatever the word, and of a near spelling
// of a middleware or an attach mark. The near spellings of the other marks
// it reads are the generator's alone.
func TestMarkSpellingAsTheRouteTree(t *testing.T) {
	own := 0
	for _, spelling := range []string{
		"//templstack:%s", "//templstack: %s", "//templstack:\t%s", "//templstack:  %s  ", "//templstack:%sx", "//templstack: %sx",
		"// templstack:%s", "//\ttemplstack:%s", "//templstack :%s", "// templstack : %s", "/* templstack:%s */", "/*templstack:%s*/", "/*\ntemplstack:%s\n*/",
		"//templstack:\u00a0%s", "//\u00a0templstack:%s", "//Templstack:%s", "// templstack:%s.", "// templstack %s", "//templstack:", "// templstack:", "//templstack: ",
		"// see templstack:%s", "// //templstack:%s", "/*\n//templstack:%s\n*/",
	} {
		for _, words := range []string{"", " x", " a.example/x", " publiccode", " a.example/x b.example/y", " a.example/x and more", " root ssr=false", " it holds the plan"} {
			for _, word := range []string{"middleware", "attach", "server", "page", "links", "other"} {
				comment := strings.ReplaceAll(spelling, "%s", word+words)
				for _, place := range []markPlace{abovePackage, inFuncDoc} {
					here, tree := misspelledMark(comment, place), treeMisspelled(t, comment, place)
					if tree == "" && here != "" && word != "middleware" && word != "attach" && strings.HasPrefix(here, "this comment reads as") {
						own++
						continue
					}
					if here != tree {
						t.Errorf("%q, place %d: %q, the route tree says %q", comment, place, here, tree)
					}
				}
			}
		}
	}
	if own == 0 {
		t.Error("no near spelling of the generator's own marks")
	}
}

// TestNearSpellingsOfTheGeneratorsMarks: which comments read as a mark that
// only the generator refuses a near spelling of, by place.
func TestNearSpellingsOfTheGeneratorsMarks(t *testing.T) {
	for _, c := range []struct {
		comment string
		place   markPlace
		want    bool
	}{
		{"// templstack:server", abovePackage, true},
		{"// templstack:server", inFuncDoc, true},
		{"// templstack:server secret", inFuncDoc, true},
		{"// templstack:server keeps it there", inFuncDoc, true},
		{"// templstack: server it holds the plan", abovePackage, true},
		{"/* templstack:server it holds the plan */", inFuncDoc, true},
		{"// templstack:server it holds the plan", elsewhere, false},
		{"// templstack:serverless is another word", inFuncDoc, false},
		{"// templstack:server", elsewhere, false},
		{"// templstack:page root ssr=false", inFuncDoc, true},
		{"// templstack:page root of all", inFuncDoc, false},
		{"// templstack:page", abovePackage, false},
		{"// templstack:layout bare", inFuncDoc, true},
		{"// templstack:error", inFuncDoc, true},
		{"// templstack:error on the document", inFuncDoc, false},
		{"// templstack:static", inTemplate, true},
		{"/* templstack:static */", inTemplate, true},
		{"// templstack:static the list never changes", beforeBlock, true},
		{"// templstack : static the list never changes", beforeBlock, true},
		{"// templstack:static the list never changes", inTemplate, false},
		{"// templstack:static", inFuncDoc, false},
		{"// templstack:navigate", inFuncDoc, false},
		{"// templstack: the fingerprints of the forms", abovePackage, false},
	} {
		if got := misspelledMark(c.comment, c.place); (got != "") != c.want {
			t.Errorf("%q, place %d: %q, want an error: %v", c.comment, c.place, got, c.want)
		}
	}
}

// TestMisspelledMarksOutsideATree: a package that belongs to no route tree
// is refused for a misspelled mark, at its place in the template or the Go
// file: gofmt rewrites //templstack: server above a library's component as
// a comment, and its markup would be public from then on.
func TestMisspelledMarksOutsideATree(t *testing.T) {
	const badge = "templ Badge(s string) {\n\t<b>{ s }</b>\n}\n"
	const spaced = "has white space after the colon"
	for name, c := range map[string]struct {
		file, content string
		want          []string
	}{
		"a component":                 {"kit.templ", "package kit\n\n//templstack: server\n" + badge, []string{"kit/kit.templ:3:1: //templstack: server " + spaced}},
		"rewritten by gofmt":          {"kit.templ", "package kit\n\n// Badge is secret.\n//\n// templstack:server\n" + badge, []string{"kit/kit.templ:5:1: this comment reads as a server mark"}},
		"above the package":           {"kit.templ", "// templstack:server\npackage kit\n\n" + badge, []string{"kit/kit.templ:1:1: this comment reads as a server mark"}},
		"a Go file":                   {"kit.go", "//templstack: server\n\npackage kit\n", []string{"kit/kit.go:1:1: //templstack: server " + spaced}},
		"static":                      {"kit.templ", "package kit\n\ntempl Badge(s string) {\n\t<div>\n\t\t//templstack: static\n\t\tif s != \"\" {\n\t\t\t<b>{ s }</b>\n\t\t}\n\t</div>\n}\n", []string{"kit/kit.templ:5:3: //templstack: static " + spaced}},
		"static, after the slash":     {"kit.templ", "package kit\n\ntempl Badge(s string) {\n\tif s != \"\" {\n\t\t// templstack:static\n\t\tif s != \"a\" {\n\t\t\t<b>{ s }</b>\n\t\t}\n\t}\n}\n", []string{"kit/kit.templ:5:3: this comment reads as a static mark"}},
		"with a reason":               {"kit.templ", "package kit\n\n// templstack: server it holds the plan\n" + badge, []string{"kit/kit.templ:3:1: this comment reads as a server mark"}},
		"a reason, above the package": {"kit.templ", "// templstack: server it holds the plan\npackage kit\n\n" + badge, []string{"kit/kit.templ:1:1: this comment reads as a server mark"}},
		"static with a reason":        {"kit.templ", "package kit\n\ntempl Badge(s string) {\n\t// templstack: static the text never changes\n\n\tif s != \"\" {\n\t\t<b>{ s }</b>\n\t}\n}\n", []string{"kit/kit.templ:4:2: this comment reads as a static mark"}},
		"prose, the mark in the line": {"kit.templ", "package kit\n\n// Badge is marked templstack:server where it holds the plan.\n" + badge, nil},
		"prose, the mark quoted":      {"kit.templ", "package kit\n\n// See //templstack:server it holds the plan, in the docs.\n" + badge, nil},
		"prose, no colon":             {"kit.templ", "package kit\n\n// templstack server renders are for pages that hold the plan.\n" + badge, nil},
		"prose, before a block":       {"kit.templ", "package kit\n\ntempl Badge(s string) {\n\t// Not templstack:static, as the text changes.\n\tif s != \"\" {\n\t\t<b>{ s }</b>\n\t}\n}\n", nil},
	} {
		t.Run(name, func(t *testing.T) { // tempModule changes the directory
			files := map[string]string{"kit/kit.templ": "package kit\n\n" + badge}
			files["kit/"+c.file] = c.content
			_, _, err := sharedRun().Package(filepath.Join(tempModule(t, files), "kit"))
			if c.want == nil {
				if err != nil {
					t.Error(err)
				}
				return
			}
			wantError(t, err, c.want...)
		})
	}
}

// A mark misspelled in a file that the generator does not read, or in one
// that does not parse, is a guard lost as a mark there is.
func TestMisspelledMiddlewareInALeftOutFile(t *testing.T) {
	spaced := strings.Replace(guardGo, "//templstack:middleware", "//templstack: middleware", 1)
	near := strings.Replace(guardGo, "//templstack:middleware", "// templstack:middleware", 1)
	const production = "//go:build production\n\n"
	for name, c := range map[string]struct{ guard, want string }{
		"after the colon":   {production + spaced, "admin/guard.go:7:1: //templstack: middleware has white space after the colon"},
		"after the slashes": {production + near, "admin/guard.go:7:1: this comment reads as a middleware mark"},
		"does not parse":    {production + near + "func (\n", "admin/guard.go:7:1: //templstack:middleware is in a file that the generator does not read and that does not parse"},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := routesSource(guardedTree(t, map[string]string{"admin/guard.go": c.guard}))
			wantError(t, err, c.want)
		})
	}
}

// A tree refused for the spelling of its attach directive still counts as
// the tree of the package it names: a block does not copy its component
// while the tree cannot be read.
func TestMisspelledAttachStillAsked(t *testing.T) {
	for _, mark := range []string{"//templstack: attach", "// templstack:attach"} {
		dir := t.TempDir()
		for name, content := range map[string]string{"go.mod": "module example.com/fifo\n", "app.templ": "package app\n", "attach.go": mark + " example.com/fifo/kit\npackage app\n"} {
			if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o666); err != nil {
				t.Fatal(err)
			}
		}
		if got := attachRoots(dir)[dir]; len(got) != 1 || got[0] != "example.com/fifo/kit" {
			t.Errorf("%s: attaches %q", mark, got)
		}
	}
}

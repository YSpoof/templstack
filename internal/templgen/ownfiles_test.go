package templgen

import (
	"bytes"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/yspoof/templstack/internal/routes"
	"github.com/yspoof/templstack/internal/styles"
)

// ownTree is a module whose root is a route tree with a links package and a
// package of components, which has a forms file.
func ownTree(t *testing.T) string {
	return tempModule(t, map[string]string{
		"app.templ":     "package app\n\nimport \"example.com/fifo/kit\"\n\n//templstack:page\ntempl Home() {\n\t@kit.Badge(\"new\")\n}\n",
		"kit/kit.templ": "package kit\n\ntempl Badge(s string) {\n\t<b>{ s }</b>\n}\n",
		"links/use.go":  "//templstack:links\npackage links\n\n// Start is the address of the home page.\nvar Start = Home()\n",
	})
}

// generateOwn generates the packages of ownTree in one run, as the command
// does, and returns the files by path.
func generateOwn(t *testing.T, dir string) map[string][]byte {
	t.Helper()
	g := NewRun()
	out := map[string][]byte{}
	keep := func(dir string, files map[string][]byte, err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		if err := g.Provide(dir, files); err != nil {
			t.Fatal(err)
		}
		for name, content := range files {
			out[filepath.Join(dir, name)] = content
		}
	}
	links, src, err := Links(dir)
	if err != nil {
		t.Fatal(err)
	}
	files, _, err := g.LinksPackage(links, src)
	keep(links, files, err)
	files, _, err = g.Package(filepath.Join(dir, "kit"))
	keep(filepath.Join(dir, "kit"), files, err)
	files, _, err = g.RootPackage(dir)
	keep(dir, files, err)
	return out
}

// A generated file whose line breaks a checkout turned into CR LF, or that
// a crash left empty, is the generator's: no run takes it for hand-written
// Go, and each writes it as it was.
func TestOwnFilesWithCRLFOrEmpty(t *testing.T) {
	for name, change := range map[string]func(string) string{
		"CR LF": func(s string) string { return strings.ReplaceAll(s, "\n", "\r\n") },
		"empty": func(string) string { return "" },
	} {
		t.Run(name, func(t *testing.T) { // tempModule changes the directory
			dir := ownTree(t)
			want := generateOwn(t, dir)
			for _, own := range []string{routes.FileName, "links/" + routes.LinksFileName, "kit/" + FormsFile, "kit/kit_templ.go"} {
				if want[filepath.Join(dir, own)] == nil {
					t.Fatalf("%s is not generated: %q", own, slices.Sorted(maps.Keys(want)))
				}
			}
			for path, content := range want {
				if err := os.WriteFile(path, []byte(change(string(content))), 0o666); err != nil {
					t.Fatal(err)
				}
			}
			got := generateOwn(t, dir)
			if !maps.EqualFunc(got, want, func(a, b []byte) bool { return string(a) == string(b) }) {
				t.Errorf("a run over the changed files writes others:\n%s\nwant\n%s", got, want)
			}
		})
	}
}

// An empty file at the name of a generated one, in a directory where the
// generator writes none or has not written it yet, is no Go to read: the
// command writes the styles file after the packages are generated.
func TestEmptyOwnFilesNotRead(t *testing.T) {
	dir := ownTree(t)
	for _, name := range []string{styles.GoFile, "kit/" + routes.LinksFileName, "kit/" + routes.FileName} {
		if err := os.WriteFile(filepath.Join(dir, name), nil, 0o666); err != nil {
			t.Fatal(err)
		}
	}
	generateOwn(t, dir)
}

// Stale and included judge a generated file by its header without the line
// break; a file with other content is hand-written.
func TestHeaderWithoutLineBreak(t *testing.T) {
	dir := t.TempDir()
	for name, header := range map[string]string{routes.FileName: routes.Header, routes.LinksFileName: routes.Header, FormsFile: Header, "gone_templ.go": Header} {
		path := filepath.Join(dir, name)
		for content, want := range map[string]bool{
			header + "\npackage p\n":                                 false,
			strings.ReplaceAll(header+"\npackage p\n", "\n", "\r\n"): false,
			"package p\n": true,
			strings.TrimSuffix(header, ".\n") + " by hand\n\npackage p\n": true,
		} {
			if err := os.WriteFile(path, []byte(content), 0o666); err != nil {
				t.Fatal(err)
			}
			if got := included(path); got != want {
				t.Errorf("%s, %q: taken for hand-written Go: %v, want %v", name, content, got, want)
			}
		}
	}
}

// A hand-written file at the name of the route handler is Go that every
// build compiles: its guard is read as that of any file. The generator's
// own, left where a root was, and an empty one are not read.
func TestHandWrittenFileAtTheHandlersName(t *testing.T) {
	for name, c := range map[string]struct {
		content string
		guarded bool
	}{
		"hand-written": {guardGo, true},
		"generated":    {routes.Header + "\n" + guardGo, false},
		"empty":        {"", false},
	} {
		t.Run(name, func(t *testing.T) {
			out, err := routesSource(guardedTree(t, map[string]string{"admin/" + routes.FileName: c.content}))
			if err != nil {
				t.Fatal(err)
			}
			if got := bytes.Contains(out.Source, []byte("templstackr_admin.Guard)")); got != c.guarded {
				t.Errorf("the handler calls Guard: %v, want %v", got, c.guarded)
			}
		})
	}
	t.Run("left out", func(t *testing.T) {
		_, err := routesSource(guardedTree(t, map[string]string{"admin/" + routes.FileName: "//go:build production\n\n" + guardGo}))
		wantError(t, err, "middleware Guard is in "+routes.FileName)
	})
}

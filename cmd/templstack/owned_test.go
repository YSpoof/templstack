package main

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/yspoof/templstack/internal/routes"
	"github.com/yspoof/templstack/internal/templgen"
)

// The generator owns a name where it writes the file: the route handler in
// the root of a tree, the links file in the links package, both stylesheet
// files in a root with styles/app.css. A file of such a name there that
// does not start with the generator's header is the application's: it is
// refused, not overwritten, and nothing of its tree is written (as
// TestFormsFileName has it for forms_templstack.go).
func TestHandWrittenNotOverwritten(t *testing.T) {
	useFake(t)
	for _, c := range []struct{ path, content string }{
		{routes.FileName, "package site\n\nconst handWritten = true\n"},
		{"links/" + routes.LinksFileName, "package links\n\nconst handWritten = true\n"},
		{stylesCSS, "p{color:red}\n"},
		{stylesGo, "package site\n\nconst handWritten = true\n"},
	} {
		dir := styledTree(t)
		writeFiles(t, dir, map[string]string{"links/links.go": linksGo, c.path: c.content})
		before := allFiles(t, dir)
		status, stderr := runIn(t, dir, "generate")
		if want := filepath.FromSlash(c.path) + ":1:1: the generator writes " + filepath.Base(c.path) + " here"; status != 1 || !strings.Contains(stderr, want) {
			t.Errorf("%s: status %d, standard error:\n%s\nwant 1 and %q", c.path, status, stderr, want)
		}
		if got := readFile(t, filepath.Join(dir, c.path)); got != c.content {
			t.Errorf("%s: the hand-written file changed:\n%s", c.path, got)
		}
		sameFiles(t, allFiles(t, dir), before)
	}
}

// A file at such a name that cannot be read may be hand-written: it is
// refused too, not renamed over.
func TestUnreadableNotOverwritten(t *testing.T) {
	if runtime.GOOS == "windows" || os.Geteuid() == 0 {
		t.Skip("every file can be read here")
	}
	dir := copyOf(t, "testdata/routetree")
	const handWritten = "package site\n\nconst handWritten = true\n"
	writeFiles(t, dir, map[string]string{routes.FileName: handWritten})
	path := filepath.Join(dir, routes.FileName)
	if err := os.Chmod(path, 0); err != nil {
		t.Fatal(err)
	}
	status, stderr := runIn(t, dir, "generate")
	if want := routes.FileName + ":1:1: the generator writes " + routes.FileName + " here, and cannot read this file"; status != 1 || !strings.Contains(stderr, want) {
		t.Errorf("status %d, standard error:\n%s\nwant 1 and %q", status, stderr, want)
	}
	if mode := modeOf(t, path); mode != 0 {
		t.Errorf("mode %v: the file was replaced", mode)
	}
	if err := os.Chmod(path, 0o644); err != nil {
		t.Fatal(err)
	}
	if got := readFile(t, path); got != handWritten {
		t.Errorf("the hand-written file changed:\n%s", got)
	}
	if files := generated(t, dir); len(files) > 0 {
		t.Errorf("the refused tree was written: %d files", len(files))
	}
}

// An empty file at such a name is nobody's work (what a crash or a touch
// left): the generator writes its file there.
func TestEmptyFileAtGeneratedNameWritten(t *testing.T) {
	useFake(t)
	dir := styledTree(t)
	writeFiles(t, dir, map[string]string{routes.FileName: "", stylesCSS: ""})
	generateOK(t, dir)
	for name, header := range map[string]string{routes.FileName: routes.Header, stylesCSS: stylesCSSHeader} {
		if got := readFile(t, filepath.Join(dir, name)); !strings.HasPrefix(got, header) {
			t.Errorf("%s was not generated: %q", name, got)
		}
	}
}

// An empty file at any generated name, in any directory of a tree, also where
// the generator writes none, does not stop the run, nor what it writes: not as
// Go of its package, of an imported one, nor of the route tree. The run writes
// over it, or removes it, as go build would stop at it.
func TestEmptyFilesStopNoRun(t *testing.T) {
	useFake(t)
	dir := styledTree(t)
	importPath, err := templgen.ImportPath(dir)
	if err != nil {
		t.Fatal(err)
	}
	writeFiles(t, dir, map[string]string{
		"links/links.go": linksGo,
		"plain/plain.go": "package plain\n\nconst Title = \"plain\"\n",
		"use/use.templ":  "package use\n\nimport \"" + importPath + "/plain\"\n\ntempl Use() {\n\t<p>{ plain.Title }</p>\n}\n",
	})
	generateOK(t, dir)
	want := allFiles(t, dir)
	for _, sub := range []string{".", "links", "posts", "plain", "use"} {
		for _, name := range append([]string{"gone_templ.go"}, generatedNames...) {
			writeFiles(t, dir, map[string]string{filepath.Join(sub, name): ""})
		}
	}
	generateOK(t, dir)
	for name, w := range want {
		if got := readFile(t, filepath.Join(dir, name)); got != string(w.content) {
			t.Errorf("%s after a run over the empty files:\n%q\nwant:\n%q", name, got, w.content)
		}
	}
	for name := range allFiles(t, dir) {
		if _, ok := want[name]; !ok {
			t.Errorf("%s, empty where the generator writes none, is kept", name)
		}
	}
}

// A generated file whose line breaks a checkout turned into CR LF is still
// the generator's: its header counts without the line break, and the run
// writes the file again as it generates it. (The links and forms files are
// judged by the generator, internal/templgen.)
func TestGeneratedWithCRLFWrittenAgain(t *testing.T) {
	useFake(t)
	dir := styledTree(t)
	generateOK(t, dir)
	want := map[string]string{}
	for _, name := range []string{routes.FileName, stylesCSS, stylesGo} {
		want[name] = readFile(t, filepath.Join(dir, name))
		writeFiles(t, dir, map[string]string{name: strings.ReplaceAll(want[name], "\n", "\r\n")})
	}
	generateOK(t, dir)
	for name, content := range want {
		if got := readFile(t, filepath.Join(dir, name)); got != content {
			t.Errorf("%s after a run over its CR LF form:\n%q\nwant:\n%q", name, got, content)
		}
	}
}

// A directory at such a name is refused before anything is written, with
// an error that names it: the write phase could only fail at it, after it
// wrote the other files of the tree.
func TestDirectoryAtGeneratedNameRefused(t *testing.T) {
	useFake(t)
	for _, name := range []string{routes.FileName, stylesCSS} {
		dir := styledTree(t)
		if err := os.Mkdir(filepath.Join(dir, name), 0o777); err != nil {
			t.Fatal(err)
		}
		status, stderr := runIn(t, dir, "generate")
		if want := name + ": the generator writes " + name + " here, where a directory stands: rename or remove it\n"; status != 1 || !strings.Contains(stderr, want) {
			t.Errorf("status %d, standard error:\n%s\nwant 1 and %q", status, stderr, want)
		}
		if files := allFiles(t, dir); len(files) != 3 { // app.templ, posts/post.templ, styles/app.css
			t.Errorf("the refused tree was written: %d files", len(files))
		}
	}
}

// A generated file that is stale is removed also when a checkout turned its
// line breaks into CR LF; a hand-written file of the name stays.
func TestStaleWithCRLFRemoved(t *testing.T) {
	useFake(t)
	dir := styledTree(t)
	writeFiles(t, dir, map[string]string{"links/links.go": linksGo})
	generateOK(t, dir)
	stale := []string{routes.FileName, stylesCSS, stylesGo, "links/" + routes.LinksFileName}
	for _, name := range stale {
		writeFiles(t, dir, map[string]string{name: strings.ReplaceAll(readFile(t, filepath.Join(dir, name)), "\n", "\r\n")})
	}
	if err := os.Remove(filepath.Join(dir, "app.templ")); err != nil {
		t.Fatal(err)
	}
	const handWritten = "package other\r\n\r\nconst handWritten = true\r\n"
	writeFiles(t, dir, map[string]string{
		"page.templ":                    "package site\n\ntempl Page() {\n\t<p>page</p>\n}\n",
		"links/links.go":                "package links\n",
		"other/" + routes.LinksFileName: handWritten,
	})
	generateOK(t, dir)
	for _, name := range stale {
		if _, err := os.Stat(filepath.Join(dir, name)); !os.IsNotExist(err) {
			t.Errorf("%s kept (%v)", name, err)
		}
	}
	if got := readFile(t, filepath.Join(dir, "other", routes.LinksFileName)); got != handWritten {
		t.Errorf("the hand-written file changed:\n%q", got)
	}
}

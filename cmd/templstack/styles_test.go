package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"io/fs"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/yspoof/templstack/internal/styles"
	"github.com/yspoof/templstack/internal/styles/fake"
)

const entryCSS = "@import \"tailwindcss\" source(none);\n@source \"../**/*.templ\";\n"

// testBinarySum is the SHA-256 of the test binary, the fake compiler.
var testBinarySum = sync.OnceValue(func() string {
	f, err := os.Open(os.Args[0])
	if err != nil {
		panic(err)
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		panic(err)
	}
	return hex.EncodeToString(h.Sum(nil))
})

// useFake makes the test binary the compiler for one test, vouched for by
// its sum, and returns the file its runs are logged to.
func useFake(t *testing.T) (log string) {
	t.Helper()
	bin, err := filepath.Abs(os.Args[0])
	if err != nil {
		t.Fatal(err)
	}
	log = filepath.Join(t.TempDir(), "log")
	t.Setenv("TEMPLSTACK_TAILWIND", bin)
	t.Setenv("TEMPLSTACK_TAILWIND_SHA256", testBinarySum())
	t.Setenv(fake.Env, log)
	return log
}

// styledTree copies testdata/routetree and adds the entry file.
func styledTree(t *testing.T) string {
	t.Helper()
	dir := copyOf(t, "testdata/routetree")
	writeFiles(t, dir, map[string]string{"styles/app.css": entryCSS})
	return dir
}

// allFiles returns every file under dir with its content and time.
func allFiles(t *testing.T, dir string) snapshot {
	t.Helper()
	files := snapshot{}
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		content, modTime := fileState(t, path)
		rel, _ := filepath.Rel(dir, path)
		files[rel] = struct {
			content []byte
			modTime time.Time
		}{content, modTime}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return files
}

func generateOK(t *testing.T, dir string, args ...string) {
	t.Helper()
	if status, stderr := runIn(t, dir, append([]string{"generate"}, args...)...); status != 0 {
		t.Fatalf("status %d, standard error:\n%s", status, stderr)
	}
}

// TestStylesWritten: the entry file makes generation build the stylesheet
// in the root and write both files; a second run rewrites neither; a class
// added to a template reaches the stylesheet.
func TestStylesWritten(t *testing.T) {
	log := useFake(t)
	dir := styledTree(t)
	generateOK(t, dir)
	css, cssTime := fileState(t, filepath.Join(dir, stylesCSS))
	if want := stylesCSSHeader + fake.Header; string(css) != want {
		t.Errorf("%s = %q, want %q", stylesCSS, css, want)
	}
	goSrc, goTime := fileState(t, filepath.Join(dir, stylesGo))
	for _, want := range []string{stylesGoHeader + "\npackage site\n", "//go:embed styles_templstack.css\nvar templstackStylesheet string\n",
		"func init() { templstackgen.RegisterStyles(templstackStylesheet) }\n"} {
		if !bytes.Contains(goSrc, []byte(want)) {
			t.Errorf("%s lacks %q:\n%s", stylesGo, want, goSrc)
		}
	}
	if got, want := readFile(t, log), dir+"\t-i styles/app.css --minify\n"; got != want {
		t.Errorf("compiler runs %q, want %q", got, want)
	}

	generateOK(t, dir)
	for path, before := range map[string]time.Time{stylesCSS: cssTime, stylesGo: goTime} {
		if _, after := fileState(t, filepath.Join(dir, path)); !after.Equal(before) {
			t.Errorf("the second run rewrote %s", path)
		}
	}

	writeFiles(t, dir, map[string]string{"posts/post.templ": "package posts\n\n//templstack:page\ntempl Post(id int) {\n\t<p class=\"text-red-500\">post</p>\n}\n"})
	generateOK(t, dir)
	if css := readFile(t, filepath.Join(dir, stylesCSS)); !strings.Contains(css, ".text-red-500{}") {
		t.Errorf("%s = %q, want a rule for .text-red-500", stylesCSS, css)
	}
}

// TestStylesFailureKeepsTree: when the compiler fails, the run exits with 1,
// prints its error after the entry's path, and no file of the tree changes.
func TestStylesFailureKeepsTree(t *testing.T) {
	useFake(t)
	dir := styledTree(t)
	generateOK(t, dir)
	writeFiles(t, dir, map[string]string{
		"styles/app.css":   "@import \"missing.css\";\n",
		"posts/post.templ": "package posts\n\n//templstack:page\ntempl Post(id int) {\n\t<p>changed</p>\n}\n",
	})
	before := allFiles(t, dir)
	parent, name := filepath.Split(dir)
	for _, c := range []struct{ wd, prefix string }{{dir, "styles/app.css: tailwindcss: "}, {parent, name + "/styles/app.css: tailwindcss: "}} {
		status, stderr := runIn(t, c.wd, "generate", dir)
		if status != 1 || !strings.HasPrefix(stderr, c.prefix+"Error: Can't resolve 'missing.css'") {
			t.Errorf("in %s: status %d, standard error %q; want 1 and a line starting with %q", c.wd, status, stderr, c.prefix)
		}
		after := allFiles(t, dir)
		sameFiles(t, after, before)
	}
}

// TestStylesNoEntry: without the entry file no compiler is started, none is
// looked for or downloaded, and no stylesheet is written.
func TestStylesNoEntry(t *testing.T) {
	log := useFake(t)
	dir := copyOf(t, "testdata/routetree")
	generateOK(t, dir)
	if _, err := os.Stat(log); !os.IsNotExist(err) {
		t.Errorf("the compiler ran (%v)", err)
	}

	// No override: a download would go to a closed server.
	t.Setenv("TEMPLSTACK_TAILWIND", "")
	closed := httptest.NewServer(nil)
	closed.Close()
	old, oldCache := styles.TailwindRelease, styles.CacheDir
	t.Cleanup(func() { styles.TailwindRelease, styles.CacheDir = old, oldCache })
	styles.TailwindRelease.BaseURL = closed.URL + "/"
	cache := t.TempDir()
	styles.CacheDir = func() (string, error) { return cache, nil }
	generateOK(t, dir)
	for _, name := range []string{stylesCSS, stylesGo} {
		if _, err := os.Stat(filepath.Join(dir, name)); !os.IsNotExist(err) {
			t.Errorf("%s written (%v)", name, err)
		}
	}
	// The same tree with the entry does try the download, and fails.
	writeFiles(t, dir, map[string]string{"styles/app.css": entryCSS})
	if status, stderr := runIn(t, dir, "generate"); status != 1 || !strings.Contains(stderr, "\nstyles/app.css: tailwindcss "+styles.TailwindRelease.Version+": Get ") {
		t.Errorf("with the entry: status %d, standard error %q", status, stderr)
	}
}

// TestStylesStale: when the entry is gone, both generated files go; a file
// of that name without the header stays.
func TestStylesStale(t *testing.T) {
	useFake(t)
	dir := styledTree(t)
	generateOK(t, dir)
	if err := os.Remove(filepath.Join(dir, "styles/app.css")); err != nil {
		t.Fatal(err)
	}
	generateOK(t, dir)
	for _, name := range []string{stylesCSS, stylesGo} {
		if _, err := os.Stat(filepath.Join(dir, name)); !os.IsNotExist(err) {
			t.Errorf("%s kept (%v)", name, err)
		}
	}
	handWritten := map[string]string{stylesCSS: "p{color:red}\n", stylesGo: "package site\n\nconst handWritten = true\n"}
	writeFiles(t, dir, handWritten)
	generateOK(t, dir)
	for name, content := range handWritten {
		if got := readFile(t, filepath.Join(dir, name)); got != content {
			t.Errorf("%s = %q, want the hand-written file", name, got)
		}
	}
}

// TestStylesFreshClone: without the generated files, and with only the Go
// file left, generation writes them and the tree builds (the loader and
// //go:embed).
func TestStylesFreshClone(t *testing.T) {
	useFake(t)
	dir := styledTree(t)
	build := func(what string) {
		t.Helper()
		cmd := exec.Command("go", "build", "-o", os.DevNull, ".")
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%s: go build: %v\n%s", what, err, out)
		}
	}
	generateOK(t, dir)
	build("fresh clone")
	if err := os.Remove(filepath.Join(dir, stylesCSS)); err != nil {
		t.Fatal(err)
	}
	generateOK(t, dir)
	build("Go file without the stylesheet")
}

// TestStylesStaleNotRoot: a directory that is no longer the root of a tree
// (app.templ gone, templates left) loses its generated styles files.
func TestStylesStaleNotRoot(t *testing.T) {
	useFake(t)
	dir := styledTree(t)
	generateOK(t, dir)
	if err := os.Remove(filepath.Join(dir, "app.templ")); err != nil {
		t.Fatal(err)
	}
	writeFiles(t, dir, map[string]string{"page.templ": "package site\n\ntempl Page() {\n\t<p>page</p>\n}\n"})
	generateOK(t, dir)
	for _, name := range []string{stylesCSS, stylesGo} {
		if _, err := os.Stat(filepath.Join(dir, name)); !os.IsNotExist(err) {
			t.Errorf("%s kept (%v)", name, err)
		}
	}
}

// TestDevIgnoresStyles: the development loop ignores the generated styles
// files, as it ignores the route handler (internal/dev's TestIgnoreFunc
// checks the filter with these names).
func TestDevIgnoresStyles(t *testing.T) {
	for _, name := range []string{"styles_templstack.go", "styles_templstack.css"} {
		if !slices.Contains(generatedNames, name) {
			t.Errorf("generated names %v lack %s", generatedNames, name)
		}
	}
}

package main

import (
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/yspoof/templstack/internal/styles"
)

var (
	daisyPlugin = []byte("export default 'plugin';\n")
	daisyTheme  = []byte("export default 'theme';\n")
)

func hexSum(b []byte) string {
	s := sha256.Sum256(b)
	return hex.EncodeToString(s[:])
}

// daisyServer serves the two daisyUI files of v5.0.0 and pins them; bad
// names a file whose pin is wrong. It returns the request counter.
func daisyServer(t *testing.T, bad string) *atomic.Int32 {
	t.Helper()
	var requests atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		switch r.URL.Path {
		case "/v5.0.0/daisyui.mjs":
			rw.Write(daisyPlugin)
		case "/v5.0.0/daisyui-theme.mjs":
			rw.Write(daisyTheme)
		default:
			http.NotFound(rw, r)
		}
	}))
	t.Cleanup(srv.Close)
	sums := map[string]string{"daisyui.mjs": hexSum(daisyPlugin), "daisyui-theme.mjs": hexSum(daisyTheme)}
	if bad != "" {
		sums[bad] = strings.Repeat("0", 64)
	}
	old := styles.DaisyuiRelease
	styles.DaisyuiRelease = styles.Release{Version: "v5.0.0", BaseURL: srv.URL + "/", Sums: sums}
	t.Cleanup(func() { styles.DaisyuiRelease = old })
	return &requests
}

func runDaisy(t *testing.T, wd string, args ...string) (status int, stdout, stderr string) {
	t.Helper()
	return runOut(t, wd, append([]string{"daisyui"}, args...)...)
}

const pluginBlock = "add to styles/app.css:\n@plugin \"./daisyui.mjs\" {\n  themes: light --default, dark --prefersdark;\n}\n"

func TestDaisyuiVendors(t *testing.T) {
	daisyServer(t, "")
	dir := styledTree(t)
	entry := filepath.Join(dir, "styles/app.css")

	status, stdout, stderr := runDaisy(t, dir)
	want := "templstack: wrote styles/daisyui.mjs, styles/daisyui-theme.mjs (daisyUI v5.0.0)\n" + pluginBlock
	if status != 0 || stdout != want || stderr != "" {
		t.Errorf("first: status %d, standard output %q, standard error %q; want 0 and %q", status, stdout, stderr, want)
	}
	for name, content := range map[string][]byte{"daisyui.mjs": daisyPlugin, "daisyui-theme.mjs": daisyTheme} {
		if got := readFile(t, filepath.Join(dir, "styles", name)); got != string(content) {
			t.Errorf("%s = %q", name, got)
		}
	}
	if got := readFile(t, entry); got != entryCSS {
		t.Errorf("the entry changed: %q", got)
	}

	// Again, from a subdirectory of the tree, with the entry loading the
	// plugin: nothing to write, no lines to add.
	loaded := entryCSS + "@plugin \"./daisyui.mjs\" {\n  themes: light --default;\n}\n"
	writeFiles(t, dir, map[string]string{"styles/app.css": loaded})
	status, stdout, _ = runDaisy(t, dir, "posts")
	if want := "templstack: styles/daisyui.mjs, styles/daisyui-theme.mjs unchanged (daisyUI v5.0.0)\n"; status != 0 || stdout != want {
		t.Errorf("again: status %d, standard output %q; want %q", status, stdout, want)
	}

	// An older file is replaced, and named; run from the parent directory.
	writeFiles(t, dir, map[string]string{"styles/daisyui.mjs": "older"})
	parent, name := filepath.Split(dir)
	status, stdout, _ = runDaisy(t, parent, name)
	if want := "templstack: updated " + name + "/styles/daisyui.mjs (daisyUI v5.0.0)\n"; status != 0 || stdout != want {
		t.Errorf("update: status %d, standard output %q; want %q", status, stdout, want)
	}
	if got := readFile(t, entry); got != loaded {
		t.Errorf("the entry changed: %q", got)
	}
}

// One file that does not match its pin: exit 1 and neither file written.
func TestDaisyuiBadSum(t *testing.T) {
	for _, bad := range styles.DaisyuiFiles {
		daisyServer(t, bad)
		dir := styledTree(t)
		status, stdout, stderr := runDaisy(t, dir)
		if status != 1 || stdout != "" || !strings.HasPrefix(stderr, "templstack daisyui: "+bad+": sha256 ") {
			t.Errorf("%s wrong: status %d, standard output %q, standard error %q", bad, status, stdout, stderr)
		}
		for _, name := range styles.DaisyuiFiles {
			if _, err := os.Stat(filepath.Join(dir, "styles", name)); !os.IsNotExist(err) {
				t.Errorf("%s wrong: %s written (%v)", bad, name, err)
			}
		}
		if got := readFile(t, filepath.Join(dir, "styles/app.css")); got != entryCSS {
			t.Errorf("the entry changed: %q", got)
		}
	}
}

// Refusals: no entry file, outside a route tree, wrong usage; none of them
// downloads anything.
func TestDaisyuiRefuses(t *testing.T) {
	requests := daisyServer(t, "")
	tree := copyOf(t, "testdata/routetree")
	outside := t.TempDir()
	for _, c := range []struct {
		wd     string
		args   []string
		status int
		stderr string
	}{
		{tree, nil, 1, "templstack daisyui: styles/app.css not found; create it first (docs/styles.md)\n"},
		{tree, []string{"posts"}, 1, "templstack daisyui: styles/app.css not found; create it first (docs/styles.md)\n"},
		{outside, nil, 1, "templstack daisyui: . is not in a route tree: no app.templ in it or above it\n"},
		{tree, []string{"a", "b"}, 2, usage},
		{tree, []string{"-x"}, 2, usage},
	} {
		status, stdout, stderr := runDaisy(t, c.wd, c.args...)
		if status != c.status || stderr != c.stderr || stdout != "" {
			t.Errorf("%q in %s: status %d, standard output %q, standard error %q; want %d and %q", c.args, c.wd, status, stdout, stderr, c.status, c.stderr)
		}
	}
	if n := requests.Load(); n != 0 {
		t.Errorf("%d requests, want none", n)
	}
	for _, name := range styles.DaisyuiFiles {
		if _, err := os.Stat(filepath.Join(tree, "styles", name)); !os.IsNotExist(err) {
			t.Errorf("%s written (%v)", name, err)
		}
	}
}

// A root whose app.templ is a link, to a template or to nothing, is refused
// as templstack generate refuses it, before any download.
func TestDaisyuiLinkedRootFile(t *testing.T) {
	requests := daisyServer(t, "")
	for _, target := range []string{"nowhere", "posts/post.templ"} {
		tree := styledTree(t)
		link := filepath.Join(tree, "app.templ")
		if err := os.Remove(link); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(target, link); err != nil {
			t.Fatal(err)
		}
		status, stdout, stderr := runDaisy(t, tree)
		if status != 1 || stdout != "" || !strings.HasPrefix(stderr, "templstack daisyui: app.templ is a symbolic link, and links are not read") {
			t.Errorf("%s: status %d, standard output %q, standard error %q", target, status, stdout, stderr)
		}
	}
	if n := requests.Load(); n != 0 {
		t.Errorf("%d requests, want none", n)
	}
}

func TestDaisyuiUsageLine(t *testing.T) {
	status, stderr := runIn(t, ".", "unknown")
	if status != 2 || !strings.Contains(stderr, "templstack daisyui [directory]") || !strings.Contains(stderr, "TEMPLSTACK_TAILWIND, TEMPLSTACK_TAILWIND_SHA256 (see docs/styles.md)") {
		t.Errorf("status %d, standard error %q", status, stderr)
	}
}

// A styles directory that is a link out of the route tree is refused before
// any download: nothing is written where it leads.
func TestDaisyuiStylesLinkOutside(t *testing.T) {
	requests := daisyServer(t, "")
	tree := copyOf(t, "testdata/routetree")
	outside := t.TempDir()
	writeFiles(t, outside, map[string]string{"app.css": entryCSS})
	if err := os.Symlink(outside, filepath.Join(tree, "styles")); err != nil {
		t.Fatal(err)
	}
	status, stdout, stderr := runDaisy(t, tree)
	want := "templstack daisyui: styles leads outside the route tree, to " + outside + "; refusing to write there\n"
	if status != 1 || stdout != "" || stderr != want {
		t.Errorf("status %d, standard output %q, standard error %q; want 1 and %q", status, stdout, stderr, want)
	}
	if n := requests.Load(); n != 0 {
		t.Errorf("%d requests, want none", n)
	}
	if got, _ := os.ReadDir(outside); len(got) != 1 {
		t.Errorf("files outside: %v", got)
	}
}

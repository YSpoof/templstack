package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A linked app.templ is refused: its directory would be the root of a
// route tree whose templates the command does not read through the link,
// so the tree would get no handler and its pages, here one that breaks the
// universal rule, no check, with exit status 0.
func TestLinkedRootFileRefused(t *testing.T) {
	dir := scratch(t)
	writeFiles(t, dir, map[string]string{
		"shared/home.txt":   "package linked\n\n//templstack:page\ntempl Home() {\n\t<p>home</p>\n}\n",
		"posts/index.templ": "package posts\n\nvar all = \"x\"\n\n//templstack:page\ntempl Index() {\n\t<p>{ all }</p>\n}\n",
	})
	link := filepath.Join(dir, "app.templ")
	if err := os.Symlink(filepath.Join(dir, "shared", "home.txt"), link); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Remove(link) })
	for _, args := range [][]string{{"generate"}, {"generate", "posts"}, {"generate", "-explain"}, {"generate", "-mark"}} {
		status, stdout, stderr := runOut(t, dir, args...)
		if status != 1 || stdout != "" || !strings.Contains(stderr, "app.templ is a symbolic link, and links are not read: its route tree would get no handler") {
			t.Errorf("%q: exit status %d, standard output %q, standard error:\n%s", args, status, stdout, stderr)
		}
	}
}

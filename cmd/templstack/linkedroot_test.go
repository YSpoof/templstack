package main

import (
	"fmt"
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

// A linked app.templ in a directory of a tree, to a template or to nothing,
// is told alone, once, and nothing of either tree is written, whatever else
// the directory holds: on a fresh clone the handler of the outer tree
// imports no package without Go files, and an existing one gets no second
// handler.
func TestLinkedRootFileInsideATree(t *testing.T) {
	const want = "admin/app.templ is a symbolic link, and links are not read: its route tree would get no handler and its pages no check; make it a file\n"
	for name, inside := range map[string]map[string]string{
		"a template":              {"admin/index.templ": pageFile("admin", "Index")},
		"a template below":        {"admin/posts/index.templ": pageFile("posts", "Index")},
		"Go and a template below": {"admin/admin.go": "package admin\n", "admin/posts/index.templ": pageFile("posts", "Index")},
		"the link alone":          {},
	} {
		for _, target := range []string{"nowhere", "../home.txt"} {
			for _, existing := range []bool{false, true} {
				t.Run(fmt.Sprintf("%s/%s/existing %v", name, filepath.Base(target), existing), func(t *testing.T) {
					dir := scratch(t)
					writeFiles(t, dir, map[string]string{"app.templ": pageFile("site", "Home"), "home.txt": pageFile("admin", "Start")})
					writeFiles(t, dir, inside)
					if existing {
						generateOK(t, dir)
						// A run that writes the outer tree would change its handler.
						writeFiles(t, dir, map[string]string{"about.templ": pageFile("site", "About")})
					}
					if err := os.MkdirAll(filepath.Join(dir, "admin"), 0o777); err != nil {
						t.Fatal(err)
					}
					if err := os.Symlink(target, filepath.Join(dir, "admin", "app.templ")); err != nil {
						t.Fatal(err)
					}
					before := allFiles(t, dir)
					for _, args := range [][]string{{"generate"}, {"generate", "admin"}, {"generate", ".", "admin"}} {
						if status, stderr := runIn(t, dir, args...); status != 1 || stderr != want {
							t.Errorf("%q: status %d, standard error:\n%s", args, status, stderr)
						}
					}
					after := allFiles(t, dir)
					sameFiles(t, after, before)
					for name := range after {
						if _, ok := before[name]; !ok {
							t.Errorf("%s written", name)
						}
					}
				})
			}
		}
	}
}

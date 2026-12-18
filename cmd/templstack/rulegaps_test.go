package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The error's line of the components that keep the most pages on the
// server names five at most, by count, then by name: a sixth component is
// left out of it, though its page still counts by class.
func TestUniversalRuleComponentsCap(t *testing.T) {
	dir := scratch(t)
	files := map[string]string{
		"data.go": "package six\n\nimport \"context\"\n\nfunc viewer(ctx context.Context) string { return \"ann\" }\n",
	}
	calls := ""
	for _, name := range []string{"Alpha", "Bravo", "Charlie", "Delta", "Echo", "Foxtrot"} {
		files[strings.ToLower(name)+".templ"] = fmt.Sprintf("package six\n\ntempl %s() {\n\t<p>{ viewer(ctx) }</p>\n}\n", name)
		calls += "\t@" + name + "()\n"
	}
	files["app.templ"] = "package six\n\n//templstack:page\ntempl All() {\n" + calls + "}\n"
	files["more.templ"] = "package six\n\n//templstack:page\ntempl More() {\n\t@Foxtrot()\n}\n"
	writeFiles(t, dir, files)
	status, stderr := runIn(t, dir, "generate")
	six := filepath.Base(dir) // the package's name in messages: its directory's
	want := fmt.Sprintf("templstack: components that keep the most pages on the server: %[1]s.Foxtrot (2), %[1]s.Alpha (1), %[1]s.Bravo (1), %[1]s.Charlie (1), %[1]s.Delta (1)\n", six)
	if status != 1 || !strings.Contains(stderr, want) || !strings.Contains(stderr, "templstack: 2 pages are not universal; pages per class: callee 2\n") {
		t.Errorf("exit status %d, want 1 and %q in:\n%s", status, want, stderr)
	}
	if strings.Contains(stderr, six+".Echo (") {
		t.Errorf("the sixth component is named:\n%s", stderr)
	}
}

// When the second generation of -mark fails (here a generated file cannot
// be written: a directory stands at its name), the exit status is 1 and
// the marks stay written: they are not rolled back. Once the cause is
// gone, a rerun is safe: it marks nothing more, leaves the files as they
// were, and succeeds.
func TestMarkSecondGenerationFails(t *testing.T) {
	dir := universalCopy(t)
	blocker := filepath.Join(dir, "few_templ.go")
	writeFiles(t, blocker, map[string]string{"keep.txt": "a directory where a generated file goes\n"})
	status, stderr := runIn(t, dir, "generate", "-mark")
	if status != 1 || !strings.Contains(stderr, "templstack: marked 3 pages; generating again\n") || !strings.Contains(stderr, "few_templ.go") {
		t.Fatalf("exit status %d, want 1:\n%s", status, stderr)
	}
	marked := markedContent(t, dir)
	if n := strings.Count(marked, "//templstack:server todo: "); n != 3 {
		t.Fatalf("%d marks left on disk, want 3:\n%s", n, marked)
	}
	if err := os.RemoveAll(blocker); err != nil {
		t.Fatal(err)
	}
	status, stderr = runIn(t, dir, "generate", "-mark")
	if status != 0 || !strings.Contains(stderr, "templstack: marked 0 pages; generating again\n") {
		t.Errorf("rerun: exit status %d:\n%s", status, stderr)
	}
	if again := markedContent(t, dir); again != marked {
		t.Errorf("the rerun edited the marked files:\n%s", again)
	}
	if _, err := os.Stat(filepath.Join(dir, "few_templ.go")); err != nil {
		t.Errorf("the rerun wrote no few_templ.go: %v", err)
	}
}

// pkgDoc is a package clause under a //templstack:server mark with reason.
func pkgDoc(reason string) string {
	return "// Package kept is kept on the server above its package clause.\n//\n//templstack:server" + reason + "\npackage kept\n"
}

// A stale mark above the package clause, with the todo: reason -mark
// writes, warns at the mark when every page it keeps renders alike in the
// browser; a bare one warns with the other text; generation succeeds.
func TestStalePackageMark(t *testing.T) {
	page := "package kept\n\n//templstack:page\ntempl Page() {\n\t<p>page</p>\n}\n"
	for _, c := range []struct{ reason, want string }{
		{" todo: ctxRead", "doc.go:3:1: warning: //templstack:server todo: above package kept is stale: the browser renders its pages as the server does; remove the mark\n"},
		{"", "doc.go:3:1: warning: //templstack:server above package kept keeps on the server pages the browser renders as the server does: " +
			"remove the mark, or write the reason after it\n"},
	} {
		dir := scratch(t)
		writeFiles(t, dir, map[string]string{"doc.go": pkgDoc(c.reason), "app.templ": page})
		status, stderr := runIn(t, dir, "generate")
		if status != 0 || stderr != c.want {
			t.Errorf("reason %q: exit status %d, stderr:\n%s\nwant:\n%s", c.reason, status, stderr, c.want)
		}
	}
}

// -mark places the mark right above the declaration: under a build
// constraint that the file holds, under every line of a directive block
// of two directives; a page in a _test.go file is no page of the tree and
// is not marked; a page with a mode is exempt: csr=false, which reads a
// package variable, and bare ssr=false, which its own check holds to a
// view anyway.
func TestMarkPlacement(t *testing.T) {
	dir := scratch(t)
	files := map[string]string{
		"data.go": "package place\n\nvar greeting = \"hello\"\n",
		"constrained.go": "//go:build linux || darwin || windows || freebsd\n\npackage place\n\nimport \"github.com/a-h/templ\"\n\n" +
			"// Constrained is written in Go.\n//\n//templstack:page\nfunc Constrained() templ.Component { return templ.NopComponent }\n",
		"two.templ":    "package place\n\n// Two has two directives.\n//\n//templstack:page\n//lint:ignore U1000 kept\ntempl Two() {\n\t<p>{ greeting }</p>\n}\n",
		"exempt.templ": "package place\n\n//templstack:page bare ssr=false\ntempl Exempt() {\n\t<p>exempt</p>\n}\n",
		"server.templ": "package place\n\n//templstack:page csr=false\ntempl Server() {\n\t<p>{ greeting }</p>\n}\n",
		"app.templ":    "package place\n\n//templstack:page\ntempl Home() {\n\t<p>home</p>\n}\n",
		"page_test.go": "package place_test\n\nimport \"github.com/a-h/templ\"\n\n//templstack:page\nfunc InTest() templ.Component { return templ.NopComponent }\n",
	}
	writeFiles(t, dir, files)
	status, stderr := runIn(t, dir, "generate", "-mark")
	if status != 0 || !strings.Contains(stderr, "templstack: marked 2 pages; generating again\n") {
		t.Fatalf("exit status %d:\n%s", status, stderr)
	}
	want := map[string]string{
		"constrained.go": strings.Replace(files["constrained.go"], "func Constrained", "//templstack:server todo: goPage\nfunc Constrained", 1),
		"two.templ":      strings.Replace(files["two.templ"], "templ Two()", "//templstack:server todo: packageVar\ntempl Two()", 1),
		"exempt.templ":   files["exempt.templ"],
		"server.templ":   files["server.templ"],
		"page_test.go":   files["page_test.go"],
	}
	for name, w := range want {
		if got := readFile(t, filepath.Join(dir, name)); got != w {
			t.Errorf("%s:\n%s\nwant:\n%s", name, got, w)
		}
	}
}

package main

import (
	"strings"
	"testing"
)

// A package mark that still keeps a page written in Go on the server is
// not stale, though the package's templates render alike in the browser:
// without it the Go page would break the rule.
func TestPackageMarkKeepsGoPage(t *testing.T) {
	dir := scratch(t)
	writeFiles(t, dir, map[string]string{
		"doc.go":    pkgDoc(" todo: goPage"),
		"app.templ": "package kept\n\n//templstack:page\ntempl Page() {\n\t<p>page</p>\n}\n",
		"gopage.go": "package kept\n\nimport \"github.com/a-h/templ\"\n\n//templstack:page\n" +
			"func GoPage() templ.Component { return templ.NopComponent }\n",
	})
	status, stderr := runIn(t, dir, "generate")
	if status != 0 || strings.Contains(stderr, "stale") {
		t.Errorf("exit status %d, stderr:\n%s", status, stderr)
	}
	// Without the mark, the Go page breaks the rule: the mark was needed.
	writeFiles(t, dir, map[string]string{"doc.go": "package kept\n"})
	if status, stderr := runIn(t, dir, "generate"); status != 1 || !strings.Contains(stderr, "GoPage is written in Go") {
		t.Errorf("without the mark: exit status %d, stderr:\n%s", status, stderr)
	}
}

// A Go page with its own mark needs nothing of the package mark, which is
// stale when the package's templates render alike; the Go page's own mark
// is never stale: the generator cannot check the page.
func TestPackageMarkOverMarkedGoPage(t *testing.T) {
	dir := scratch(t)
	writeFiles(t, dir, map[string]string{
		"doc.go":    pkgDoc(" todo: goPage"),
		"app.templ": "package kept\n\n//templstack:page\ntempl Page() {\n\t<p>page</p>\n}\n",
		"gopage.go": "package kept\n\nimport \"github.com/a-h/templ\"\n\n//templstack:page\n//templstack:server todo: goPage\n" +
			"func GoPage() templ.Component { return templ.NopComponent }\n",
	})
	want := "doc.go:3:1: warning: //templstack:server todo: above package kept is stale: the browser renders its pages as the server does; remove the mark\n"
	if status, stderr := runIn(t, dir, "generate"); status != 0 || stderr != want {
		t.Errorf("exit status %d, stderr:\n%s\nwant:\n%s", status, stderr, want)
	}
}

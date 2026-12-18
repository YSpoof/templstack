package main

import (
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// markedFiles are the files of testdata/universal that -mark edits.
var markedFiles = []string{"few.templ", "gopage.go", "stops.templ"}

// markedContent returns the markedFiles of dir, each under a line == NAME.
func markedContent(t *testing.T, dir string) string {
	t.Helper()
	var b strings.Builder
	for _, f := range markedFiles {
		b.WriteString("== " + f + "\n" + readFile(t, filepath.Join(dir, f)))
	}
	return b.String()
}

// Rule "templstack generate -mark": the command writes
// //templstack:server todo: CLASSES on the line above the declaration of
// each page that breaks the universal rule (a template's, a Go page's
// goPage), under its other directives and its doc comment, reports each,
// and generates again, which then passes with the rule on; the edited
// files: testdata/mark_edits.golden. A second run marks nothing.
func TestMark(t *testing.T) {
	dir := universalCopy(t)
	status, stderr := runIn(t, dir, "generate", "-mark")
	if status != 0 {
		t.Fatalf("exit status %d:\n%s", status, stderr)
	}
	name := filepath.Base(dir)
	for _, want := range []string{
		"marked few.templ:6 " + name + ".Few: todo: packageVar\n",
		"marked gopage.go:8 " + name + ".GoPage: todo: goPage\n",
		"marked stops.templ:10 " + name + ".Stops: todo: stmt, ctxRead, packageVar, classItem, fail, callee, serverComponent\n",
		"templstack: marked 3 pages; generating again\n",
	} {
		if !strings.Contains(stderr, want) {
			t.Errorf("no %q in\n%s", want, stderr)
		}
	}
	if strings.Contains(stderr, "is not universal") {
		t.Errorf("the second generation refused a page:\n%s", stderr)
	}
	edits := markedContent(t, dir)
	checkGolden(t, "testdata/mark_edits.golden", []byte(edits))

	status, stderr = runIn(t, dir, "generate", "-mark")
	if status != 0 || !strings.Contains(stderr, "templstack: marked 0 pages; generating again\n") || strings.Contains(stderr, "\nmarked ") {
		t.Errorf("second run: exit status %d:\n%s", status, stderr)
	}
	if markedContent(t, dir) != edits {
		t.Error("the second run edited the files again")
	}
}

// A mark changes no behaviour: the tree that -mark marked generates what
// it generated before, but for the inserted comment line, which the
// generated Go of a template copies, and the template lines below it, one
// further down, that templ writes into the errors of a render.
func TestMarkChangesNothing(t *testing.T) {
	dir := universalCopy(t)
	_, _, before, failure := inMemory(dir)
	if failure != "" {
		t.Fatal(failure)
	}
	if status, stderr := runIn(t, dir, "generate", "-mark"); status != 0 {
		t.Fatalf("exit status %d:\n%s", status, stderr)
	}
	marks := map[string]int{} // the line of the inserted mark, by generated file
	for _, f := range markedFiles {
		for i, line := range strings.Split(readFile(t, filepath.Join(dir, f)), "\n") {
			if stem, ok := strings.CutSuffix(f, ".templ"); ok && strings.HasPrefix(line, "//templstack:server todo: ") {
				marks[stem+"_templ.go"] = i + 1
			}
		}
	}
	_, _, marked, failure := inMemory(dir)
	if failure != "" {
		t.Fatal(failure)
	}
	errorLine := regexp.MustCompile(`, Line: (\d+), Col: `)
	n := 0
	for d, files := range before {
		for name, content := range files {
			got := string(marked[d][name])
			if at, ok := marks[name]; ok {
				got = regexp.MustCompile(`(?m)^//templstack:server todo: .*\n`).ReplaceAllString(got, "")
				got = errorLine.ReplaceAllStringFunc(got, func(m string) string {
					line, _ := strconv.Atoi(errorLine.FindStringSubmatch(m)[1])
					if line > at {
						line--
					}
					return ", Line: " + strconv.Itoa(line) + ", Col: "
				})
			}
			if got != string(content) {
				t.Errorf("%s differs once marked", filepath.Join(d, name))
			}
			n++
		}
	}
	if len(marks) != 2 || n == 0 || len(marked) != len(before) {
		t.Errorf("marks %v, %d files; %d directories marked, %d before", marks, n, len(marked), len(before))
	}
}

// -mark keeps a file's CRLF line endings and inserts under the doc
// comment.
func TestMarkCRLF(t *testing.T) {
	dir := scratch(t)
	page := "package crlf\r\n\r\n// Home reads a package variable.\r\n// It is not universal.\r\n//\r\n//templstack:page\r\ntempl Home() {\r\n\t<p>{ greeting }</p>\r\n}\r\n"
	writeFiles(t, dir, map[string]string{"app.templ": page, "data.go": "package crlf\r\n\r\nvar greeting = \"hello\"\r\n"})
	if status, stderr := runIn(t, dir, "generate", "-mark"); status != 0 {
		t.Fatalf("exit status %d:\n%s", status, stderr)
	}
	want := strings.Replace(page, "templ Home()", "//templstack:server todo: packageVar\r\ntempl Home()", 1)
	if got := readFile(t, filepath.Join(dir, "app.templ")); got != want {
		t.Errorf("got %q\nwant %q", got, want)
	}
}

// -mark edits nothing when another error stands: it is printed, and the
// exit status is 1.
func TestMarkRefusesOnErrors(t *testing.T) {
	dir := universalCopy(t)
	writeFiles(t, dir, map[string]string{"broken.templ": "package universal\n\ntempl Broken() {\n\t<p>\n}\n"})
	before := readFile(t, filepath.Join(dir, "few.templ"))
	status, stderr := runIn(t, dir, "generate", "-mark")
	if status != 1 || !strings.Contains(stderr, "broken.templ:5:1:") || strings.Contains("\n"+stderr, "\nmarked ") || !strings.HasSuffix(stderr, "templstack: nothing marked\n") {
		t.Errorf("exit status %d:\n%s", status, stderr)
	}
	if readFile(t, filepath.Join(dir, "few.templ")) != before {
		t.Error("a page was marked beside an error")
	}
}

// -mark with -explain is a usage error.
func TestMarkUsage(t *testing.T) {
	for _, args := range [][]string{{"generate", "-mark", "-explain"}, {"generate", "-explain=all", "-mark"}} {
		if status, stderr := runIn(t, scratch(t), args...); status != 2 || !strings.Contains(stderr, "-mark]") {
			t.Errorf("%q: exit status %d:\n%s", args, status, stderr)
		}
	}
}

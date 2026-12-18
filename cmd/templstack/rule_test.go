package main

import (
	"bytes"
	"context"
	"fmt"
	"strings"
	"testing"
)

// ruleOff turns the universal rule off for the test, the one use of the
// switch (universalRule).
func ruleOff(t *testing.T) {
	t.Helper()
	universalRule = false
	t.Cleanup(func() { universalRule = true })
}

// universalCopy copies internal/templgen/testdata/universal, a route tree
// with a page per case of the universal rule, and returns its directory.
func universalCopy(t *testing.T) string {
	t.Helper()
	return copyOf(t, "../../internal/templgen/testdata/universal")
}

// Rule "the universal rule": a page that is not universal and carries no
// //templstack:server fails generation: one error at the page, one per
// stop (at most three, in source order, with their classes), one for a
// page written in Go; the stale marks warn; after every other problem, the
// summary by class, the components that keep the most pages on the server
// and the way out. The tree is not written and the exit status is 1:
// testdata/universal_errors.golden.
func TestUniversalRuleErrors(t *testing.T) {
	dir := universalCopy(t)
	status, stderr := runIn(t, dir, "generate")
	if status != 1 {
		t.Errorf("exit status %d, want 1", status)
	}
	checkGolden(t, "testdata/universal_errors.golden", []byte(stderr))
	if files := generated(t, dir); len(files) > 0 {
		t.Errorf("the refused tree was written: %d files", len(files))
	}
}

// With the rule's switch off, the same tree generates as it did before the
// rule: no error, no stale-mark warning.
func TestUniversalRuleOff(t *testing.T) {
	ruleOff(t)
	dir := universalCopy(t)
	status, stderr := runIn(t, dir, "generate")
	if status != 0 || strings.Contains(stderr, "is not universal") || strings.Contains(stderr, "//templstack:server todo:") || strings.Contains(stderr, "keeps on the server") {
		t.Errorf("exit status %d, stderr:\n%s", status, stderr)
	}
}

// 58 of 59 pages violate at once, some with many stops: each page takes at
// most four lines (its own, three stops), and the summary comes last.
func TestUniversalRuleReadable(t *testing.T) {
	dir := scratch(t)
	files := map[string]string{
		"app.templ": "package many\n\n//templstack:page\ntempl Home() {\n\t<p>home</p>\n}\n",
		"data.go":   "package many\n\nimport \"context\"\n\nfunc viewer(ctx context.Context) string { return \"ann\" }\n\nvar greeting = \"hello\"\n",
	}
	for i := range 58 {
		body := "\t<p>{ viewer(ctx) }</p>\n"
		if i%2 == 0 {
			body += "\t<p>{ greeting }</p>\n\t<p>{ viewer(ctx) } { greeting }</p>\n\t<p>{ greeting }</p>\n\t<p>{ viewer(ctx) }</p>\n"
		}
		files[fmt.Sprintf("p%02d.templ", i)] = fmt.Sprintf("package many\n\n//templstack:page\ntempl P%02d() {\n%s}\n", i, body)
	}
	writeFiles(t, dir, files)
	status, stderr := runIn(t, dir, "generate")
	lines := strings.Split(strings.TrimSuffix(stderr, "\n"), "\n")
	if status != 1 || len(lines) != 29*4+29*2+2 {
		t.Fatalf("exit status %d, %d lines:\n%s", status, len(lines), stderr)
	}
	if got := lines[len(lines)-2]; got != "templstack: 58 pages are not universal; pages per class: ctxRead 58, packageVar 29" {
		t.Errorf("summary %q", got)
	}
	if !strings.HasPrefix(lines[len(lines)-1], "templstack: nothing was written for their route trees;") {
		t.Errorf("last line %q", lines[len(lines)-1])
	}
}

// -explain prints when the violations are the run's only problems, and the
// exit status stays 1.
func TestUniversalRuleExplains(t *testing.T) {
	dir := universalCopy(t)
	var stdout, stderr bytes.Buffer
	if status := run(context.Background(), []string{"generate", "-explain"}, dir, &stdout, &stderr); status != 1 {
		t.Errorf("exit status %d, want 1", status)
	}
	if !strings.Contains(stdout.String(), "universal rule: ") {
		t.Errorf("no explanation:\n%s", stdout.String())
	}
}

// templstack dev prints a violation as a generate failure, with the
// summary that names -mark, and keeps the running application.
func TestDevUniversalRule(t *testing.T) {
	dir := scratch(t)
	const home = "package main\n\n//templstack:page\ntempl Home() {\n\t<p>%s</p>\n}\n"
	writeFiles(t, dir, map[string]string{
		"main.go":    listenMain,
		"app.templ":  tinyTemplate("v1"),
		"home.templ": fmt.Sprintf(home, "home"),
		"data.go":    "package main\n\nvar greeting = \"hello\"\n",
	})
	d := startDev(t, dir)
	first := d.page("<p>v1</p>")
	writeFiles(t, dir, map[string]string{"home.templ": fmt.Sprintf(home, "{ greeting }")})
	d.waitFor("the violation is printed and the program kept", func() bool {
		out := d.stderr.String()
		return strings.Contains(out, "home.templ:4:1: page ") && strings.Contains(out, "is not universal: 1 constructs") &&
			strings.Contains(out, "templstack generate -mark writes") && strings.Contains(out, "templstack dev: keeping the running application")
	})
	if body, err := get(first.addr); err != nil || body != "<p>v1</p>" || !alive(first.pid) {
		t.Errorf("the running program answers %q, %v", body, err)
	}
}

// -explain over a tree with a page per case of the rule: a marked page's
// verdict with its reason, each tree's counts of marked pages and of
// violations, the rule's line after the trees; -explain=all's footer with
// the marked pages and its JSON with each page's reason:
// testdata/explain_universal.golden.
func TestExplainUniversal(t *testing.T) {
	c := collecting(t, "internal/templgen/testdata/universal")
	var out bytes.Buffer
	c.explain(&out)
	c.explainAll(&out, false)
	c.explainAll(&out, true)
	checkGolden(t, "testdata/explain_universal.golden", out.Bytes())
}

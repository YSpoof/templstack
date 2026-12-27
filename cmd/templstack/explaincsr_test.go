package main

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"
)

// -explain=all over a csr=false page lists, of all its constructs, only
// that it loads no runtime: the page is exempt from the universal rule and
// its package variable, request reads, failure and component calls stop
// nothing; in text and as JSON: testdata/explainall_csrfalse.golden.
func TestExplainAllCSRFalse(t *testing.T) {
	c := collecting(t, "internal/templgen/testdata/csrstops")
	var out bytes.Buffer
	c.explainAll(&out, false)
	c.explainAll(&out, true)
	checkGolden(t, "testdata/explainall_csrfalse.golden", out.Bytes())
}

// A csr=false page that renders a component value fails generation:
// -explain=all prints the error and no listing, and the exit status is 1.
func TestExplainAllCSRFalseValue(t *testing.T) {
	dir := scratch(t)
	writeFiles(t, dir, map[string]string{
		"app.templ": "package csrvalue\n\n//templstack:page csr=false\ntempl Home() {\n\t@banner\n}\n\ntempl Banner() {\n\t<p>b</p>\n}\n\nvar banner = Banner()\n",
	})
	status, stdout, stderr := runOut(t, dir, "generate", "-explain=all")
	want := "app.templ:5:3: csr=false page: banner is a component value the generator cannot check: call the component by name, or remove csr=false\n"
	if status != 1 || !strings.HasPrefix(stderr, want) || stdout != "" {
		t.Errorf("exit status %d, stdout:\n%s\nstderr:\n%s", status, stdout, stderr)
	}
	if files := generated(t, dir); len(files) > 0 {
		t.Errorf("%d files written, in %s", len(files), filepath.Base(dir))
	}
}

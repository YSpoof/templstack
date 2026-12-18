package templgen

import (
	"path/filepath"
	"strings"
	"testing"
)

// errorLines generates the package in dir and returns its errors, each
// "FILE:L:C: MSG" with the file's base name, one per line.
func errorLines(t *testing.T, dir string) string {
	t.Helper()
	files, _, err := New().Package(dir)
	if files != nil {
		t.Error("got files, want none")
	}
	var b strings.Builder
	for _, line := range listErrors(t, err) {
		b.WriteString(line + "\n")
	}
	return b.String()
}

// listErrors returns the errors of err, which is an ErrorList, each
// "FILE:L:C: MSG" with the file's base name.
func listErrors(t *testing.T, err error) []string {
	t.Helper()
	list, ok := err.(ErrorList)
	if !ok {
		t.Fatalf("error %v is not an ErrorList", err)
	}
	out := make([]string, len(list))
	for i, e := range list {
		e.File = filepath.Base(e.File)
		out[i] = e.Error()
	}
	return out
}

// The document's elements and doctype written by a page are refused in
// any case, as HTML reads them: html, head and body with capitals after
// the first letter, and the doctype in lower and mixed case (templ parses
// "<!doctype" as a doctype too). An element inside a refused one is not
// reported again; a name that only starts like one (header) passes.
func TestPageDocumentAnyCase(t *testing.T) {
	const doc = "pages do not write the document: the root layout or the framework's default document writes it; remove <!DOCTYPE>, <html>, <head> and <body> and set the title with ui.Head"
	want := "body.templ:7:2: " + doc + "\n" +
		"lowerdoctype.templ:7:2: " + doc + "\n" +
		"mixed.templ:7:2: " + doc + "\n" +
		"mixeddoctype.templ:7:2: " + doc + "\n"
	if got := errorLines(t, "testdata/gapsmodes"); got != want {
		t.Errorf("errors:\n%s\nwant:\n%s", got, want)
	}
}

// A first letter in capitals, <HTML>, <HEAD>, never reaches the page
// check: templ's parser takes an element name only from a lower-case
// letter, so the template does not parse.
func TestPageDocumentCapitalsDoNotParse(t *testing.T) {
	got := errorLines(t, "testdata/gapsmodescaps")
	for _, file := range []string{"head.templ:", "upper.templ:"} {
		if !strings.Contains(got, file) || !strings.Contains(got, "close tag not found") {
			t.Errorf("no parse error of %s in\n%s", file, got)
		}
	}
	if strings.Contains(got, "pages do not write the document") {
		t.Errorf("a page check ran:\n%s", got)
	}
}

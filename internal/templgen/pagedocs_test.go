package templgen

import (
	"strings"
	"testing"
)

// TestPageDocumentOtherPackage generates shell, whose generated files are
// kept on disk, then the page of testdata/pagedocs: its call of
// shell.Document, which writes the document, is an error at the call that
// names the callee's place and what bare meant; shell.Plain is none.
func TestPageDocumentOtherPackage(t *testing.T) {
	g := NewRun()
	files, _ := generateIn(t, g, "testdata/pagedocs/shell")
	golden(t, "testdata/pagedocs/shell/shell_templ.go", string(files["shell_templ.go"]))
	golden(t, "testdata/pagedocs/shell/"+FormsFile, string(files[FormsFile]))
	_, _, err := g.Package("testdata/pagedocs")
	want := "page.templ:10:3: calls shell.Document, which writes a doctype (at internal/templgen/testdata/pagedocs/shell/shell.templ:5:2): " + pageDocument + bareMeant
	if err == nil || !strings.Contains(err.Error(), want) || strings.Count(err.Error(), "page.templ:") != 1 {
		t.Errorf("got %v, want the one error\n%s", err, want)
	}
}

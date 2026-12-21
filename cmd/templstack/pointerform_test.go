package main

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"
)

// offerData declares a form whose input has a pointer field, a choice
// that must be made.
const offerData = `package offer

import "github.com/yspoof/templstack/ui"

type Offer struct {
	Title string
	Done  *bool
}

var offerForm = ui.NewForm("offer.save", func(cx *ui.Cx, in Offer) error { return nil })
`

// offerSelect is the select of the pointer field, written with Field.
const offerSelect = `<select { offerForm.Field("Done")... }><option value="" disabled selected>Choose…</option><option value="true">yes</option><option value="false">no</option></select>`

// A universal page that reads the input of a form with a pointer field
// through f.Values cannot render in the browser, which holds no pointer: it
// fails generation, naming the field and the ways out, and -explain
// prints the same; the page that writes its controls with Field alone,
// which gives back what was sent, is universal.
func TestPointerFormValuesIsNotUniversal(t *testing.T) {
	dir := scratch(t)
	writeFiles(t, dir, map[string]string{
		"data.go":   offerData,
		"app.templ": "package offer\n\n//templstack:page\ntempl Page() {\n\t{{ v := offerForm.Values(Offer{Title: \"a\"}) }}\n\t<form { offerForm.Attrs()... }>\n\t\t<input value={ v.Title } { offerForm.Field(\"Title\")... }/>\n\t\t" + offerSelect + "\n\t</form>\n}\n",
	})
	pkg := filepath.Base(dir)
	want := "offerForm.Values of offer.Offer, whose input has no JavaScript form (the field Offer.Done of type *bool): "
	status, stderr := runIn(t, dir, "generate")
	if status != 1 || !strings.Contains(stderr, fmt.Sprintf("app.templ:5:10: in page %s.Page: has an expression the browser cannot run: %s", pkg, want)) || !strings.Contains(stderr, "keep the page on the server with //templstack:server") {
		t.Errorf("exit status %d, want 1 and %q in:\n%s", status, want, stderr)
	}
	for _, way := range []string{"write its controls with f.Field", "read their initial values from a resource", "or mark the page //templstack:server"} {
		if !strings.Contains(stderr, way) {
			t.Errorf("the error does not name the way out %q:\n%s", way, stderr)
		}
	}
	_, stdout, _ := runOut(t, dir, "generate", "-explain")
	if !strings.Contains(stdout, want) {
		t.Errorf("-explain does not name the field:\n%s", stdout)
	}
	writeFiles(t, dir, map[string]string{
		"app.templ": "package offer\n\n//templstack:page\ntempl Page() {\n\t<form { offerForm.Attrs()... }>\n\t\t<input { offerForm.Field(\"Title\")... }/>\n\t\t" + offerSelect + "\n\t</form>\n}\n",
	})
	if status, stderr := runIn(t, dir, "generate"); status != 0 {
		t.Errorf("with Field alone: exit status %d:\n%s", status, stderr)
	}
}

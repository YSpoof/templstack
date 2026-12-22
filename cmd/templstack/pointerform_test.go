package main

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// offerData declares a form whose input has a pointer field, a choice
// that must be made, and one whose input has an int64 field.
const offerData = `package offer

import "github.com/yspoof/templstack/ui"

type Offer struct {
	Title string
	Done  *bool
}

type Sized struct {
	Size int64
}

var offerForm = ui.NewForm("offer.save", func(cx *ui.Cx, in Offer) error { return nil })

var sizedForm = ui.NewForm("offer.sized", func(cx *ui.Cx, in Sized) error { return nil })
`

// offerSelect is the select of the pointer field, written with Field, its
// options chosen from the input f.Values gives back.
const offerSelect = `<select { offerForm.Field("Done")... }><option value="" disabled selected?={ v.Done == nil }>Choose…</option><option value="true" selected?={ v.Done != nil && *v.Done }>yes</option><option value="false" selected?={ v.Done != nil && !*v.Done }>no</option></select>`

// A universal page that reads the input of a form with a pointer field
// through f.Values renders in the browser too: an optional value travels
// as null or its scalar. An input that does not travel, one with an int64
// field, still fails generation, naming the field and the ways out, and
// -explain prints the same.
func TestPointerFormValuesIsUniversal(t *testing.T) {
	dir := scratch(t)
	writeFiles(t, dir, map[string]string{
		"data.go":   offerData,
		"app.templ": "package offer\n\n//templstack:page\ntempl Page() {\n\t{{ v := offerForm.Values(Offer{Title: \"a\"}) }}\n\t<form { offerForm.Attrs()... }>\n\t\t<input value={ v.Title } { offerForm.Field(\"Title\")... }/>\n\t\t" + offerSelect + "\n\t</form>\n}\n",
	})
	if status, stderr := runIn(t, dir, "generate"); status != 0 {
		t.Fatalf("f.Values of a pointer field: exit status %d:\n%s", status, stderr)
	}
	if !generatedHolds(t, dir, "{Title:t,Done:?b}") {
		t.Error("no generated file decodes the input as {Title:t,Done:?b}")
	}
	writeFiles(t, dir, map[string]string{
		"app.templ": "package offer\n\n//templstack:page\ntempl Page() {\n\t{{ s := sizedForm.Values(Sized{}) }}\n\t<form { sizedForm.Attrs()... }>\n\t\t<input type=\"number\" { sizedForm.Field(\"Size\")... }/>\n\t\tif s.Size > 0 {\n\t\t\t<p>big</p>\n\t\t}\n\t</form>\n}\n",
	})
	pkg := filepath.Base(dir)
	want := "sizedForm.Values of offer.Sized, whose input has no JavaScript form (the field Sized.Size of type int64): "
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
}

// generatedHolds reports whether a file under dir holds text.
func generatedHolds(t *testing.T, dir, text string) bool {
	t.Helper()
	found := false
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		data, err := os.ReadFile(path)
		found = found || err == nil && strings.Contains(string(data), text)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return found
}

// A template's switch on an optional value: case nil compares with nil, as
// Go does, and the page is universal; a case of another optional value,
// whose pointer Go compares, fails generation, saying so.
func TestPointerSwitchCases(t *testing.T) {
	dir := scratch(t)
	page := func(cases string) string {
		return "package offer\n\n//templstack:page\ntempl Page() {\n\t{{ v := offerForm.Values(Offer{}) }}\n\t{{ w := offerForm.Values(Offer{Title: \"b\"}) }}\n\t<p>{ w.Title }</p>\n\tswitch v.Done {\n" + cases + "\t}\n}\n"
	}
	writeFiles(t, dir, map[string]string{
		"data.go":   offerData,
		"app.templ": page("\tcase nil:\n\t\t<i>none</i>\n\tdefault:\n\t\t<i>some</i>\n"),
	})
	if status, stderr := runIn(t, dir, "generate"); status != 0 {
		t.Fatalf("case nil: exit status %d:\n%s", status, stderr)
	}
	if !generatedHolds(t, dir, "=== null") {
		t.Error("no generated file compares the tag with null")
	}
	writeFiles(t, dir, map[string]string{"app.templ": page("\tcase w.Done:\n\t\t<i>same</i>\n")})
	want := "comparing two optional bools is not supported in a reactive expression: Go compares the pointers; compare each with nil, then their values"
	if status, stderr := runIn(t, dir, "generate"); status != 1 || !strings.Contains(stderr, want) {
		t.Errorf("case w.Done: exit status %d, want 1 and %q in:\n%s", status, want, stderr)
	}
}

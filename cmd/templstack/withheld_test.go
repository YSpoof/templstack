package main

import (
	"strings"
	"testing"
)

// A form with an input that may be a password's and whose name is computed
// gets a note at the input, which changes neither the exit status nor the
// other output; a package without one gets nothing.
func TestWithheldValuesNote(t *testing.T) {
	dir := copyTree(t)
	head := "\n\nimport \"github.com/yspoof/templstack/ui\"\n\ntype In struct{ Pin string }\n\nvar f = ui.NewForm(\"NAME\", func(*ui.Cx, In) error { return nil })\n\nfunc name() string { return \"Pin\" }\n\ntempl Page() {\n\t<form { f.Attrs()... }>\n\t\t<input type=\"password\" name="
	writeFiles(t, dir, map[string]string{
		"a/page.templ": "package a" + strings.Replace(head, "NAME", "a.f", 1) + "{ name() }/>\n\t</form>\n}\n",
		"b/page.templ": "package b" + strings.Replace(head, "NAME", "b.f", 1) + "\"Pin\"/>\n\t</form>\n}\n",
	})
	status, stderr := runIn(t, dir, "generate", "a", "b")
	const want = "a/page.templ:13:3: note: the name or the type of this <input> is not constant, and it may be a password input: every form of this input type, f among them, keeps its values from the browser on the page of a failed submission, where the initial ones are rendered again: write it with f.Field(path), or give it a constant name and type (a name may be f.Name with constant parts); name a password's field in ui.Sensitive in any case\n"
	if status != 0 || stderr != want {
		t.Errorf("status %d, standard error %q; want 0, %q", status, stderr, want)
	}
}

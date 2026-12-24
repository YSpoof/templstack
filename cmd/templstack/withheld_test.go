package main

import (
	"bytes"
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
	const want = "a/page.templ:13:3: note: after a failed submission the browser shows the form's initial values, not what was typed, wherever it renders f.Values or f.Field itself on the 422 page (the HTML the server sent, and a submission in place, still show what was typed): this <input> may be a password input, since generation cannot read its name or its type, so no form of the input type In, f among them, sends its values with that page; write it with f.Field(path) and a constant type, before any attributes that generation cannot read, or give it a constant name (or f.Name with constant parts) and a type that is a constant or that generation can follow to constants (docs/formfields.md, \"A password input written by hand\"); name a password's field in ui.Sensitive in any case\n"
	if status != 0 || stderr != want {
		t.Errorf("status %d, standard error %q; want 0, %q", status, stderr, want)
	}
}

// In templstack dev the notes of a package are printed by the first
// generation, then only when they differ from the last one's.
func TestWithheldValuesNoteOncePerDevRerun(t *testing.T) {
	dir := copyTree(t)
	const input = "\t\t<input type=\"password\" name={ name() }/>\n"
	source := func(inputs string) map[string]string {
		return map[string]string{"a/page.templ": "package a\n\nimport \"github.com/yspoof/templstack/ui\"\n\ntype In struct{ Pin string }\n\nvar f = ui.NewForm(\"a.f\", func(*ui.Cx, In) error { return nil })\n\nfunc name() string { return \"Pin\" }\n\ntempl Page() {\n\t<form { f.Attrs()... }>\n" + inputs + "\t</form>\n}\n"}
	}
	writeFiles(t, dir, source(input))
	var stderr bytes.Buffer
	generate := devGenerate(dir, &stderr)
	rebuild := func() int {
		stderr.Reset()
		if err := generate(t.Context()); err != nil {
			t.Fatalf("%v\n%s", err, stderr.String())
		}
		return strings.Count(stderr.String(), "note: after a failed submission the browser shows the form's initial values")
	}
	if got := rebuild(); got != 1 {
		t.Errorf("the first generation prints %d notes, want 1: %s", got, stderr.String())
	}
	if got := rebuild(); got != 0 {
		t.Errorf("a rerun prints %d notes, want none: %s", got, stderr.String())
	}
	writeFiles(t, dir, source(input+input))
	if got := rebuild(); got != 2 {
		t.Errorf("a rerun after another input prints %d notes, want 2: %s", got, stderr.String())
	}
	if got := rebuild(); got != 0 {
		t.Errorf("the rerun after it prints %d notes, want none: %s", got, stderr.String())
	}
}

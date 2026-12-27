package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/yspoof/templstack/internal/templgen"
)

// oldFormsFile is the name templgen.FormsFile had before: an application
// generated then holds it in every package with forms.
const oldFormsFile = "templstack_forms_templ.go"

// An application generated before the forms file was renamed holds
// templstack_forms_templ.go, with templ's header and no template, in each
// package with forms, and maybe in a package that no longer has any. One
// run removes every such file, writes forms_templstack.go instead, and the
// tree builds; a second run changes no byte. The old files never take part
// in the run's type checks: the one of a, which names what the program no
// longer has, would fail them. A hand-written file of the old name stays.
func TestOldFormsFileRemoved(t *testing.T) {
	dir := copyTree(t)
	generateOK(t, dir)
	for _, pkg := range []string{"a", "b/sub"} {
		if err := os.Rename(filepath.Join(dir, pkg, templgen.FormsFile), filepath.Join(dir, pkg, oldFormsFile)); err != nil {
			t.Fatal(err)
		}
	}
	old := filepath.Join(dir, "a", oldFormsFile)
	if err := os.WriteFile(old, []byte(readFile(t, old)+"\nvar _ = gone\n"), 0o666); err != nil {
		t.Fatal(err)
	}
	handWritten := "package d\n\n// D is written by hand.\nconst D = 1\n"
	writeFiles(t, dir, map[string]string{
		"c/c.go":            "package c\n",
		"c/" + oldFormsFile: templgen.Header + "\npackage c\n\nfunc init() {}\n",
		"d/d.go":            "package d\n",
		"d/" + oldFormsFile: handWritten,
	})
	generateOK(t, dir)
	for _, pkg := range []string{"a", "b/sub", "c"} {
		if _, err := os.Stat(filepath.Join(dir, pkg, oldFormsFile)); !os.IsNotExist(err) {
			t.Errorf("%s/%s is still there (%v)", pkg, oldFormsFile, err)
		}
	}
	for _, pkg := range []string{"a", "b/sub"} {
		if _, err := os.Stat(filepath.Join(dir, pkg, templgen.FormsFile)); err != nil {
			t.Errorf("%s/%s: %v", pkg, templgen.FormsFile, err)
		}
	}
	if got := readFile(t, filepath.Join(dir, "d", oldFormsFile)); got != handWritten {
		t.Errorf("the hand-written file changed:\n%s", got)
	}
	build := exec.Command("go", "build", "./...")
	build.Dir = dir
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("go build: %v\n%s", err, out)
	}
	before := allFiles(t, dir)
	generateOK(t, dir)
	sameFiles(t, allFiles(t, dir), before)
}

// The generator owns forms_templstack.go where it writes one: a
// hand-written file of that name there is refused, not overwritten. Where
// it writes none, a hand-written one is the application's and stays, and
// a generated one goes, and so does an empty one. The development loop ignores its writes.
func TestFormsFileName(t *testing.T) {
	if !slices.Contains(generatedNames, templgen.FormsFile) {
		t.Errorf("generated names %v", generatedNames)
	}
	dir := copyTree(t)
	handWritten := "package sub\n\n// Sub is written by hand.\nconst Sub = 1\n"
	writeFiles(t, dir, map[string]string{"b/sub/" + templgen.FormsFile: handWritten})
	status, stderr := runIn(t, dir, "generate")
	if want := filepath.Join("b", "sub", templgen.FormsFile) + ":1:1: the generator writes "; status != 1 || !strings.Contains(stderr, want) {
		t.Errorf("status %d, standard error:\n%s\nwant 1 and %q", status, stderr, want)
	}
	if got := readFile(t, filepath.Join(dir, "b", "sub", templgen.FormsFile)); got != handWritten {
		t.Errorf("the hand-written file changed:\n%s", got)
	}

	dir = copyTree(t)
	kept := "package c\n\n// C is written by hand.\nconst C = 1\n"
	writeFiles(t, dir, map[string]string{
		"c/c.go": "package c\n\nvar _ = C\n", "c/" + templgen.FormsFile: kept,
		"empty/empty.go": "package empty\n", "empty/" + templgen.FormsFile: "",
		"e/e.go": "package e\n", "e/" + templgen.FormsFile: templgen.Header + "\npackage e\n\nvar _ = gone\n",
	})
	generateOK(t, dir)
	if got := readFile(t, filepath.Join(dir, "c", templgen.FormsFile)); got != kept {
		t.Errorf("the hand-written file changed:\n%s", got)
	}
	for _, pkg := range []string{"e", "empty"} {
		if _, err := os.Stat(filepath.Join(dir, pkg, templgen.FormsFile)); !os.IsNotExist(err) {
			t.Errorf("%s/%s is still there (%v)", pkg, templgen.FormsFile, err)
		}
	}
}

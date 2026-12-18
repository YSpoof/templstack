package gen_test

import (
	"fmt"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/yspoof/templstack/ui"
	"github.com/yspoof/templstack/ui/gen"
)

// The sets of these tests: two with a file of one name.
var (
	genFilesA = ui.Files("/genfiletest/a/", fstest.MapFS{"logo.png": {Data: []byte("a")}})
	genFilesB = ui.Files("/genfiletest/b/", fstest.MapFS{"logo.png": {Data: []byte("b")}})
)

// recovered runs f and returns what it panicked with, "" for nothing.
func recovered(f func()) (text string) {
	defer func() {
		if p := recover(); p != nil {
			text = fmt.Sprint(p)
		}
	}()
	f()
	return ""
}

// RegisterFile, as a generated init calls it, panics naming the template's
// position for a set still nil, a file the set does not have, and an
// identity that names a file of another set under the same name; the same
// pair again does not.
func TestRegisterFilePanics(t *testing.T) {
	const at = "page.templ:4:9"
	if got := recovered(func() { gen.RegisterFile("9e7f000000000001", genFilesA, "logo.png", at) }); got != "" {
		t.Fatalf("first registration: %q", got)
	}
	for _, c := range []struct {
		what, id string
		set      *ui.FileSet
		name     string
		want     string
	}{
		{"nil set", "9e7f000000000002", nil, "logo.png", `ui/gen: RegisterFile: page.templ:4:9: the set of "logo.png" is nil at package initialization: create it where its variable is declared`},
		{"missing file", "9e7f000000000003", genFilesA, "gone.png", `page.templ:4:9: ui.Files("/genfiletest/a/").URL("gone.png"): no such file in the set`},
		{"another set", "9e7f000000000001", genFilesB, "logo.png", `ui/gen: RegisterFile: page.templ:4:9: the identity 9e7f000000000001 of "logo.png" names another file already: two packages of one name declare sets under one variable name; rename one`},
		{"same pair", "9e7f000000000001", genFilesA, "logo.png", ""},
	} {
		got := recovered(func() { gen.RegisterFile(c.id, c.set, c.name, at) })
		if c.want == "" && got != "" || !strings.HasPrefix(got, c.want) {
			t.Errorf("%s: panic %q, want %q", c.what, got, c.want)
		}
	}
}

package templgen_test

import (
	"go/token"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/yspoof/templstack/internal/gosrc"
)

// TestCollisionNames requires the report of a name that rx, imported with a
// dot, brings for every exported name of rx, read from its type
// information: testdata/errors/collisionnames declares each one, and
// docs/templates.md lists each one. A name added to rx fails here until
// both have it.
func TestCollisionNames(t *testing.T) {
	rx, err := gosrc.Load("../../rx")
	if err != nil {
		t.Fatal(err)
	}
	names := slices.DeleteFunc(rx.Types.Scope().Names(), func(name string) bool { return !token.IsExported(name) })

	reports, err := os.ReadFile("testdata/errors/collisionnames/errors")
	if err != nil {
		t.Fatal(err)
	}
	report := regexp.MustCompile(`: (\w+) already declared through dot-import of package rx .*; rx imported with a dot brings (\w+) into`)
	var reported []string
	for line := range strings.Lines(string(reports)) {
		if m := report.FindStringSubmatch(line); m != nil && m[1] == m[2] {
			reported = append(reported, m[1])
		}
	}
	slices.Sort(reported)
	if !slices.Equal(reported, names) {
		t.Errorf("collisions reported for\n%v\nwant every exported name of rx\n%v", reported, names)
	}

	doc, err := os.ReadFile("../../docs/templates.md")
	if err != nil {
		t.Fatal(err)
	}
	_, list, _ := strings.Cut(string(doc), "The dot import brings these names:")
	list, _, _ = strings.Cut(list, ";")
	var listed []string
	for _, m := range regexp.MustCompile("`(\\w+)`").FindAllStringSubmatch(list, -1) {
		listed = append(listed, m[1])
	}
	slices.Sort(listed)
	if !slices.Equal(listed, names) {
		t.Errorf("docs/templates.md lists\n%v\nwant every exported name of rx\n%v", listed, names)
	}
}

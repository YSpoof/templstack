package templgen

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// TestGenericBindAt generates testdata/genericbindat: a generic component
// spreads BindAt over a signal of a slice of its type parameter
// (genericbindat.go). Home calls it with two row types, a field constant at
// each call, through a generic component that passes its parameters on and
// through one of another package generic over the key's type too; Named
// passes a field the generator does not know, which the render checks as it
// does a variable field, as does Columns past the fields it follows,
// through a component that passes a field of a pointer field on to itself
// (maxPathFields). The views build, each spread written with b.bindAt as a
// non-generic component writes it. The errors of the calls
// whose constant field the row lacks are testdata/errors/genericbindat's.
func TestGenericBindAt(t *testing.T) {
	viewsGolden(t, "testdata/genericbindat", "app_templ.go", "named_templ.go", "options_templ.go", "recursive_templ.go")
}

// A call of a generic component of another package of the module,
// generated first in the run, is checked by its row type as one of the
// package is: by the type its generic key takes, and by its field.
func TestGenericBindAtOtherPackage(t *testing.T) {
	const dir = "testdata/genericbindat"
	g := NewRun()
	generateIn(t, g, dir+"/kit")
	_, _, err := g.Package(dir + "/bad")
	list, _ := err.(ErrorList)
	var got []string
	for _, e := range list {
		e.File = filepath.Base(e.File)
		got = append(got, e.Error())
	}
	want := []string{
		`bad.templ:18:3: kit.Cell(lines, "x", "Note"): Line: the Key field has type int, so the key must have type int, not string`,
		`bad.templ:19:22: kit.Cell(lines, 1, "Nope"): Line has no field "Nope"`,
	}
	if !slices.Equal(got, want) {
		t.Errorf("errors:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

// BindAt passed to a component as its attributes is a generation error,
// whatever the parameter's type: its form depends on the element it is
// spread on, which the generator does not see in the component.
func TestBindAtPassedAsAttributes(t *testing.T) {
	for param, want := range map[string]string{
		"templ.Attributer": "BindAt cannot stand in Join or be passed to a component: its form depends on the element it is spread on, which the generator does not see there; spread it directly on the element, and pass a component the signal",
		"templ.Attributes": "cannot use BindAt(lines, 1, \"Note\") (value of interface type templ.Attributer) as templ.Attributes value in argument to Wrap",
	} {
		t.Run(param, func(t *testing.T) {
			dir, err := os.MkdirTemp("testdata", "wrap")
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { os.RemoveAll(dir) })
			src := `package wrap

import . "github.com/yspoof/templstack/rx"

type Line struct {
	Key  int
	Note string
}

templ Page() {
	{{ lines := State(ctx, []Line{{Key: 1}}) }}
	@Wrap(BindAt(lines, 1, "Note"))
}

templ Wrap(attrs ` + param + `) {
	<input { attrs... }/>
}
`
			if err := os.WriteFile(filepath.Join(dir, "wrap.templ"), []byte(src), 0o666); err != nil {
				t.Fatal(err)
			}
			abs, _ := filepath.Abs(dir)
			_, _, err = New().Package(abs)
			if err == nil || !strings.Contains(err.Error(), "wrap.templ:12:8: "+want) {
				t.Errorf("error %v, want %q at wrap.templ:12:8", err, want)
			}
		})
	}
}

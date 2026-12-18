package templgen

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// A generic field helper leaves the path of its f.Field and f.ErrorFor to
// its callers (helperpaths.go): a parameter, or a field of one, through
// two levels of helpers and a helper of another package. A view that
// passes constant paths of its form's input builds; one that passes a path
// the generator cannot follow or passes its own parameter with a form of a
// named input type stops, as does one whose helper writes its path, which
// the browser refuses; a call with a path the input lacks is an error at
// the call.
func TestHelperPaths(t *testing.T) {
	const dir = "testdata/helperpaths"
	const pkg = "github.com/yspoof/templstack/internal/templgen/testdata/helperpaths"
	g := NewRun()
	generateIn(t, g, dir+"/kit", dir)
	errorFor := []pathUse{{method: "ErrorFor", form: 0, param: 1}}
	for name, want := range map[string][]pathUse{
		pkg + "/kit.ErrorOf": errorFor, pkg + ".errorOf": errorFor, pkg + ".twice": errorFor, pkg + ".throughKit": errorFor,
		pkg + ".optionsError": {{method: "ErrorFor", form: 0, param: 1, path: ".Name"}},
		pkg + ".selectOf":     {{method: "Field", form: 0, param: 1}},
		pkg + ".concrete":     nil, pkg + ".assigned": errorFor,
	} {
		if got := g.helperPaths[name]; !slices.Equal(got, want) {
			t.Errorf("%s leaves open %+v, want %+v", name, got, want)
		}
	}
	verdicts := g.Verdicts()
	if v := verdicts[pkg+".Good"]; v.Stop != "" {
		t.Errorf("Good stops: %s", v.Stop)
	}
	for page, stop := range map[string]string{"Computed": "spreads errorOf(signUp, computed()) with a path the generator cannot follow",
		"Concrete": "spreads errorOf(f, path) with a path the generator cannot follow", "Assigned": "writes parameter path"} {
		if v := verdicts[pkg+"."+page]; !strings.Contains(v.Stop, stop) {
			t.Errorf("%s: %q", page, v.Stop)
		}
	}
	_, _, err := g.Package(dir + "/bad")
	list, _ := err.(ErrorList)
	var got []string
	for _, e := range list {
		e.File = filepath.Base(e.File)
		got = append(got, e.Error())
	}
	want := []string{
		`bad.templ:19:20: errorOf(signUp, "Nope"): SignUp has no field "Nope": ErrorFor takes a field path such as "Email" or "Address.City"`,
		`bad.templ:20:18: twice(signUp, "Items.Title"): SignUp has no field "Items.Title": a row's field takes its index, as in "Items.0.Title"`,
		`bad.templ:21:24: kit.ErrorOf(signUp, "Items"): SignUp has no field "Items": ErrorFor takes a field path such as "Email" or "Address.City"`,
		`bad.templ:22:36: optionsError(signUp, Opts{…}): SignUp has no field "Nope": ErrorFor takes a field path such as "Email" or "Address.City"`,
		`bad.templ:23:25: optionsError(signUp, Opts{…}): SignUp has no field "": ErrorFor takes a field path such as "Email" or "Address.City"`,
		`bad.templ:24:21: selectOf(signUp, "Items.0.Nope"): SignUp has no field "Items.0.Nope": Field takes a field path such as "Email" or "Address.City"`,
	}
	if !slices.Equal(got, want) {
		t.Errorf("errors:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

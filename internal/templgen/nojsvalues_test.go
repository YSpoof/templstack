package templgen

import (
	"maps"
	"slices"
	"strings"
	"testing"
)

// A csr=false page refuses every component and attributes that reach it
// without a call, whose origin the generator cannot read, one fixture file
// per form: a package variable, a struct field, a component's parameter
// rendered or spread, attributes from a package variable.
func TestNoRuntimeValues(t *testing.T) {
	errs, _ := noJSErrors(t, "testdata/nojsvalues")
	component := "csr=false page: %s is a component value the generator cannot check: call the component by name, or remove csr=false"
	attributes := "csr=false page: %s are attributes the generator cannot check: write them in the template, or remove csr=false"
	want := map[string][]string{
		"pkgvar.templ":     {"7:3: " + strings.Replace(component, "%s", "banner", 1)},
		"field.templ":      {"7:3: " + strings.Replace(component, "%s", "box.Body", 1)},
		"param.templ":      {"12:4: " + strings.Replace(component, "%s", "body", 1)},
		"attrs.templ":      {"7:7: " + strings.Replace(attributes, "%s", "extra", 1)},
		"attrsparam.templ": {"11:12: " + strings.Replace(attributes, "%s", "attrs", 1)},
	}
	for file, list := range want {
		if got := errs[file]; !slices.Equal(got, list) {
			t.Errorf("%s: errors\n%s\nwant\n%s", file, strings.Join(got, "\n"), strings.Join(list, "\n"))
		}
	}
	for _, file := range slices.Sorted(maps.Keys(errs)) {
		if want[file] == nil {
			t.Errorf("%s: errors %v, want none", file, errs[file])
		}
	}
}

// A csr=false page that calls components by name, with children, renders
// templ.NopComponent and spreads an attributes literal has no error.
func TestNoRuntimeValuesRead(t *testing.T) {
	errs, stops := noJSErrors(t, "testdata/nojsvalues/readable")
	if len(errs) != 0 {
		t.Errorf("errors %v, want none", errs)
	}
	if stop := stops["Readable"]; stop != StopNoRuntime {
		t.Errorf("Readable: stop %q, want %q", stop, StopNoRuntime)
	}
}

// A csr=false page refuses a component or attributes that reach it through
// what the check does not follow, one fixture file per form: an argument
// of a function of templ (templ.Join, templ.WithChildren), a conversion of
// a package variable or of a Go function, a literal of a component type
// written in Go, and attributes of a type of the package that implements
// templ.Attributer, from a Go function and in a literal. What the check
// reads (read.templ) has no error.
func TestNoRuntimeValuesThroughCalls(t *testing.T) {
	errs, _ := noJSErrors(t, "testdata/nojscalls")
	component := "csr=false page: %s is a component value the generator cannot check: call the component by name, or remove csr=false"
	attributes := "csr=false page: %s are attributes the generator cannot check: write them in the template, or remove csr=false"
	want := map[string][]string{
		"join.templ":      {"7:14: " + strings.Replace(component, "%s", "banner", 1)},
		"children.templ":  {"7:35: " + strings.Replace(component, "%s", "banner", 1)},
		"conv.templ":      {"7:19: " + strings.Replace(component, "%s", "banner", 1)},
		"convfunc.templ":  {"7:23: " + strings.Replace(component, "%s", "render", 1)},
		"lit.templ":       {"7:3: " + strings.Replace(component, "%s", "Wrap{…}", 1)},
		"attrer.templ":    {"8:7: csr=false page: custom is written in Go and returns nojscalls.held, which a page without the runtime cannot check: write it in the template, or remove csr=false"},
		"attrerlit.templ": {"8:7: " + strings.Replace(attributes, "%s", "held{…}", 1)},
	}
	for file, list := range want {
		if got := errs[file]; !slices.Equal(got, list) {
			t.Errorf("%s: errors\n%s\nwant\n%s", file, strings.Join(got, "\n"), strings.Join(list, "\n"))
		}
	}
	for _, file := range slices.Sorted(maps.Keys(errs)) {
		if want[file] == nil {
			t.Errorf("%s: errors %v, want none", file, errs[file])
		}
	}
}

package templgen

import (
	"slices"
	"strings"
	"testing"
)

// A csr=false page refuses a package variable of a concrete component
// type, templ.ComponentFunc, as it refuses one of type templ.Component:
// its origin is as unknown, and the handler it renders would never run.
func TestNoRuntimeFuncValue(t *testing.T) {
	errs, _ := noJSErrors(t, "testdata/nojsfunc")
	want := []string{"12:3: csr=false page: banner is a component value the generator cannot check: call the component by name, or remove csr=false"}
	if got := errs["page.templ"]; !slices.Equal(got, want) {
		t.Errorf("errors %v, want %v", errs, want)
	}
}

// A csr=false page refuses, as values of unknown origin, a component of a
// type whose Render has a pointer receiver, a struct field of a concrete
// component type and attributes of a type of their own; a template called
// by name stays allowed: no error at its line.
func TestNoRuntimeConcreteValues(t *testing.T) {
	errs, _ := noJSErrors(t, "testdata/nojsfunc")
	want := []string{
		"7:3: csr=false page: card is a component value the generator cannot check: call the component by name, or remove csr=false",
		"14:3: csr=false page: holder.Body is a component value the generator cannot check: call the component by name, or remove csr=false",
		"21:7: csr=false page: pairs are attributes the generator cannot check: write them in the template, or remove csr=false",
	}
	if got := errs["kinds.templ"]; !slices.Equal(got, want) {
		t.Errorf("errors\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

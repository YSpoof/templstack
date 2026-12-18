package templgen

import (
	"slices"
	"strings"
	"testing"
)

// A csr=false page refuses a call of a Go function whose result implements
// templ.Component as it refuses one that returns the interface:
// templ.ComponentFunc, and a pointer to a named type with a Render method;
// a template called by name stays allowed: no error at its line.
func TestNoRuntimeGoCallsConcrete(t *testing.T) {
	errs, _ := noJSErrors(t, "testdata/nojsgocalls")
	msg := "csr=false page: %s is written in Go and returns %s, which a page without the runtime cannot check: write it in the template, or remove csr=false"
	at := func(place, call, returns string) string {
		return place + ": " + strings.Replace(strings.Replace(msg, "%s", call, 1), "%s", returns, 1)
	}
	want := []string{
		at("7:3", "iface", "templ.Component"),
		at("14:3", "funcValue", "templ.ComponentFunc"),
		at("21:3", "pointer", "*nojsgocalls.Card"),
	}
	if got := errs["page.templ"]; !slices.Equal(got, want) {
		t.Errorf("errors\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

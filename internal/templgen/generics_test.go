package templgen

import (
	"strings"
	"testing"
)

// A generic component has one verdict however it is called, its type
// argument inferred or explicit, of the block's package or of another: the
// call builds when the component's body does, which then reads no value of
// a type parameter's type but passes it on; a body that reads one stops
// every call with stopTypeParam at the body's place.
func TestGenericComponents(t *testing.T) {
	files, warnings := generateIn(t, NewRun(), "testdata/generics/kit", "testdata/generics/page")
	all := strings.Join(warnings, "\n")
	if strings.Contains(all, "page.templ:28:") {
		t.Errorf("Builds stops:\n%s", all)
	}
	if src := string(files["page_templ.go"]); strings.Count(src, "BlockOpen(") != 1 {
		t.Errorf("Builds has no block:\n%s", src)
	}
	reads := "reads v of type T, which holds a type parameter: a generic component may only pass such values on to a component"
	for _, want := range []string{
		"page.templ:43:5: reads state but is rendered once on the server; the browser cannot render it again because its body " + reads + " (at page.templ:16:18)",
		"page.templ:46:5: reads state but is rendered once on the server; the browser cannot render it again because its body " + reads + " (at page.templ:16:18)",
		"page.templ:49:5: reads state but is rendered once on the server; the browser cannot render it again because its body calls kit.Boxed, whose body " + reads + " (at internal/templgen/testdata/generics/kit/kit.templ:12:18)",
		"page.templ:52:5: reads state but is rendered once on the server; the browser cannot render it again because its body calls kit.Boxed[int], whose body " + reads + " (at internal/templgen/testdata/generics/kit/kit.templ:12:18)",
	} {
		if !strings.Contains(all, want) {
			t.Errorf("no warning\n%s\nin\n%s", want, all)
		}
	}
}

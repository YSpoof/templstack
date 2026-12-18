package templgen

import (
	"slices"
	"testing"
)

// Memory is refused on a csr=false page as the storage kinds are, in a
// component the page calls too, and so is the handler that sets it: each
// error names the construct at its line and column (testdata/gapsnojsmemory,
// Memory beside LocalStorage and SessionStorage).
func TestNoRuntimeRefusedMemory(t *testing.T) {
	errs, _ := noJSErrors(t, "testdata/gapsnojsmemory")
	const tail = " needs the browser runtime, which this page does not load"
	want := map[string][]string{
		"handler.templ": {
			"12:10: csr=false page: Memory" + tail,
			"13:12: csr=false page: on.Click" + tail,
			"20:10: csr=false page: SessionStorage" + tail,
			"21:12: csr=false page: on.Click" + tail,
		},
		"called.templ": {
			"14:10: csr=false page: Memory" + tail,
			"26:10: csr=false page: LocalStorage" + tail,
		},
	}
	for file, list := range want {
		if got := errs[file]; !slices.Equal(got, list) {
			t.Errorf("%s: errors\n%q\nwant\n%q", file, got, list)
		}
	}
	if len(errs) != len(want) {
		t.Errorf("errors %v", errs)
	}
}

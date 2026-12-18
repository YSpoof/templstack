package templgen

import (
	"maps"
	"slices"
	"strings"
	"testing"
)

// TestNestedCallee generates testdata/nestedcallee: its pages call
// components of kit, another package of the module, that pass what they
// are given on to a second component, of kit or of base, a third package.
// Items: the fields the second components read count as read, so only
// Extra warns. Spots: the view places base.Spot through kit.RelayPlace and
// kit.Place, with no warning. pages_templ.go.golden.
func TestNestedCallee(t *testing.T) {
	dir := "testdata/nestedcallee"
	g := NewRun()
	for _, pkg := range []string{"base", "kit"} {
		files, _ := generateIn(t, g, dir+"/"+pkg)
		for _, name := range slices.Sorted(maps.Keys(files)) {
			golden(t, dir+"/"+pkg+"/"+name, string(files[name]))
		}
	}
	files, warnings := generateIn(t, g, dir)
	golden(t, dir+"/pages_templ.go.golden", string(files["pages_templ.go"]))
	want := "pages.templ:14:11: the resource items is read by the view of page Items, so its whole result reaches the browser on a navigation: field Item.Extra is read nowhere by the page; return a view type that holds only what the page shows"
	if got := strings.Join(warnings, "\n"); got != want {
		t.Errorf("warnings\n%s\nwant\n%s", got, want)
	}
	if src := string(files["pages_templ.go"]); !strings.Contains(src, `nestedcallee.spot`) {
		t.Error("pages_templ.go does not place nestedcallee.spot")
	}
}

package templgen

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"testing"
)

// TestStaleDeclarationsNestedInOtherPackage: a component of another package
// of the module that passes its parameter on to a component of its own
// package that only seeds a signal with it seeds too, as one of the page's
// package does (SeedOn), also three components away (Deep) and through a
// third package (Across): nothing warns. One that passes it on to a
// component that shows it reads it (Shown): that warns. The component the
// page calls is read in its package's own check, whose objects are not the
// importer's: the second one is found all the same.
func TestStaleDeclarationsNestedInOtherPackage(t *testing.T) {
	dir := "testdata/staledeclnested"
	g := NewRun()
	for _, pkg := range []string{"base", "kit"} {
		files, _ := generateIn(t, g, dir+"/"+pkg)
		for _, name := range slices.Sorted(maps.Keys(files)) {
			golden(t, dir+"/"+pkg+"/"+name, string(files[name]))
		}
	}
	_, warnings := generateIn(t, g, dir)
	want := "nested.templ:60:5: " + fmt.Sprintf(staleDeclaration, "shown", "count.Get()")
	if got := strings.Join(warnings, "\n"); got != want {
		t.Errorf("warnings\n%s\nwant\n%s", got, want)
	}
}

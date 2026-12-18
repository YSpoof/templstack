package templgen

import (
	"maps"
	"slices"
	"strings"
	"testing"
)

// A derived value's expression runs on the server where the Derived is
// declared, so a read in it at page level, or at the top level of a
// component rendered at page level, is a read of the view: listed, with
// the arguments of the first render, whether or not the first render shows
// the value; so is a read in an Effect's value or a leave guard's
// condition, which the server evaluates at render and the browser once the
// page is bound: testdata/derivedreads/reads.js.golden.
func TestDerivedReadsListed(t *testing.T) {
	g := New()
	if _, _, err := g.Package("testdata/derivedreads"); err != nil {
		t.Fatal(err)
	}
	var b strings.Builder
	for _, key := range slices.Sorted(maps.Keys(g.views)) {
		if v := g.verdicts[key]; v.Stop != "" || v.Navigation != "" {
			t.Errorf("%s: stop %q, navigation %q", key, v.Stop, v.Navigation)
		}
		b.WriteString("// " + key + "\n(" + g.views[key].reads + ");\n\n")
	}
	golden(t, "testdata/derivedreads/reads.js.golden", b.String())
}

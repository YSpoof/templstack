package templgen

import (
	"maps"
	"slices"
	"strings"
	"testing"
)

// TestStaleDeclarationsCallees generates the route tree
// testdata/staledeclcallees, whose page gives values declared from state,
// each in a block of its own, to components the generator reads in other
// ways (seedArg): a component of the module with a variadic parameter, one
// written by hand in Go in a package of the module without .templ sources,
// and one that passes the value on to a second component that shows it.
// templ takes a variadic component parameter, and the value given to it
// warns, as to a component that shows it (seedArg reads no variadic body).
// The hand-made component stops its block, which renders on the server
// alone: the warning of the stop, not a stale one. The relay warns, not
// seed-only at depth two.
func TestStaleDeclarationsCallees(t *testing.T) {
	dir := "testdata/staledeclcallees"
	g := NewRun()
	kit, _ := generateIn(t, g, dir+"/kit")
	for _, name := range slices.Sorted(maps.Keys(kit)) {
		golden(t, dir+"/kit/"+name, string(kit[name]))
	}
	_, warnings := generateIn(t, g, dir+"/hand")
	_, warnings = generateIn(t, g, dir)
	golden(t, dir+"/callees.golden", strings.Join(warnings, "\n")+"\n")
}

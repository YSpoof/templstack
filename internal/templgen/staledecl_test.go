package templgen

import (
	"maps"
	"slices"
	"strings"
	"testing"
)

// TestStaleDeclarations generates the route tree testdata/staledecl: a
// {{ }} declaration outside every block whose value reads state, directly,
// through a function or through another such value, warns once where a
// block or a binding the browser renders again reads it (Warns, Part); a
// value read only where the server renders once, given to a component
// there, kept by //templstack:static, read in a handler or as a signal's
// initial value, never read, declared inside the block, or that is the
// state itself (a signal, a derived value) does not (Quiet).
//
// A value given to a component called in a block warns unless the
// component only seeds a signal with the parameter, directly or through
// components it passes it to (Seeds); a value read in a block that stops
// does not warn (Stopped).
func TestStaleDeclarations(t *testing.T) {
	dir := "testdata/staledecl"
	g := NewRun()
	kit, _ := generateIn(t, g, dir+"/kit")
	for _, name := range slices.Sorted(maps.Keys(kit)) {
		golden(t, dir+"/kit/"+name, string(kit[name]))
	}
	_, warnings := generateIn(t, g, dir)
	golden(t, dir+"/staledecl.golden", strings.Join(warnings, "\n")+"\n")
}

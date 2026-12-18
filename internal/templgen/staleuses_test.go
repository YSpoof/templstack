package templgen

import (
	"path/filepath"
	"strings"
	"testing"
)

// TestStaleDeclarationReads generates testdata/staleuses: a value declared
// from state that is read in two blocks and a binding, three places, warns
// once, at its declaration, naming the read of state it comes from, not
// where it is read; in a chain of values (a := s.Get(), b := a + 1,
// c := fmt.Sprint(b)) each value read where the browser renders again warns
// once, and names the state read at the head of the chain, while a value
// of the chain read only to declare the next does not warn.
func TestStaleDeclarationReads(t *testing.T) {
	dir := "testdata/staleuses"
	_, warnings := generateIn(t, NewRun(), dir)
	golden(t, dir+"/staleuses.golden", strings.Join(warnings, "\n")+"\n")
}

// TestStaleDeclarationsUnreadableCallees generates the application
// testdata/staledeclmod/app, whose page gives values declared from state,
// each in a block of its own, to a component written in Go of another
// module (staledeclmod/widgets), to a method component of a type of that
// module and to a method component of a type of its own: the generator
// reads no method and no component of another module, so each of the three
// blocks stops, on the server alone (the warning of the stop, not the stale
// declaration: the callee is unreadable, so seedArg is never asked), while
// the block of Seed, a component of the module that seeds the same way,
// builds and warns of nothing; a value read in a block that builds still
// warns.
func TestStaleDeclarationsUnreadableCallees(t *testing.T) {
	app, err := filepath.Abs("testdata/staledeclmod/app")
	if err != nil {
		t.Fatal(err)
	}
	t.Chdir(app) // the go command resolves the other module from the application's root
	_, warnings := generateIn(t, NewRun(), filepath.Join(app, "page"))
	golden(t, filepath.Join(app, "page", "warnings.golden"), strings.Join(warnings, "\n")+"\n")
}

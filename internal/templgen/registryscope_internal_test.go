package templgen

import (
	"path/filepath"
	"strings"
	"testing"
)

// scopeErrors generates the package dir of testdata/registryscope with g
// and returns its errors, each as the generator reports it, its file by
// its base name.
func scopeErrors(t *testing.T, g *Generator, dir string) []string {
	t.Helper()
	_, _, err := g.Package("testdata/registryscope/" + dir)
	list, ok := err.(ErrorList)
	if err != nil && !ok {
		t.Fatalf("%s: %v", dir, err)
	}
	var got []string
	for _, e := range list {
		e.File = filepath.Base(e.File)
		got = append(got, e.Error())
	}
	return got
}

// TestRegistryClashLimits pins what the check of clashing names does not
// read (registries.go): a declaration inside a function other than init, in
// a function literal or in a nested statement of init is not reported at
// generation, and two packages that only the package main imports together
// are not reported when either is generated, nor when main is, which
// imports both (it has no templates, so nothing of it is generated).
// Known limits: the program panics at start in each case.
func TestRegistryClashLimits(t *testing.T) {
	for _, dir := range []string{"fn", "left", "right", "main"} {
		if got := scopeErrors(t, NewRun(), dir); len(got) != 0 {
			t.Errorf("%s: reported:\n%s", dir, strings.Join(got, "\n"))
		}
	}
	// The same generator, one run after another, keeps nothing of the
	// packages generated before.
	g := NewRun()
	for _, dir := range []string{"left", "right"} {
		if got := scopeErrors(t, g, dir); len(got) != 0 {
			t.Errorf("%s after the other, one generator: reported:\n%s", dir, strings.Join(got, "\n"))
		}
	}
}

// TestRegistryClashBetweenImports: two packages that declare one name and
// are both imported by a generated package are reported at the later
// declaration, naming the earlier, for each generated package that imports
// both: the two messages are the same, one per importing package, which a
// build of both lists twice.
func TestRegistryClashBetweenImports(t *testing.T) {
	const dir = "internal/templgen/testdata/registryscope/"
	want := "k2.go:6:23: procedure \"scope.kit\" has the name of the procedure at " + dir + "k1/k1.go:6:23: procedure, stream and resource names are unique in a program, which panics at start otherwise; rename one"
	g := NewRun()
	a, b := scopeErrors(t, g, "pa"), scopeErrors(t, g, "pb")
	for name, got := range map[string][]string{"pa": a, "pb": b} {
		if len(got) != 1 || got[0] != want {
			t.Errorf("%s: %q, want one: %q", name, got, want)
		}
	}
	// A generator of its own for each is no different.
	if again := scopeErrors(t, NewRun(), "pb"); len(again) != 1 || again[0] != want {
		t.Errorf("pb, a generator of its own: %q", again)
	}
}

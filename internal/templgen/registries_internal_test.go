package templgen

import (
	"path/filepath"
	"strings"
	"testing"
)

// TestRegistryClash generates testdata/registryclash: a name two
// declarations give one registry of ui, in the package or in it and its
// package kit, is an error at the later one that names the earlier; a
// shard named as a procedure, in its own registry, and a name computed at
// run time are not.
func TestRegistryClash(t *testing.T) {
	_, _, err := NewRun().Package("testdata/registryclash")
	list, _ := err.(ErrorList)
	var got []string
	for _, e := range list {
		e.File = filepath.Base(e.File)
		got = append(got, e.Error())
	}
	const dir = "internal/templgen/testdata/registryclash/"
	want := []string{
		"data.go:14:30: resource \"room.offer\" has the name of the procedure at " + dir + "data.go:11:25: procedure, stream and resource names are unique in a program, which panics at start otherwise; rename one",
		"kit.go:11:26: shard \"room.cards\" has the name of the shard at " + dir + "data.go:22:36: shard names are unique in a program, which panics at start otherwise; rename one",
		"kit.go:13:24: event \"room:ping\" has the name of the event at " + dir + "data.go:25:24: event names are unique in a program, which panics at start otherwise; rename one",
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("errors:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

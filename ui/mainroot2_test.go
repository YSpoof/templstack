package ui

import (
	"strings"
	"testing"

	"github.com/yspoof/templstack/ui/internal/link"
)

// Two route trees named main, whatever their import paths, have one root
// in a binary: registering the second panics, naming both paths and main.
// The tree set of the test is its own: nothing of the binary's registers.
func TestTwoMainRootsAreRefused(t *testing.T) {
	var s treeSet
	s.addTree(link.TreeSpec{Name: "main", Path: "example.com/mainroot2/first"})
	msg := mustPanic(t, "second main root", func() {
		s.addTree(link.TreeSpec{Name: "main", Path: "example.com/mainroot2/second"})
	})
	for _, want := range []string{"example.com/mainroot2/first", "example.com/mainroot2/second", "have one root, main"} {
		if !strings.Contains(msg, want) {
			t.Errorf("panic %q does not hold %q", msg, want)
		}
	}
	// The same root twice is refused too, by its import path.
	var u treeSet
	u.addTree(link.TreeSpec{Name: "example.com/mainroot2/x", Path: "example.com/mainroot2/x"})
	if msg := mustPanic(t, "same root twice", func() {
		u.addTree(link.TreeSpec{Name: "example.com/mainroot2/x", Path: "example.com/mainroot2/x"})
	}); !strings.Contains(msg, "have one root, example.com/mainroot2/x") {
		t.Errorf("panic %q", msg)
	}
}

package fixture

import (
	"testing"

	templstackui "github.com/yspoof/templstack/ui/gen"
)

// Mark makes the fixture's route with pattern, as the tree's Views list it
// (without the method), a page of mode for the rest of the test, as a
// directive on its page would: the tree's TreeSpec.Modes is read at each
// request. The fixture's pages carry no mode directive, so its generated
// files hold none; Mark changes no page list or build the tree has
// computed: use it for requests, not for the files of the tree.
func Mark(t testing.TB, pattern string, mode templstackui.PageMode) {
	t.Helper()
	modes := templstackTree.Spec.Modes
	old, had := modes[pattern]
	if modes == nil {
		modes = map[string]templstackui.PageMode{}
		templstackTree.Spec.Modes = modes
	}
	modes[pattern] = mode
	t.Cleanup(func() {
		if had {
			modes[pattern] = old
			return
		}
		delete(modes, pattern)
	})
}

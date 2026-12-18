package templgen

import "testing"

// TestAriaPressedFromState generates the route tree testdata/ariapressed:
// Home's view writes aria-pressed={ strconv.FormatBool(pressed.Get()) } over
// a state as a reactive attribute that follows the state (b.attr with the
// state's variable), and aria-hidden over a constant as one that has
// nothing to follow; no warning.
func TestAriaPressedFromState(t *testing.T) {
	viewsGolden(t, "testdata/ariapressed", "app_templ.go")
}

package templgen

import "testing"

// TestAriaStates generates the route tree testdata/ariastates: Home's view
// writes aria-current with If and aria-busy with strconv.FormatBool, as
// bindings that follow the state and the shard; its aria-busy?={ ... } is
// reported.
func TestAriaStates(t *testing.T) {
	viewsGolden(t, "testdata/ariastates", "app_templ.go")
}

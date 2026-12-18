package templgen

import "testing"

// TestStructComponents generates the route tree testdata/structcomponents:
// Home builds kit.ModalOptions at its calls of kit.Modal, with component
// calls and templ.NopComponent, which Modal renders as @o.Actions, passes
// to frame and passes on whole to footer; Missing leaves the parts out,
// Variable builds the options in a variable and Checked's callee compares
// a part with nil: each stops its view.
func TestStructComponents(t *testing.T) {
	viewsGolden(t, "testdata/structcomponents", "app_templ.go", "missing_templ.go", "variable_templ.go", "checked_templ.go")
}

package templgen

import "testing"

// TestGenericFields generates testdata/genericfields: Home's generic
// helpers spread f.Field on a password, a hidden input with its own
// value, a select and a textarea, whose kinds need no field type: its view
// builds, each spread written with kind "" or "name"; Hidden's helper
// spreads it on a hidden input without a value, whose kind depends on the
// field's type: it stops its view.
func TestGenericFields(t *testing.T) {
	viewsGolden(t, "testdata/genericfields", "app_templ.go")
}

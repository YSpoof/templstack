package templgen

import "testing"

// TestGenericForms generates testdata/genericforms: OptionsField, generic
// over its form's type, reads Error, ErrorFor, Pending and Failed, which
// never yield a T, and Home uses it with two forms of different types;
// InputField spreads Field, whose input's kind depends on the field's
// type, and ValuesField reads Values, a T: each stops its page's view.
func TestGenericForms(t *testing.T) {
	viewsGolden(t, "testdata/genericforms", "app_templ.go", "input_templ.go", "values_templ.go")
}

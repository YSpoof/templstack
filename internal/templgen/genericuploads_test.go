package templgen

import "testing"

// TestGenericUploads generates testdata/genericuploads: Upload, generic over
// its form's type, reads Progress, Sent, Total and Pending and calls Cancel
// in a handler, and Home uses it with two forms of different types; Kit does
// the same with kit.Upload, of another package. ResetButton calls Reset in
// a handler. AtError reads At, which a generic component may not: its
// page's view stops with what a generic component may do with its form.
func TestGenericUploads(t *testing.T) {
	viewsGolden(t, "testdata/genericuploads", "app_templ.go", "at_templ.go", "kitpage_templ.go", "reset_templ.go")
}

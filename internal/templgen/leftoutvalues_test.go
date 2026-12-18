package templgen

import "testing"

// TestLeftOutValues generates the route tree testdata/leftoutvalues: f.Values
// of an input with a stored file field (Doc) or a file field (Up) builds in
// the page's view, the field left out of its type; Name, which reads the
// stored file field through it, stops its view saying the field does not
// reach the browser.
func TestLeftOutValues(t *testing.T) {
	viewsGolden(t, "testdata/leftoutvalues", "app_templ.go", "up_templ.go", "name_templ.go")
}

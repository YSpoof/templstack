package templgen

import "testing"

// TestFuncArgs generates the route tree testdata/funcargs: Home's view
// passes kit.Pager a function of the module, a literal over a page-level
// value, and kit.Framed a literal that Framed passes on to Pager, whose form
// calls the function value in a loop; Toggled's call of kit.Toggled, whose
// block would capture the function value, which never crosses the wire,
// stops its view.
func TestFuncArgs(t *testing.T) {
	viewsGolden(t, "testdata/funcargs", "app_templ.go", "toggled_templ.go")
}

package templgen

import "testing"

// TestStructStops generates the route tree testdata/structstops, whose
// pages pass a struct holding components the ways the browser cannot
// build: Called passes one a function made ("passes X, a struct holding
// components"), Shaped and Unexported build one with an embedded or an
// unexported field, Fielded leaves out a field whose type the browser
// cannot hold: each stops its view; Home's, built at the call, builds.
func TestStructStops(t *testing.T) {
	viewsGolden(t, "testdata/structstops", "app_templ.go")
}

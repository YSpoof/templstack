package templgen

import "testing"

// TestValueHelpers generates the route tree testdata/valuehelpers: a {{ }}
// that calls If, Format, Append or ParseInt of package rx declares a plain
// value, in a component of the page's package and of another package alike,
// and the pages build their views; If over state declares the value of the
// first render, as a read of the signal would.
func TestValueHelpers(t *testing.T) {
	viewsGolden(t, "testdata/valuehelpers", "app_templ.go", "over_templ.go")
}

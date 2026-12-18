package templgen

import "testing"

// TestHandleArgs generates the route tree testdata/handleargs: a shard, a
// procedure, a form, a resource and an element reference, each passed to
// a Go function in a page's expression, stop its view, each with its own
// refusal; Home's view builds. A handler that captures a function value
// is an error, not a stop: testdata/errors/handlerfuncvalue.
func TestHandleArgs(t *testing.T) {
	viewsGolden(t, "testdata/handleargs", "app_templ.go")
}

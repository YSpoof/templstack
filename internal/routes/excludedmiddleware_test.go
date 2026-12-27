package routes_test

import (
	"strings"
	"testing"

	"github.com/yspoof/templstack/internal/templgen"
)

// TestMiddlewareInExcludedFile: admin/guard.go of testdata/fromtempl/taggedguard
// marks Guard as the middleware of admin, in a file with the constraint
// //go:build production, which the generator's own build leaves out. The
// tree is refused: its handler would serve /admin behind no middleware, and
// a binary built with -tags production would hold Guard and never run it.
func TestMiddlewareInExcludedFile(t *testing.T) {
	_, _, err := templgen.NewRun().RootPackage("testdata/fromtempl/taggedguard")
	if err == nil || !strings.Contains(err.Error(), "admin/guard.go:10:1: middleware Guard is in guard.go, which the generator does not read (//go:build production)") {
		t.Errorf("error %v, want one at the mark of Guard", err)
	}
}

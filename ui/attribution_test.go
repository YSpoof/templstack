package ui_test

import (
	"strings"
	"testing"

	"github.com/yspoof/templstack/ui/gen"
)

// The generated handler proves at start that this binary names functions
// by their packages' import paths: called from a package other than the
// one it names, as in a build that rewrites names, it panics.
func TestAttributionProof(t *testing.T) {
	const self = "github.com/yspoof/templstack/ui_test"
	gen.RootPackage(self, self)
	defer func() {
		if v, _ := recover().(string); !strings.Contains(v, "rewrites function names") || !strings.Contains(v, "example.com/elsewhere") {
			t.Errorf("panic %q", v)
		}
	}()
	gen.RootPackage("example.com/elsewhere", "example.com/elsewhere")
}

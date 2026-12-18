//go:build e2e

package differ

import (
	"os"
	"strings"
	"testing"

	"github.com/yspoof/templstack/internal/differ/testdata/drift"
)

// The differential test fails end to end: run with TEMPLSTACK_DIFF=1 over
// the drift tree, whose /stamp shows the time of its render and is not in
// knownDifferences, its subtest of /stamp fails naming the page, and the
// one of the static home page passes.
func TestDifferFailsOnADriftingPage(t *testing.T) {
	out, passed := runInner(t, "^TestDifferInnerDrift$", "TEMPLSTACK_DIFF=1")
	for _, want := range []string{"--- FAIL: TestDifferInnerDrift//stamp", " -> /stamp differs:", "--- PASS: TestDifferInnerDrift//{$}"} {
		if passed || !strings.Contains(out, want) {
			t.Errorf("passed %t, no %q:\n%s", passed, want, out)
		}
	}
}

// TestDifferInnerDrift is the differential test of the drift tree; it runs
// only in the child of TestDifferFailsOnADriftingPage, and in the children
// that serve the tree.
func TestDifferInnerDrift(t *testing.T) {
	if os.Getenv(innerEnv) == "" && os.Getenv(serveEnv) == "" {
		t.Skip("runs in a child of TestDifferFailsOnADriftingPage")
	}
	Run(t, Tree{Name: "drift", Handler: drift.Handler, Pages: []Page{{Pattern: "/stamp"}, {Pattern: "/{$}"}}})
}

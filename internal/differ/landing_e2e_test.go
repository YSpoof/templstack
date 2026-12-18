//go:build e2e

package differ

import (
	"os"
	"strings"
	"testing"

	"github.com/yspoof/templstack/internal/differ/testdata/landing"
)

// A target that redirects within the site is compared where it lands: run
// with TEMPLSTACK_DIFF=1 over the landing tree, /moved, which lands on the
// static home page, passes, and /gone, which lands on /stamp, a page that
// differs between any two renders, fails.
func TestDifferLanding(t *testing.T) {
	out, passed := runInner(t, "^TestDifferInnerLanding$", "TEMPLSTACK_DIFF=1")
	for _, want := range []string{"--- PASS: TestDifferInnerLanding//moved", "--- FAIL: TestDifferInnerLanding//gone", " -> /gone differs:", "--- PASS: TestDifferInnerLanding//{$}"} {
		if passed || !strings.Contains(out, want) {
			t.Errorf("passed %t, no %q:\n%s", passed, want, out)
		}
	}
}

// TestDifferInnerLanding is the differential test of the landing tree; it
// runs only in the child of TestDifferLanding, and in the children that
// serve the tree.
func TestDifferInnerLanding(t *testing.T) {
	if os.Getenv(innerEnv) == "" && os.Getenv(serveEnv) == "" {
		t.Skip("runs in a child of TestDifferLanding")
	}
	Run(t, Tree{Name: "landing", Handler: landing.Handler, Pages: []Page{{Pattern: "/moved"}, {Pattern: "/gone"}, {Pattern: "/stamp"}, {Pattern: "/{$}"}}})
}

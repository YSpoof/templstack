//go:build e2e

package browsercases

import (
	"testing"

	"github.com/yspoof/templstack/internal/differ"
)

// TestDifferBrowserCases: every page of the tree looks the same after a
// server navigation and after one the browser renders, and after one
// interaction (internal/differ).
func TestDifferBrowserCases(t *testing.T) {
	differ.Run(t, differ.Tree{Name: "browsercases", Handler: Handler, Pages: differ.Patterns("/account", "/account/other", "/boxes", "/filter", "/hooks", "/raw", "/record", "/{$}")})
}

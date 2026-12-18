//go:build e2e

package web

import (
	"testing"

	"github.com/yspoof/templstack/internal/differ"
)

// TestDifferListenersWeb: every page of the tree whose view navigates looks the same
// after a server navigation and after one the browser renders, and after
// one interaction (internal/differ).
func TestDifferListenersWeb(t *testing.T) {
	differ.Run(t, differ.Tree{Name: "listeners/web", Handler: Handler, Pages: differ.Patterns("/{$}")})
}

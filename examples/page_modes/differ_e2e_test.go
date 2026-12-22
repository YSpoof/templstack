//go:build e2e

package main

import (
	"testing"

	"github.com/yspoof/templstack/internal/differ"
)

// TestDifferPageModes: every page of the tree whose view navigates looks
// the same after a server navigation and after one the browser renders,
// and after one interaction (internal/differ). The csr=false page has no
// view.
func TestDifferPageModes(t *testing.T) {
	differ.Run(t, differ.Tree{Name: "page_modes", Handler: Handler, Pages: differ.Patterns("/about", "/list", "/tool", "/{$}")})
}
